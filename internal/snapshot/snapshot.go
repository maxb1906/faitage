// Package snapshot est le relevé d'un tenant Microsoft 365 / Entra ID :
// ce que la collecte (Microsoft Graph, lecture seule) a lu, dans des
// structures proches du JSON de Graph, plus les lacunes rencontrées.
// L'analyse ne travaille que sur ce relevé : elle est testable hors ligne.
package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// Schema identifie le format du relevé.
const Schema = "faitage-snapshot-1"

// Snapshot est le relevé d'un tenant.
type Snapshot struct {
	Schema    string    `json:"schema"`
	Version   string    `json:"version"` // version de Faîtage qui a collecté
	Collected time.Time `json:"collected"`
	Tenant    Tenant    `json:"tenant"`

	Users []User `json:"users"`
	// SignInData : signInActivity disponible (licence Entra ID P1 et droit AuditLog.Read.All).
	SignInData bool `json:"sign_in_data"`

	Registrations          []Registration `json:"registrations"`
	RegistrationsAvailable bool           `json:"registrations_available"`

	SecurityDefaults *bool      `json:"security_defaults,omitempty"`
	CAPolicies       []CAPolicy `json:"ca_policies"`
	CAAvailable      bool       `json:"ca_available"`

	Roles          []RoleAssignment `json:"roles"`
	RolesAvailable bool             `json:"roles_available"`

	SKUs          []SKU          `json:"skus"`
	SharePoint    *SharePoint    `json:"sharepoint,omitempty"`
	Authorization *Authorization `json:"authorization,omitempty"`

	// Forwards : transferts de courriel (règles de boîte de réception et
	// transferts de boîte), importés des exports Exchange Online.
	Forwards        []Forward `json:"forwards"`
	ForwardsChecked bool      `json:"forwards_checked"`

	Gaps []Gap `json:"gaps"`
}

// Tenant identifie le tenant audité.
type Tenant struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Domains []string `json:"domains"` // domaines vérifiés
}

// User est un utilisateur Entra ID (sous-ensemble de microsoft.graph.user).
type User struct {
	ID          string     `json:"id"`
	UPN         string     `json:"userPrincipalName"`
	DisplayName string     `json:"displayName"`
	Enabled     bool       `json:"accountEnabled"`
	UserType    string     `json:"userType"` // Member | Guest
	Created     *time.Time `json:"createdDateTime,omitempty"`
	SignIn      *SignIn    `json:"signInActivity,omitempty"`
	Licenses    []License  `json:"assignedLicenses"`
	OnPremSync  bool       `json:"onPremisesSyncEnabled"`
}

// License est une licence attribuée.
type License struct {
	SkuID string `json:"skuId"`
}

// SignIn est l'activité de connexion d'un utilisateur.
type SignIn struct {
	Last               *time.Time `json:"lastSignInDateTime,omitempty"`
	LastNonInteractive *time.Time `json:"lastNonInteractiveSignInDateTime,omitempty"`
}

// Guest indique un compte invité.
func (u User) Guest() bool { return strings.EqualFold(u.UserType, "Guest") }

// LastActivity renvoie la dernière connexion connue (interactive ou non).
func (u User) LastActivity() *time.Time {
	if u.SignIn == nil {
		return nil
	}
	a, b := u.SignIn.Last, u.SignIn.LastNonInteractive
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case b.After(*a):
		return b
	}
	return a
}

// Registration est l'état d'enregistrement des méthodes d'authentification
// (microsoft.graph.userRegistrationDetails).
type Registration struct {
	ID              string   `json:"id"`
	UPN             string   `json:"userPrincipalName"`
	IsAdmin         bool     `json:"isAdmin"`
	IsMfaRegistered bool     `json:"isMfaRegistered"`
	IsMfaCapable    bool     `json:"isMfaCapable"`
	Methods         []string `json:"methodsRegistered"`
}

// CAPolicy est une stratégie d'accès conditionnel.
type CAPolicy struct {
	ID          string       `json:"id"`
	DisplayName string       `json:"displayName"`
	State       string       `json:"state"` // enabled | disabled | enabledForReportingButNotEnforced
	Conditions  CAConditions `json:"conditions"`
	Grant       *CAGrant     `json:"grantControls,omitempty"`
}

// CAConditions sont les conditions d'une stratégie.
type CAConditions struct {
	ClientAppTypes []string       `json:"clientAppTypes"`
	Users          CAUsers        `json:"users"`
	Applications   CAApplications `json:"applications"`
}

