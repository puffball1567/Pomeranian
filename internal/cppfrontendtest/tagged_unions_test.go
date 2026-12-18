package cppfrontendtest

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendFreestandingTaggedUnions(t *testing.T) {
	binary := buildFrontend(t)
	fixture, err := os.ReadFile("../../examples/freestanding-unions/main.pome")
	if err != nil {
		t.Fatal(err)
	}
	raw, diagnostic, err := invoke(t, binary, string(fixture))
	if err != nil {
		t.Fatalf("compile source: %v\n%s", err, diagnostic)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"union_first_i16_u64", "union_second_bool_bool", "union_second_i16_u64"}
	if module.Memory != "" || !module.NeedsSourceKoichiro() || !slices.Equal(module.KoichiroVariantPayloads(), want) {
		t.Fatalf("wrong storage profile or projections: %s, %v", module.Memory, module.KoichiroVariantPayloads())
	}
}

func TestCPPFrontendTaggedUnionRejections(t *testing.T) {
	binary := buildFrontend(t)
	for _, tc := range []struct{ body, want string }{
		{`const x = unionFirst<string, int16>("x"); return 0;`, "fixed-width integers or boolean"},
		{`const x = unionSecond<int16, uint64>(true); return 0;`, "selected member type"},
		{`const x = unionReadFirst(42); return 0;`, "requires a Union value"},
		{`const x = unionFirst<int16>(42); return 0;`, "two explicit member types"},
	} {
		raw, diagnostic, err := invoke(t, binary, "function result():int64 { "+tc.body+" }")
		if err == nil || len(raw) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Fatalf("expected %q: %v\n%s\n%s", tc.want, err, diagnostic, raw)
		}
	}
}
