package cppbindings

import (
	"slices"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCRecordFieldDeclarators(t *testing.T) {
	var g cGenerator
	g.index.typedefs = map[string]cNode{
		"Row":  {Type: discoveryType{Qual: "int[3]"}},
		"Grid": {Type: discoveryType{Qual: "Row[2]"}},
		"Loop": {Type: discoveryType{Qual: "Loop"}},
	}
	for _, spelling := range []string{"Grid", "const Grid", "Row const[2]", "Row[2]", "int[2][3]"} {
		typ, err := g.recordField(spelling, 1)
		if err != nil || typ != kir.ArrayType(2, kir.ArrayType(3, kir.TypeI32)) {
			t.Errorf("%s: got %q, %v", spelling, typ, err)
		}
	}
	for _, spelling := range []string{"Loop", "int[]", "int[0]", "Row[]", "int[2", "int[1]x", "int[2][n]", "int (*)[4]", "int *[4]", "Grid" + strings.Repeat("[1]", 7)} {
		if _, err := g.recordField(spelling, 1); err == nil {
			t.Errorf("accepted %q", spelling)
		}
	}
}

func TestCFunctionPrototypeSelection(t *testing.T) {
	legacy := cNode{Type: discoveryType{Qual: "int ()"}}
	prototype := cNode{Type: discoveryType{Qual: "int (void)"}}
	alias := cNode{Type: discoveryType{Qual: "Query", Desugared: "int (void)"}}
	for _, declarations := range [][]cNode{{legacy, prototype}, {prototype, legacy}, {alias}} {
		var g cGenerator
		g.index.functions = map[string][]cNode{"query": declarations}
		got, err := g.function("query")
		if err != nil || got.Type.Qual != "int (void)" {
			t.Errorf("prototype: got %+v, %v", got, err)
		}
	}
	for _, decl := range []cNode{legacy, {Type: discoveryType{Qual: "Query", Desugared: "int ()"}}, {Variadic: true}} {
		var g cGenerator
		g.index.functions = map[string][]cNode{"query": {decl}}
		if _, err := g.function("query"); err == nil {
			t.Errorf("accepted %+v", decl)
		}
	}
}

func TestCHeaderStandard(t *testing.T) {
	for _, standard := range []string{"", "c11", "c17", "c23", "c++20", "c17 -DOTHER"} {
		h := CHeader{Name: "tiles", Header: "api.h", Standard: standard, Implementation: []string{"api.c"}}
		want, valid := map[string]string{"": "c11", "c11": "c11", "c17": "c17"}[standard]
		err := ValidateCHeaders([]CHeader{h})
		if (err == nil) != valid {
			t.Errorf("standard %q: %v", standard, err)
		}
		if valid {
			args, err := koichiroCFlags(h, DiscoveryOptions{})
			if err != nil || !slices.Equal(args, []string{"--", "-x", "c", "-std=" + want}) {
				t.Errorf("standard %q: %v, %v", standard, args, err)
			}
		}
	}
}

func TestCRecordBitFieldTypes(t *testing.T) {
	g := cGenerator{index: cIndex{
		typedefs: map[string]cNode{"ChannelBits": {Type: discoveryType{Qual: "unsigned int"}}},
		tags: map[string]cNode{"struct Bits": {
			Complete: true,
			Inner: []cNode{
				{Kind: "FieldDecl", Bitfield: true, Type: discoveryType{Qual: "unsigned int"}},
				{Kind: "FieldDecl", Name: "delta", Bitfield: true, Type: discoveryType{Qual: "int"}},
				{Kind: "FieldDecl", Name: "channel", Bitfield: true, Type: discoveryType{Qual: "ChannelBits"}},
				{Kind: "FieldDecl", Name: "enabled", Bitfield: true, Type: discoveryType{Qual: "_Bool"}},
			},
		}},
	}}
	got, err := g.value(cType{base: "struct Bits"}, 0)
	want := kir.RecordType([]kir.RecordField{{Name: "delta", Type: kir.TypeI32}, {Name: "channel", Type: kir.TypeU32},
		{Name: "enabled", Type: kir.TypeBool}})
	if err != nil || got != want {
		t.Fatalf("bit-field record: %v, %v", got, err)
	}
	for spelling, expected := range map[string]kir.Type{
		"const int": kir.TypeI32, "unsigned char": kir.TypeU8, "signed char": kir.TypeI8,
		"const short": kir.TypeI16, "unsigned short": kir.TypeU16, "long": kir.TypeI64,
		"unsigned long long": kir.TypeU64,
	} {
		if actual, err := g.recordMember(cNode{Bitfield: true, Type: discoveryType{Qual: spelling}}, 1); err != nil || actual != expected {
			t.Errorf("%q: got %v, %v", spelling, actual, err)
		}
	}
	for _, spelling := range []string{"volatile int", "char", "enum Mode", "float", "unsigned int *", "int[2]"} {
		if _, err := g.recordMember(cNode{Bitfield: true, Type: discoveryType{Qual: spelling}}, 1); err == nil {
			t.Errorf("accepted unsupported bit-field %q", spelling)
		}
	}
}
