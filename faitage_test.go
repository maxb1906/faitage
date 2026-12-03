package faitage_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maxb1906/faitage"
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/suite"
	"github.com/maxb1906/socle/v2/suite/conformance"
)

func TestSuiteConformance(t *testing.T) {
	exe := conformance.Build(t, "./cmd/faitage", "")
	conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "faitage", Deadline: time.Minute})
}

// Le profil suite analyse le relevé passé en paramètre.
func TestSuiteWithSnapshot(t *testing.T) {
	exe := conformance.Build(t, "./cmd/faitage", "")
	snap, _ := filepath.Abs("testdata/tenant-faible.json")
	conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "faitage", Params: map[string]any{"snapshot": snap}})
}

func TestCLIAnalyse(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "r.json")
	var so, se bytes.Buffer
	code := app.RunCLI(faitage.Tool(), []string{"analyse", "testdata/tenant-faible.json", "--exo", "testdata/exo-regles.json", "--json", out, "--lang", "nl", "--data", dir}, nil, &so, &se)
	if code != suite.ExitFail {
		t.Fatalf("code %d : %s", code, se.String())
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Findings []struct{ Code, Title string }
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Findings) < 15 {
		t.Fatalf("%v %d", err, len(r.Findings))
	}
	if code := app.RunCLI(faitage.Tool(), []string{"analyse", "--data", dir}, nil, &so, &se); code != suite.ExitUsage {
		t.Errorf("usage : %d", code)
	}
}