// CAUsers est le périmètre utilisateurs d'une stratégie.
type CAUsers struct {
	IncludeUsers  []string `json:"includeUsers"`
	ExcludeUsers  []string `json:"excludeUsers"`
	IncludeGroups []string `json:"includeGroups"`
	ExcludeGroups []string `json:"excludeGroups"`
	IncludeRoles  []string `json:"includeRoles"`
	ExcludeRoles  []string `json:"excludeRoles"`
}

// CAApplications est le périmètre applicatif d'une stratégie.
type CAApplications struct {
	IncludeApplications []string `json:"includeApplications"`
}

// CAGrant sont les contrôles d'octroi.
type CAGrant struct {
	Operator     string        `json:"operator"`
	BuiltIn      []string      `json:"builtInControls"`
	AuthStrength *AuthStrength `json:"authenticationStrength,omitempty"`
}

// AuthStrength est une force d'authentification exigée.
type AuthStrength struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

// RoleAssignment est une attribution de rôle d'annuaire, aplatie.
type RoleAssignment struct {
	Role          string `json:"role"`
	RoleTemplate  string `json:"role_template"`
	PrincipalID   string `json:"principal_id"`
	PrincipalType string `json:"principal_type"` // user | group | servicePrincipal
	PrincipalName string `json:"principal_name"`
	PrincipalUPN  string `json:"principal_upn,omitempty"`
	Scope         string `json:"scope,omitempty"`
}

// SKU est un abonnement (microsoft.graph.subscribedSku).
type SKU struct {
	SkuID            string       `json:"skuId"`
	SkuPartNumber    string       `json:"skuPartNumber"`
	CapabilityStatus string       `json:"capabilityStatus"`
	ConsumedUnits    int          `json:"consumedUnits"`
	PrepaidUnits     PrepaidUnits `json:"prepaidUnits"`
}

// PrepaidUnits sont les unités achetées.
type PrepaidUnits struct {
	Enabled   int `json:"enabled"`
	Suspended int `json:"suspended"`
	Warning   int `json:"warning"`
}

// SharePoint sont les réglages de partage du tenant SharePoint/OneDrive.
type SharePoint struct {
	SharingCapability        string `json:"sharingCapability"`
	ResharingByExternalUsers *bool  `json:"isResharingByExternalUsersEnabled,omitempty"`
	DomainRestrictionMode    string `json:"sharingDomainRestrictionMode,omitempty"`
}

// Authorization est la stratégie d'autorisation du tenant.
type Authorization struct {
	AllowInvitesFrom string          `json:"allowInvitesFrom"`
	DefaultUserRole  DefaultUserRole `json:"defaultUserRolePermissions"`
}

// DefaultUserRole sont les permissions des utilisateurs standard.
type DefaultUserRole struct {
	AllowedToCreateApps bool     `json:"allowedToCreateApps"`
	GrantPolicies       []string `json:"permissionGrantPoliciesAssigned"`
}

// Forward est un transfert de courriel.
type Forward struct {
	Mailbox string `json:"mailbox"`
	Rule    string `json:"rule,omitempty"` // vide : transfert au niveau de la boîte
	Target  string `json:"target"`
	Enabled bool   `json:"enabled"`
	Source  string `json:"source"` // inbox-rule | mailbox
}

// Gap est une partie du tenant non relevée.
type Gap struct {
	Area   string `json:"area"`   // users, signin, registrations, ca, roles, skus, sharepoint, authorization, forwards…
	Reason string `json:"reason"` // forbidden | unavailable | error | not_collected
	Detail string `json:"detail,omitempty"`
}

// AddGap consigne une lacune.
func (s *Snapshot) AddGap(area, reason, detail string) {
	s.Gaps = append(s.Gaps, Gap{Area: area, Reason: reason, Detail: detail})
}

// Load lit un relevé.
func Load(path string) (*Snapshot, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.Schema != Schema {
		return nil, fmt.Errorf("%s: schéma %q inattendu (attendu %q)", path, s.Schema, Schema)
	}
	return &s, nil
}

// Save écrit le relevé (JSON indenté).
func (s *Snapshot) Save(path string) error {
	b, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// IsExternal indique qu'une adresse n'appartient à aucun domaine vérifié du tenant.
func (s *Snapshot) IsExternal(addr string) bool {
	at := strings.LastIndexByte(addr, '@')
	if at < 0 {
		return false
	}
	dom := strings.ToLower(strings.TrimSpace(addr[at+1:]))
	for _, d := range s.Tenant.Domains {
		if strings.EqualFold(d, dom) {
			return false
		}
	}
	return true
}
