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

func TestCPPFrontendConstructorStaticCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/constructor-static/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendConstructorStaticLibrary(t *testing.T) {
	files := map[string]string{
		"math.kirsrc": `export function Next(v:uint64):uint64{return v+1;}`,
		"main.kirsrc": `import * as Math from "./math.kirsrc";namespace Helpers{namespace Scalar=Math;}class H{static set increment(p:Box<uint64>){boxWrite(p,Helpers.Scalar.Next(boxRead(p)));}}class A{value:uint64;constructor(n:uint64){if(n%uint64(2)==uint64(0)){let p=box(n);H.increment=p;this.value=boxRead(p);}else{let p=box(n+1);H.increment=p;this.value=boxRead(p);}}}export function Run(n:uint64):uint64{return new A(n).value;}export c function adjusted(n:uint64):uint64{return Run(n);}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "constructor_static_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "constructor_static_api")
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
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<constructor_static_api::Run(n)<<' '<<adjusted(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		expected := n + 1 + n%2
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, expected, expected)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs / %d values match Go across source helper modules and separate C++/scalar C ABI clients", len(nestedStorageInputs()), 2*len(nestedStorageInputs()))
}
