package kir

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"slices"
	"strings"
	"testing"
)

func TestKoichiroVariantSurvivesKIRTransport(t *testing.T) {
	arrayType := DynamicArrayType(TypeI64)
	array := Expression{Op: "dynamic-new", Type: arrayType}
	read := Expression{Op: "dynamic-read", Type: dynamicArrayResult(TypeI64), Arguments: []Expression{
		ownedVar("items", arrayType), {Op: "constant", Type: TypeI64, Value: "0"},
	}}
	marked := ownedDeclare("item", read)
	marked.KoichiroVariant = true
	m := Module{Version: Version, Name: "variant", Entry: "entry", Memory: MemoryHosted, Functions: []Function{{
		Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{
			ownedDeclare("items", array), marked, ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"}),
		},
	}}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := decoded.SourceKoichiroChecks()
	if err != nil || !decoded.NeedsSourceKoichiro() || checks&koichirochecks.TaggedUnions == 0 ||
		!slices.Equal(decoded.KoichiroVariantPayloads(), []string{"i64"}) {
		t.Fatalf("serialized KIR lost the checked tagged union: %v", err)
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(code); !strings.Contains(text, "// @typecheck file\n") ||
		!strings.Contains(text, "kir_dynamic_arg0.at(static_cast<std::size_t>(kir_dynamic_arg1))") ||
		!strings.Contains(text, "if (item->tag == 1) {\n    const auto value = item->payload.value;") ||
		!strings.Contains(text, "kir_variant_state{0, {.empty = 0}}") {
		t.Fatal("generated C++ lost the active-member restriction")
	}
	m.Functions[0].Body[1].KoichiroMem = true
	if err := Validate(m); err == nil {
		t.Fatal("accepted unrelated allocation metadata for the union")
	}
}
