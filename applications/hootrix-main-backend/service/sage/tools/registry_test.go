package tools

import (
	"testing"

	"hootrix-main-backend/service/sage/turn"
)

func TestRegistry_allNamesMatchDefinitions(t *testing.T) {
	names := AllNames()
	defs := definitions()
	if len(names) != len(defs) {
		t.Fatalf("AllNames len=%d definitions len=%d", len(names), len(defs))
	}
	seen := make(map[string]struct{}, len(names))
	for _, n := range names {
		if _, ok := seen[n]; ok {
			t.Fatalf("duplicate name in AllNames: %s", n)
		}
		seen[n] = struct{}{}
	}
	for _, d := range defs {
		if _, ok := seen[d.Name]; !ok {
			t.Fatalf("definition %s missing from AllNames", d.Name)
		}
	}
}

func TestRegistry_everyToolHasSpec(t *testing.T) {
	c := turn.Context{TraceID: "t1", Locale: "en"}
	plan := turn.ExecutionPlan{AllowWeb: true}
	index := specIndex(c, plan)
	for _, name := range AllNames() {
		if _, ok := index[name]; !ok {
			t.Fatalf("missing spec for %s", name)
		}
	}
	if len(index) < len(AllNames()) {
		t.Fatalf("spec index has extras or missing: got %d want >= %d", len(index), len(AllNames()))
	}
}

func TestRegistry_catalogMatchesDefinitions(t *testing.T) {
	byDef := definitionByName()
	for _, e := range catalog() {
		d, ok := byDef[e.Name]
		if !ok {
			t.Fatalf("catalog entry %s not in definitions", e.Name)
		}
		if e.Family != d.Family || e.ScopedOnly != d.ScopedOnly || e.NeedsCache != d.NeedsCache {
			t.Fatalf("catalog drift for %s: %+v vs %+v", e.Name, e, d)
		}
	}
}

func TestEnsureInList(t *testing.T) {
	got := EnsureInList([]string{"a", "b"}, "b", "c")
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("got %v", got)
	}
}
