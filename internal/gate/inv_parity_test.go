package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInvRegistriesParity: the invariant registries do not drift, in both
// directions — every check an invariant binding names exists, every check is
// named by some binding, every check has its broken fixture and every fixture
// belongs to a check (the review of 20.12.2026: 69 of 74 checks lived only in
// the bites and no registry would have noticed).
func TestInvRegistriesParity(t *testing.T) {
	bound := map[string]bool{}
	for widget, refs := range invariantBindings {
		for _, ref := range refs {
			name, ok := strings.CutPrefix(ref, "gate:")
			if ok && isRunnableInvGate(name) {
				bound[name] = true
			}
			if !ok && !checkRefValid(ref) {
				t.Errorf("%s: unknown check %q", widget, ref)
			}
		}
	}
	for name := range invGateChecks {
		if !bound[name] {
			t.Errorf("check %s is named by no invariant binding", name)
		}
	}
	for name := range bound {
		if _, ok := invGateChecks[name]; !ok {
			t.Errorf("invariant binding names unknown check %s", name)
		}
	}
	fixtures := map[string]bool{}
	ents, err := os.ReadDir(filepath.Join("testdata", "inv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".html") {
			fixtures[strings.TrimSuffix(e.Name(), ".html")] = true
		}
	}
	for name := range invGateChecks {
		if !fixtures[name] {
			t.Errorf("check %s has no broken fixture", name)
		}
	}
	for name := range fixtures {
		if _, ok := invGateChecks[name]; !ok {
			t.Errorf("fixture %s.html has no check", name)
		}
	}
}
