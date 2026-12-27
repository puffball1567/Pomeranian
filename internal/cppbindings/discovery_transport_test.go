package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func discoveryASTFixture() discoveryNode {
	probe := discoveryNode{Kind: "NamespaceDecl", Name: discoveryProbe}
	native := []string{"signed char", "unsigned char", "short", "unsigned short", "int", "unsigned int", "long long", "unsigned long long", "bool", "float", "double"}
	for i, s := range discoveryScalars {
		probe.Inner = append(probe.Inner, discoveryNode{Kind: "TypeAliasDecl", Name: s.name, Type: discoveryType{Qual: s.native, Desugared: native[i]}})
	}
	return discoveryNode{Kind: "TranslationUnitDecl", Inner: []discoveryNode{probe, {Kind: "FunctionDecl", Name: "wide", Mangled: "_Z4widex", Type: discoveryType{Qual: "long long (long long) noexcept"}, Inner: []discoveryNode{{Kind: "ParmVarDecl", Type: discoveryType{Qual: "long long"}}}}}}
}

func TestDiscoveryTargetAndASTBoundaries(t *testing.T) {
	p := discoveryTestPlan()
	p.Functions = []DiscoverySelection{{Name: "Wide", Symbol: "wide", TrustReason: "Reviewed scalar function."}}
	encode := func(n discoveryNode) []byte {
		t.Helper()
		b, err := json.Marshal(n)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	root := discoveryASTFixture()
	b, err := GenerateDiscoveredCatalog(bytes.NewReader(encode(root)), p)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]Import{{Library: "sample", Names: []Selection{{Name: "Wide"}}}}, nil)
	if err != nil || f[0].Result != kir.TypeI64 {
		t.Fatal("target ABI mapping lost", err)
	}
	root.Inner[1].Type.Qual = "long (long) noexcept"
	root.Inner[1].Inner[0].Type.Qual = "long"
	if _, err := GenerateDiscoveredCatalog(bytes.NewReader(encode(root)), p); err == nil {
		t.Fatal("same-width but different native type accepted")
	}
	computed := discoveryASTFixture()
	computed.Inner[1].Type.Qual = "long long (long long) noexcept(policy)"
	if out, err := GenerateDiscoveredCatalog(bytes.NewReader(encode(computed)), p); err == nil || len(out) != 0 {
		t.Fatal("AST-only discovery emitted an unchecked computed noexcept binding")
	}
	for _, bad := range [][]byte{[]byte(`{`), []byte(`{"kind":"FunctionDecl"}`), []byte(`{"kind":"TranslationUnitDecl"}`), append(encode(discoveryASTFixture()), []byte(`{}`)...)} {
		if _, err := GenerateDiscoveredCatalog(bytes.NewReader(bad), p); err == nil {
			t.Fatal("invalid AST accepted")
		}
	}
	deep := discoveryNode{Kind: "TranslationUnitDecl"}
	for i := 0; i < 258; i++ {
		deep = discoveryNode{Kind: "NamespaceDecl", Name: "nested", Inner: []discoveryNode{deep}}
	}
	deep = discoveryNode{Kind: "TranslationUnitDecl", Inner: []discoveryNode{deep}}
	if _, err := readDiscoveryAST(bytes.NewReader(encode(deep))); err == nil {
		t.Fatal("deep declaration inventory accepted")
	}
	throwing := discoveryASTFixture()
	throwing.Inner[1].Type.Qual = "long long (long long) noexcept(false)"
	if out, err := GenerateDiscoveredCatalog(bytes.NewReader(encode(throwing)), p); err == nil || len(out) != 0 {
		t.Fatal("AST-only discovery emitted a potentially throwing binding")
	}
	for _, q := range []string{"int (*() noexcept)(int)", "int (int) __attribute__((stdcall))"} {
		if _, _, err := discoveryFunctionType(q); err == nil {
			t.Fatal("unsupported function shape accepted", q)
		}
	}
	called := false
	bounded := discoveryBuffer{limit: 8, cancel: func() { called = true }}
	bounded.Write([]byte(strings.Repeat("x", 16)))
	bounded.Write([]byte("more"))
	if bounded.Len() != 8 || !bounded.exceeded || !called {
		t.Fatal("AST capture is not bounded")
	}
}
