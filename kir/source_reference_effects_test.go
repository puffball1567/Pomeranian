package kir

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"strings"
	"testing"
)

func TestSourceReferenceEffects(t *testing.T) {
	m := ownedArrayModule()
	m.Functions[2].ReferenceEffects = map[string]ReferenceEffect{"xs": ReferencePreserves}
	m.Functions[3].ReferenceEffects = map[string]ReferenceEffect{"xs": ReferenceInvalidates}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := m.SourceKoichiroChecks()
	if err != nil || checks != koichirochecks.References || !m.NeedsSourceKoichiro() {
		t.Fatalf("missing reference verification obligation: %v (%v)", checks, err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// @preserves(p0)", "// @invalidates(p0)", "// @refcheck"} {
		if !strings.Contains(string(cpp), want) {
			t.Fatalf("missing generated contract %q", want)
		}
	}
	for _, tc := range []struct {
		index      int
		name       string
		effect     ReferenceEffect
		diagnostic string
	}{
		{2, "missing", ReferencePreserves, "names an unknown parameter"},
		{2, "xs", ReferenceInvalidates, "borrowed mutably"},
		{2, "xs", ReferenceEffect("preserves)\n// @unsafe"), "invalid reference effect"},
		{4, "xs", ReferencePreserves, "nonconsumed Array parameter"},
	} {
		bad, err := Decode(encoded)
		if err != nil {
			t.Fatal(err)
		}
		bad.Functions[tc.index].ReferenceEffects = map[string]ReferenceEffect{tc.name: tc.effect}
		if out, err := EmitCPP(bad); len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("expected %q, got %v", tc.diagnostic, err)
		}
	}
}
