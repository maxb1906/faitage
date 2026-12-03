package faitage

import (
	"os"
	"regexp"
	"testing"

	"github.com/maxb1906/socle/v2/i18n"
)

func TestLocales(t *testing.T) {
	if m := i18n.Default.Missing(); len(m) > 0 {
		t.Fatal(m)
	}
	if m := i18n.Default.FormatMismatch(); len(m) > 0 {
		t.Fatal(m)
	}
}

// Chaque constat émis par l'analyse a son titre, son détail et sa remédiation.
func TestFindingKeys(t *testing.T) {
	b, err := os.ReadFile("internal/analyse/analyse.go")
	if err != nil {
		t.Fatal(err)
	}
	fr := i18n.Default.Messages("fr")
	codes := regexp.MustCompile(`a\.add\("([a-z_.]+)"`).FindAllStringSubmatch(string(b), -1)
	if len(codes) < 20 {
		t.Fatalf("%d codes", len(codes))
	}
	for _, c := range codes {
		for _, p := range []string{"f.", "d.", "r."} {
			if _, ok := fr["faitage."+p+c[1]]; !ok {
				t.Errorf("clé manquante faitage.%s%s", p, c[1])
			}
		}
	}
}
