// Package collect remplit un relevé du tenant depuis Microsoft Graph, en
// lecture seule. Chaque partie est indépendante : un refus (licence
// absente, droit manquant) devient une lacune du relevé, jamais un arrêt.
package collect

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/maxb1906/faitage/internal/graph"
	"github.com/maxb1906/faitage/internal/snapshot"
)

// Progress reçoit l'avancement (0-100) et le nom de la partie en cours.
type Progress func(pct int, area string)

const userSelect = "id,userPrincipalName,displayName,accountEnabled,userType,createdDateTime,assignedLicenses,onPremisesSyncEnabled"

// Collect lit le tenant avec le client c.
func Collect(ctx context.Context, c *graph.Client, version string, now time.Time, progress Progress) (*snapshot.Snapshot, error) {
	if progress == nil {
		progress = func(int, string) {}
	}
	s := &snapshot.Snapshot{Schema: snapshot.Schema, Version: version, Collected: now.UTC(),
		Users: []snapshot.User{}, Registrations: []snapshot.Registration{}, CAPolicies: []snapshot.CAPolicy{},
		Roles: []snapshot.RoleAssignment{}, SKUs: []snapshot.SKU{}, Forwards: []snapshot.Forward{}, Gaps: []snapshot.Gap{}}

	steps := []struct {
		area string
		f    func() error
	}{
		{"organization", func() error { return organization(ctx, c, s) }},
		{"users", func() error { return users(ctx, c, s) }},
		{"registrations", func() error {
			r, err := graph.All[snapshot.Registration](ctx, c, "reports/authenticationMethods/userRegistrationDetails?$top=999")
			if err == nil {
				s.Registrations, s.RegistrationsAvailable = r, true
			}
			return err
		}},
		{"security_defaults", func() error {
			var p struct {
				IsEnabled bool `json:"isEnabled"`
			}
			err := c.Get(ctx, "policies/identitySecurityDefaultsEnforcementPolicy", &p)
			if err == nil {
				s.SecurityDefaults = &p.IsEnabled
			}
			return err
		}},
		{"ca", func() error {
			p, err := graph.All[snapshot.CAPolicy](ctx, c, "identity/conditionalAccess/policies")
			if err == nil {
				s.CAPolicies, s.CAAvailable = p, true
			}
			return err
		}},
		{"roles", func() error { return roles(ctx, c, s) }},
		{"skus", func() error {
			k, err := graph.All[snapshot.SKU](ctx, c, "subscribedSkus")
			if err == nil {
				s.SKUs = k
			}
			return err
		}},
		{"sharepoint", func() error {
			var sp snapshot.SharePoint
			err := c.Get(ctx, "admin/sharepoint/settings", &sp)
			if err == nil {
				s.SharePoint = &sp
			}
			return err
		}},
		{"authorization", func() error {
			var raw json.RawMessage
			if err := c.Get(ctx, "policies/authorizationPolicy", &raw); err != nil {
				return err
			}
			a, err := decodeAuthorization(raw)
			if err == nil {
				s.Authorization = a
			}
			return err
		}},
	}
	for i, st := range steps {
		if err := ctx.Err(); err != nil {
			s.AddGap(st.area, "not_collected", "interrupted")
			continue
		}
		progress(i*100/len(steps), st.area)
		if err := st.f(); err != nil {
			if ctx.Err() != nil {
				s.AddGap(st.area, "not_collected", "interrupted")
				continue
			}
			s.AddGap(st.area, Reason(err), err.Error())
		}
	}
	s.AddGap("forwards", "not_collected", "exchange-online")
	progress(100, "")
	return s, ctx.Err()
}

// Reason classe une erreur de collecte.
func Reason(err error) string {
	switch graph.Status(err) {
	case 401, 403:
		return "forbidden"
	case 400, 404:
		return "unavailable"
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return "not_collected"
	}
	return "error"
}

func organization(ctx context.Context, c *graph.Client, s *snapshot.Snapshot) error {
	orgs, err := graph.All[struct {
		ID       string `json:"id"`
		Name     string `json:"displayName"`
		Verified []struct {
			Name string `json:"name"`
		} `json:"verifiedDomains"`
	}](ctx, c, "organization?$select=id,displayName,verifiedDomains")
	if err != nil {
		return err
	}
	if len(orgs) > 0 {
		s.Tenant.ID, s.Tenant.Name = orgs[0].ID, orgs[0].Name
		for _, d := range orgs[0].Verified {
			s.Tenant.Domains = append(s.Tenant.Domains, d.Name)
		}
	}
	return nil
}

func users(ctx context.Context, c *graph.Client, s *snapshot.Snapshot) error {
	u, err := graph.All[snapshot.User](ctx, c, "users?$top=999&$select="+userSelect+",signInActivity")
	if err == nil {
		s.Users, s.SignInData = u, true
		return nil
	}
	// signInActivity exige Entra ID P1 et AuditLog.Read.All : sans lui, on
	// relit les utilisateurs et on consigne la lacune.
	if st := graph.Status(err); st != 400 && st != 403 {
		return err
	}
	s.AddGap("signin", Reason(err), err.Error())
	u, err = graph.All[snapshot.User](ctx, c, "users?$top=999&$select="+userSelect)
	if err != nil {
		return err
	}
	s.Users = u
	return nil
}

func roles(ctx context.Context, c *graph.Client, s *snapshot.Snapshot) error {
	defs, err := graph.All[struct {
		ID         string `json:"id"`
		Name       string `json:"displayName"`
		TemplateID string `json:"templateId"`
	}](ctx, c, "roleManagement/directory/roleDefinitions?$select=id,displayName,templateId")
	if err != nil {
		return err
	}
	type def struct{ name, template string }
	byID := map[string]def{}
	for _, d := range defs {
		byID[d.ID] = def{d.Name, d.TemplateID}
		if d.TemplateID != "" {
			byID[d.TemplateID] = def{d.Name, d.TemplateID}
		}
	}
	as, err := graph.All[struct {
		RoleDefinitionID string `json:"roleDefinitionId"`
		PrincipalID      string `json:"principalId"`
		Scope            string `json:"directoryScopeId"`
		Principal        struct {
			Type string `json:"@odata.type"`
			Name string `json:"displayName"`
			UPN  string `json:"userPrincipalName"`
		} `json:"principal"`
	}](ctx, c, "roleManagement/directory/roleAssignments?$expand=principal")
	if err != nil {
		return err
	}
	for _, a := range as {
		d := byID[a.RoleDefinitionID]
		tmpl := d.template
		if tmpl == "" {
			tmpl = a.RoleDefinitionID
		}
		s.Roles = append(s.Roles, snapshot.RoleAssignment{Role: d.name, RoleTemplate: tmpl, PrincipalID: a.PrincipalID,
			PrincipalType: strings.TrimPrefix(a.Principal.Type, "#microsoft.graph."), PrincipalName: a.Principal.Name,
			PrincipalUPN: a.Principal.UPN, Scope: a.Scope})
	}
	s.RolesAvailable = true
	return nil
}

// decodeAuthorization accepte l'objet seul ou une collection « value ».
func decodeAuthorization(raw json.RawMessage) (*snapshot.Authorization, error) {
	var coll struct {
		Value []snapshot.Authorization `json:"value"`
	}
	if err := json.Unmarshal(raw, &coll); err == nil && len(coll.Value) > 0 {
		return &coll.Value[0], nil
	}
	var a snapshot.Authorization
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	return &a, nil
}
