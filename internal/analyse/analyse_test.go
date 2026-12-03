package analyse

import (
	"sort"
	"strings"
	"testing"
	"time"

	_ "github.com/maxb1906/faitage/internal/loc"
	"github.com/maxb1906/faitage/internal/snapshot"
	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/report"
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

func run(t *testing.T, file string) (*report.Report, map[string]report.Finding) {
	t.Helper()
	s, err := snapshot.Load("../../testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	r := report.New("geometre", "faitage", "test", "fr", "test")
	Analyse(r, s, i18n.For("fr").T, now)
	m := map[string]report.Finding{}
	for _, f := range r.Findings {
		m[f.Code] = f
		for _, txt := range []string{f.Title, f.Detail, f.Remediation} {
			if strings.HasPrefix(txt, "faitage.") || strings.Contains(txt, "%!") {
				t.Errorf("%s : texte non traduit ou mal formé %q", f.Code, txt)
			}
		}
	}
	return r, m
}

func TestWeakTenant(t *testing.T) {
	_, m := run(t, "tenant-faible.json")
	want := map[string]report.Severity{
		"faitage.mfa.not_enforced": report.SevCritical, "faitage.mfa.admin_not_registered": report.SevCritical,
		"faitage.legacy.not_blocked": report.SevProblem, "faitage.ca.report_only": report.SevWarning,
		"faitage.role.ga_single": report.SevWarning, "faitage.role.guest_admin": report.SevCritical,
		"faitage.role.synced_admin": report.SevWarning, "faitage.mail.forward_external": report.SevProblem,
		"faitage.share.anyone": report.SevWarning, "faitage.share.reshare": report.SevWarning,
		"faitage.guest.invite_everyone": report.SevWarning, "faitage.guest.stale": report.SevWarning,
		"faitage.app.user_consent": report.SevProblem, "faitage.app.users_create": report.SevWarning,
		"faitage.users.inactive": report.SevWarning, "faitage.lic.disabled": report.SevWarning, "faitage.lic.unused": report.SevInfo,
	}
	var got []string
	for c := range m {
		got = append(got, c)
	}
	sort.Strings(got)
	if len(m) != len(want) {
		t.Errorf("constats : %v", got)
	}
	for c, sev := range want {
		if f, ok := m[c]; !ok || f.Severity != sev {
			t.Errorf("%s : %+v", c, f)
		}
	}
	// Anne (utilisatrice d'administration) sans MFA : comptée comme admin, pas comme utilisatrice.
	if f := m["faitage.mfa.admin_not_registered"]; !strings.Contains(f.Subject, "anne@") || f.Evidence["count"] != "2" {
		t.Errorf("admins sans MFA : %+v", f)
	}
	if _, ok := m["faitage.mfa.not_registered"]; ok {
		t.Error("compte désactivé compté sans MFA")
	}
	if f := m["faitage.mail.forward_external"]; f.Evidence["target"] != "boite@gmail.com" {
		t.Errorf("transfert : %+v", f)
	}
	if f := m["faitage.users.inactive"]; f.Evidence["count"] != "1" || f.Evidence["licensed"] != "1" || !strings.Contains(f.Title, "90") {
		t.Errorf("inactifs : %+v", f)
	}
	if f := m["faitage.lic.unused"]; f.Evidence["count"] != "2" {
		t.Errorf("licences : %+v", f)
	}
}

func TestHealthyTenant(t *testing.T) {
	r, m := run(t, "tenant-sain.json")
	for c, f := range m {
		if f.Severity.Rank() >= report.SevWarning.Rank() {
			t.Errorf("constat inattendu %s %s", c, f.Title)
		}
	}
	if len(r.Sections) != 6 {
		t.Errorf("sections %d", len(r.Sections))
	}
}

func TestNotEvaluable(t *testing.T) {
	s := &snapshot.Snapshot{Schema: snapshot.Schema}
	s.AddGap("ca", "forbidden", "")
	s.AddGap("security_defaults", "forbidden", "")
	r := report.New("geometre", "faitage", "test", "en", "test")
	Analyse(r, s, i18n.For("en").T, now)
	if len(r.Findings) != 0 {
		t.Errorf("constats sans données : %+v", r.Findings)
	}
	if len(r.Limits) != 2 || !strings.Contains(r.Limits[0], "Conditional Access") {
		t.Errorf("limites %v", r.Limits)
	}
}

func TestMFAState(t *testing.T) {
	yes := true
	a := &analyser{s: &snapshot.Snapshot{SecurityDefaults: &yes}}
	if a.mfaState() != 2 {
		t.Error("paramètres par défaut")
	}
	a.s = &snapshot.Snapshot{CAAvailable: true, CAPolicies: []snapshot.CAPolicy{{State: "enabled",
		Conditions: snapshot.CAConditions{Users: snapshot.CAUsers{IncludeRoles: []string{RoleGlobalAdmin}}},
		Grant:      &snapshot.CAGrant{AuthStrength: &snapshot.AuthStrength{ID: "x"}}}}}
	if a.mfaState() != 1 {
		t.Error("admins seulement")
	}
}
