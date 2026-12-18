package cppfrontendtest

import (
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeUnionMembers(t *testing.T) {
	binary := buildFrontend(t)
	source, err := os.ReadFile("../../examples/native-union-members/main.pome")
	if err != nil {
		t.Fatal(err)
	}
	raw, diagnostic, err := invoke(t, binary, string(source))
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostic)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	code, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"union kir_native_union_", "std::int16_t errorCode;", "std::uint64_t timestamp;",
		".timestamp = 42", "return l0.timestamp;",
	} {
		if !strings.Contains(string(code), want) {
			t.Fatalf("missing native C++ %q", want)
		}
	}
	if !module.NeedsSourceKoichiro() || strings.Contains(string(code), "kir_tagged_union") {
		t.Fatal("native union must require Koichiro and preserve tag-free storage")
	}
}
