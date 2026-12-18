package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendModuleArrowsLibrary(t *testing.T) {
	const source = `const Next=<T extends integer>(value:T):T=>value+T(1);export function Evaluate(value:int64):int64{return Next(value);}export c function increment(value:int64):int64{return Evaluate(value);}`
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "module_arrows"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "module_arrows")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "template<") || strings.Contains(string(a.Header), "Next") {
		t.Fatal("private arrow escaped public header")
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <bit>
#include <iostream>
int main(){std::uint64_t word=0;while(std::cin>>word){const auto value=std::bit_cast<std::int64_t>(word);std::cout<<static_cast<std::uint64_t>(module_arrows::Evaluate(value))<<' '<<static_cast<std::uint64_t>(increment(value))<<'\n';}}
// @koichiro
// @spatial
// @initcheck
`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, v := range taskDataInputs() {
		fmt.Fprintln(&input, v.x)
		fmt.Fprintln(&want, v.x+1, v.x+1)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String())
}
func TestCPPFrontendModuleArrowsBoundaries(t *testing.T) {
	const source = `const Id=<T>(v:T):T=>v;function result():int64{return Id(42);}`
	b, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
	if err == nil || len(b) != 0 {
		t.Fatal("unresolved generic arrow escaped freestanding profile", err)
	}
	for _, s := range []string{`export const Id=<T>(v:T):T=>v;`, `export c const Id=<T>(v:T):T=>v;`} {
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "invalid_arrow"}, strings.NewReader(s))
		if err == nil || len(b) != 0 {
			t.Fatal("generic arrow escaped public native ABI", err)
		}
	}
}
