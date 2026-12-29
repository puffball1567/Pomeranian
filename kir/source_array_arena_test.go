package kir

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"slices"
	"strings"
	"testing"
)

func TestKoichiroArenaModesSurviveKIRTransport(t *testing.T) {
	typ := DynamicArrayType(TypeI64)
	literal := Expression{Op: "dynamic-new", Type: typ, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "42"}}}
	direct := ownedDeclare("left", literal)
	wrapped := ownedDeclare("right", literal)
	direct.KoichiroArena, wrapped.KoichiroArenaAlloc = true, true
	m := Module{Version: Version, Name: "array_arena", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{
		Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{
			direct, wrapped, ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"}),
		},
	}}}
	raw, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := []koichirochecks.ArenaUse{{Payload: "i64", Direct: true, Wrapped: true}}
	if !decoded.NeedsSourceKoichiro() || !slices.Equal(decoded.KoichiroArrayArenas(), want) {
		t.Fatal("serialized KIR lost an arena allocation mode")
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(code); strings.Count(text, "// @arena kir_array_region_i64") != 1 ||
		strings.Count(text, "// @arena_alloc(region)") != 1 ||
		!strings.Contains(text, "return kir_build_array_region_i64(") ||
		!strings.Contains(text, "return kir_build_borrowed_array_region_i64(") {
		t.Fatal("two modes must share one arena family and keep distinct construction paths")
	}
	m.Functions[0].Body[0].Value = &Expression{Op: "constant", Type: TypeI64, Value: "42"}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "Koichiro arena annotations require") {
		t.Fatalf("accepted an arena annotation on a nonliteral: %v", err)
	}
}

func TestKoichiroArenaAndOrdinaryEmptyLiterals(t *testing.T) {
	typ := DynamicArrayType(TypeU16)
	empty := Expression{Op: "dynamic-new", Type: typ}
	direct := ownedDeclare("direct", empty)
	direct.KoichiroArena = true
	wrapped := ownedDeclare("wrapped", empty)
	wrapped.KoichiroArenaAlloc = true
	m := Module{Version: Version, Name: "mixed_array_arena", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{
		Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{
			ownedDeclare("plain", empty), direct, wrapped,
			ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"}),
		},
	}}}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, init := range []string{
		" = std::vector<std::uint16_t>{};",
		"return kir_build_array_region_u16({});",
		"return kir_build_borrowed_array_region_u16({});",
	} {
		if strings.Count(string(code), init) != 1 {
			t.Errorf("expected one initialization with %q", init)
		}
	}
}
