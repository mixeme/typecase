package gate_test

import (
	"strings"
	"testing"

	"gitea.mixdep.ru/mix/typecase/internal/catalog"
	"gitea.mixdep.ru/mix/typecase/internal/gate"
)

func catalogEntries() []gate.CatalogEntry {
	var out []gate.CatalogEntry
	for _, e := range catalog.Entries() {
		out = append(out, gate.CatalogEntry{
			Widget: e.Widget,
			State:  e.State,
			HTML:   e.HTML,
		})
	}
	return out
}

func TestL8_gates(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p := gate.Paths(root)
	cat := catalogEntries()

	checks := gate.AllGates
	for _, name := range checks {
		t.Run(string(name), func(t *testing.T) {
			if err := gate.Run(name, p, cat); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestL8_verifiable(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p := gate.Paths(root)
	if err := gate.Run(gate.Verifiable, p, catalogEntries()); err != nil {
		t.Fatal(err)
	}
	if len(gate.AllGates) != 18 {
		t.Fatalf("expected 18 gates, got %d", len(gate.AllGates))
	}
}

// TestConsumerDeps: what a consumer imports pulls in only the dependencies
// L-11.1 names; red with one of them taken out of the list.
func TestConsumerDeps(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckConsumerDeps(root, gate.ConsumerDeps); err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckConsumerDeps(root, gate.ConsumerDeps[1:]); err == nil || !strings.Contains(err.Error(), "golang.org/x/text/unicode/norm") {
		t.Fatalf("without x/text in the list: %v", err)
	}
}
