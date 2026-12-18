package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNamespaceAliasLibrary(t *testing.T) {
	files := map[string]string{
		"plus.kirsrc": `namespace Math{namespace Core{function add(x:uint64,y:uint64):uint64{return x+y;}}}namespace Local=Math.Core;export function Work(x:uint64,y:uint64):uint64{return Local.add(x,y);}`,
		"next.kirsrc": `namespace Math{namespace Core{function add(x:uint64,y:uint64):uint64{return x+y+uint64(1);}}}namespace Local=Math.Core;export function Work(x:uint64,y:uint64):uint64{return Local.add(x,y);}`,
		"main.kirsrc": `import * as Plus from "./plus.kirsrc";import * as Next from "./next.kirsrc";namespace Math{namespace Core{function add(x:uint64,y:uint64):uint64{return x^y;}}}namespace Local=Math.Core;export function Run(x:uint64,y:uint64):uint64{return Plus.Work(x,y)^Next.Work(x,y)^Local.add(x,y);}export c function total(x:uint64,y:uint64):uint64{return Plus.Work(x,y);}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "alias_api"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "alias_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "_namespace_") || strings.Contains(string(cabi), "_namespace_") {
		t.Fatal("private source namespace target escaped public ABI")
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y)std::cout<<alias_api::Run(x,y)<<' '<<total(x,y)<<'\n';}`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(artifact.Source), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		fmt.Fprintln(&want, (x+y)^(x+y+1)^(x^y), x+y)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String())
	t.Logf("%d inputs / %d full values: three source modules with independent same-named nested namespaces and private aliases, module namespace imports and separate public C++/C ABI calls", len(nestedStorageInputs()), len(nestedStorageInputs())*2)
}
