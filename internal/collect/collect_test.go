package collect

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maxb1906/faitage/internal/graph"
)

// Faux Graph : chaque chemin est servi depuis testdata/graph/<chemin>.json ;
// la lecture de signInActivity et l'accès conditionnel sont refusés comme
// sur un tenant sans licence P1.
func fakeGraph(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("méthode %s", r.Method)
		}
		p := strings.TrimPrefix(r.URL.Path, "/v1.0/")
		if (p == "users" && strings.Contains(r.URL.RawQuery, "signInActivity")) || p == "identity/conditionalAccess/policies" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":"Authentication_RequestFromNonPremiumTenantOrB2CTenant","message":"premium"}}`))
			return
		}
		b, err := os.ReadFile(filepath.Join("testdata", "graph", strings.ReplaceAll(p, "/", "_")+".json"))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"NotFound","message":"` + p + `"}}`))
			return
		}
		_, _ = w.Write(b)
	}))
}

func TestCollect(t *testing.T) {
	srv := fakeGraph(t)
	defer srv.Close()
	c := &graph.Client{Base: srv.URL + "/v1.0", Token: "t", Sleep: func(context.Context, time.Duration) error { return nil }}
	s, err := Collect(context.Background(), c, "test", time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tenant.Name != "Pharmacie Exemple" || len(s.Tenant.Domains) != 2 {
		t.Errorf("tenant %+v", s.Tenant)
	}
	if len(s.Users) != 3 || s.SignInData {
		t.Errorf("users %d signin %v", len(s.Users), s.SignInData)
	}
	if !s.RegistrationsAvailable || len(s.Registrations) != 2 {
		t.Errorf("registrations %+v", s.Registrations)
	}
	if s.SecurityDefaults == nil || *s.SecurityDefaults {
		t.Error("security defaults")
	}
	if s.CAAvailable || !s.RolesAvailable || len(s.Roles) != 2 || s.Roles[0].Role != "Global Administrator" || s.Roles[0].PrincipalType != "user" {
		t.Errorf("ca %v roles %+v", s.CAAvailable, s.Roles)
	}
	if s.Authorization == nil || s.Authorization.AllowInvitesFrom != "everyone" || s.SharePoint == nil {
		t.Errorf("authz %+v sp %+v", s.Authorization, s.SharePoint)
	}
	gaps := map[string]string{}
	for _, g := range s.Gaps {
		gaps[g.Area] = g.Reason
	}
	if gaps["signin"] != "forbidden" || gaps["ca"] != "forbidden" || gaps["forwards"] != "not_collected" || len(gaps) != 3 {
		t.Errorf("gaps %v", gaps)
	}
}

func TestCollectInterrupted(t *testing.T) {
	srv := fakeGraph(t)
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := &graph.Client{Base: srv.URL + "/v1.0", Token: "t"}
	s, err := Collect(ctx, c, "test", time.Now(), nil)
	if err == nil || len(s.Gaps) < 9 {
		t.Fatal(err, s.Gaps)
	}
}
