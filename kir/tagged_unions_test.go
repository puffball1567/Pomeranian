package kir

import (
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"slices"
	"strings"
	"testing"
)

func TestTaggedUnionKIR(t *testing.T) {
	u := Type("union:i16:u64")
	left := Expression{Op: "constant", Type: TypeI16, Value: "-32768"}
	makeLeft := Expression{Op: "union-first", Type: u, Arguments: []Expression{left}}
	readRight := Expression{Op: "union-read-second", Type: dynamicArrayResult(TypeU64), Arguments: []Expression{makeLeft}}
	m := Module{Version: Version, Name: "unions", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{
			{Op: "discard", Value: &readRight},
			ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"}),
		},
	}}}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := decoded.SourceKoichiroChecks()
	if err != nil || checks&koichirochecks.TaggedUnions == 0 || !decoded.NeedsSourceKoichiro() ||
		!slices.Equal(decoded.KoichiroVariantPayloads(), []string{"union_second_i16_u64"}) {
		t.Fatalf("union proof obligation was lost across KIR: %v", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(cpp), "if (item->tag == 2) {\n    const auto value = item->payload.second;") {
		t.Fatalf("active-member guard missing: %v", err)
	}
	invalid := readRight
	invalid.Type = dynamicArrayResult(TypeI16)
	m.Functions[0].Body[0].Value = &invalid
	if err := Validate(m); err == nil {
		t.Fatal("accepted a projection with the wrong member type")
	}
	invalid = makeLeft
	invalid.Op = "union-second"
	m.Functions[0].Body[0].Value = &invalid
	if err := Validate(m); err == nil {
		t.Fatal("accepted a constructor with the wrong member type")
	}
}
