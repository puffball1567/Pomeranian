package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func nativeEnumHarness(t *testing.T, m kir.Module) []byte {
	t.Helper()
	b, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("native enum round trip", err)
	}
	cpp, err := kir.EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range n.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing enum evaluator")
	}
	return append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){for(auto v:%s(x,y))std::cout<<v<<' ';std::cout<<0<<'\\n';}}", symbol))...)
}
func TestCPPFrontendNativeEnums(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir"}, bytes.NewBufferString(nativeEnumSource()))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	input, want := nativeEnumVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 × 179 observations match handwritten Go: 8 scoped enum identities, all fixed integer widths, exact bit patterns, comparisons, native members/calls, snapshots and ordered effects")
}
