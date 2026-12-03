// Package faitage audite en lecture seule un tenant Microsoft 365 / Entra ID
// (suite Géomètre, slug provisoire) : MFA, accès conditionnel, rôles,
// transferts de courriel, partage externe, invités, applications, licences.
package faitage

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/faitage/internal/analyse"
	"github.com/maxb1906/faitage/internal/collect"
	"github.com/maxb1906/faitage/internal/exo"
	"github.com/maxb1906/faitage/internal/graph"
	_ "github.com/maxb1906/faitage/internal/loc" // catalogues
	"github.com/maxb1906/faitage/internal/snapshot"
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/buildinfo"
	"github.com/maxb1906/socle/v2/datadir"
	"github.com/maxb1906/socle/v2/report"
)

// ID est l'identifiant de l'outil.
const ID = "faitage"

// TokenEnv permet de fournir un jeton d'accès Graph déjà obtenu (CLI seulement).
const TokenEnv = "FAITAGE_ACCESS_TOKEN"

// Tool renvoie la définition de Faîtage.
func Tool() *app.Tool {
	return &app.Tool{ID: ID, Suite: "geometre", TitleKey: "faitage.title",
		Commands: []app.Command{
			{Name: "audit", Summary: "faitage.cmd.audit", Usage: "[--tenant <domaine|id>] [--client-id <id>] [--exo <export.json>]… [--save <relevé.json>] [--no-save]", NeedsNet: true, Run: cmdAudit},
			{Name: "analyse", Summary: "faitage.cmd.analyse", Usage: "<relevé.json> [--exo <export.json>]…", Run: cmdAnalyse},
		},
		Contract: contract(),
	}
}

type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

// SnapshotDir est le dossier des relevés dans le dossier de données.
func SnapshotDir() string { return datadir.Sub(ID, app.DataDir, "releves") }

func cmdAudit(c *app.Context, args []string) (*report.Report, error) {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	tenant := fs.String("tenant", "organizations", "")
	clientID := fs.String("client-id", graph.DefaultClientID, "")
	save := fs.String("save", "", "")
	noSave := fs.Bool("no-save", false, "")
	var exoFiles listFlag
	fs.Var(&exoFiles, "exo", "")
	pos, err := app.ParseFlags(fs, args)
	if err != nil {
		return nil, err
	}
	if len(pos) > 0 {
		return nil, app.Usagef("%s", c.T("faitage.err.args"))
	}
	token := os.Getenv(TokenEnv)
	if token == "" {
		auth := &graph.Auth{Tenant: *tenant, ClientID: *clientID}
		dc, err := auth.Start(c)
		if err != nil {
			return nil, err
		}
		// Le message de Microsoft (URL et code) va sur la sortie d'erreur :
		// la sortie standard reste réservée au rapport (--json -).
		fmt.Fprintln(os.Stderr, c.T("faitage.login", dc.VerificationURI, dc.UserCode))
		token, err = auth.Wait(c, dc)
		if err != nil {
			return nil, err
		}
	}
	cl := &graph.Client{Token: token}
	s, err := collect.Collect(c, cl, buildinfo.Version, time.Now(), func(pct int, area string) {
		c.Emit("progress", pct)
		if area != "" && !c.Quiet {
			fmt.Fprintln(os.Stderr, "… "+c.T("faitage.gap."+area))
		}
	})
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		return nil, err
	}
	if err := exo.Merge(s, exoFiles); err != nil {
		return nil, app.Usagef("%v", err)
	}
	path := *save
	if path == "" && !*noSave {
		name := strings.NewReplacer("/", "_", "\\", "_", ":", "_", " ", "_").Replace(s.Tenant.Name)
		if name == "" {
			name = "tenant"
		}
		path = filepath.Join(SnapshotDir(), s.Collected.Format("20060102-150405")+"_"+name+".json")
	}
	r := Report(c, s)
	if path != "" {
		if err := s.Save(path); err != nil {
			return r, err
		}
		r.AddLimit(c.T("faitage.saved", path))
	}
	return r, nil
}

func cmdAnalyse(c *app.Context, args []string) (*report.Report, error) {
	fs := flag.NewFlagSet("analyse", flag.ContinueOnError)
	var exoFiles listFlag
	fs.Var(&exoFiles, "exo", "")
	pos, err := app.ParseFlags(fs, args)
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, app.Usagef("%s", c.T("faitage.err.snapshot"))
	}
	s, err := snapshot.Load(pos[0])
	if err != nil {
		return nil, app.Usagef("%v", err)
	}
	if err := exo.Merge(s, exoFiles); err != nil {
		return nil, app.Usagef("%v", err)
	}
	return Report(c, s), nil
}

// Report produit le rapport d'un relevé.
func Report(c *app.Context, s *snapshot.Snapshot) *report.Report {
	r := c.NewReport("faitage.report")
	if s.Tenant.Name != "" {
		r.Host.Name = s.Tenant.Name
	}
	analyse.Analyse(r, s, c.T, time.Now())
	return r
}

// Latest renvoie le relevé le plus récent du dossier (vide s'il n'y en a pas).
func Latest(dir string) string {
	m, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(m) == 0 {
		return ""
	}
	sort.Slice(m, func(i, j int) bool {
		a, _ := os.Stat(m[i])
		b, _ := os.Stat(m[j])
		if a == nil || b == nil {
			return m[i] > m[j]
		}
		return a.ModTime().After(b.ModTime())
	})
	return m[0]
}
