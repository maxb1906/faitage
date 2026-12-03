package faitage

import (
	"github.com/maxb1906/faitage/internal/exo"
	"github.com/maxb1906/faitage/internal/snapshot"
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/report"
	"github.com/maxb1906/socle/v2/suite"
)

// contract décrit l'interface machine (contrat suite v2). Le mode suite ne
// pose aucune question : il n'ouvre pas de session Microsoft (code
// d'appareil) et analyse un relevé déjà collecté par « faitage audit ».
func contract() *app.Contract {
	return &app.Contract{Domain: "m365", Scope: suite.ScopeDomain, Profiles: []app.Profile{{
		Profile: suite.Profile{ID: "analyse",
			Label: suite.T3("Microsoft 365 / Entra ID (relevé collecté)", "Microsoft 365 / Entra ID (verzamelde momentopname)", "Microsoft 365 / Entra ID (collected snapshot)"),
			Admin: suite.AdminNo, Remote: false, DurationS: 10,
			Params: map[string]any{"snapshot": "", "exo": ""},
			Footprint: suite.T3("Lecture d'un relevé local du tenant ; aucun accès réseau.",
				"Leest een lokale momentopname van de tenant; geen netwerktoegang.",
				"Reads a local tenant snapshot; no network access.")},
		Run: runSuite,
	}}}
}

func runSuite(c *app.Context, req *suite.Request) (*report.Report, error) {
	path := req.Param("snapshot", "")
	if path == "" {
		path = Latest(SnapshotDir())
	}
	if path == "" {
		r := c.NewReport("faitage.report")
		r.Add(report.Finding{Code: "faitage.nosnapshot", Severity: report.SevInfo, Title: c.T("faitage.f.nosnapshot"), Remediation: c.T("faitage.r.nosnapshot")})
		r.AddLimit(c.T("faitage.limit.nosnapshot"))
		return r, nil
	}
	s, err := snapshot.Load(path)
	if err != nil {
		return nil, app.Usagef("%v", err)
	}
	if err := exo.Merge(s, req.ParamList("exo")); err != nil {
		return nil, app.Usagef("%v", err)
	}
	return Report(c, s), nil
}
