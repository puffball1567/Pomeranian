package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendConstructorDeferCLI(t *testing.T) {
	header, err := os.ReadFile("../../examples/constructor-defer/trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, enumMapKeyChecked([]byte(strings.ReplaceAll(string(header), "#pragma once", ""))))
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", "../../examples/constructor-defer/bindings.json", "-executable", "../../examples/constructor-defer/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I../../examples/constructor-defer")
}
func TestCPPFrontendConstructorDeferLibrary(t *testing.T) {
	files := map[string]string{
		"cleanup.kirsrc": `import cpp {Step} from "enums";export function Finish(n:uint64):void{Step(uint8(n));}`,
		"main.kirsrc":    `import {Finish as Done} from "./cleanup.kirsrc";import cpp {Reset,Trace} from "enums";class A{value:uint64;constructor(n:uint64){if(n%uint64(2)==uint64(0)){defer Done(n);this.value=n+1;}else{defer Done(n+1);this.value=n+2;}}}export function Run(n:uint64):uint64{Reset();const a=new A(n);return a.value+Trace();}export c function adjusted(n:uint64):uint64{return Run(n);}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "constructor_defer_api", CPPBindings: nativeEnumCatalog(t)})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "constructor_defer_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	const client = `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n){std::cout<<constructor_defer_api::Run(n)<<' '<<adjusted(n)<<'\n';}}`
	dir := t.TempDir()
	trace, err := os.ReadFile("testdata/native_enums.hpp")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client)), "native_enums.hpp": trace} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		expected := n + 1 + n%2 + uint64(uint8(n+n%2))
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, expected, expected)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs / %d values match Go across source cleanup modules and separate C++/scalar C ABI clients", len(nestedStorageInputs()), 2*len(nestedStorageInputs()))
}
