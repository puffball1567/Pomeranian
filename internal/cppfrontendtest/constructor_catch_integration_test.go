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

func TestCPPFrontendConstructorCatchCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/constructor-catch/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendConstructorCatchLibrary(t *testing.T) {
	files := map[string]string{"errors.kirsrc": `export function Raise(v:int64):void{throw v;}`, "main.kirsrc": `import {Raise} from "./errors.kirsrc";class A{value:uint64;constructor(n:uint64){if(n%uint64(2)==uint64(0)){let total=n;try{Raise(int64(n%uint64(97))-48);total+=2;}catch(error){total+=uint64(error)+3;}this.value=total;}else{let total=n;try{throw int64(n%uint64(13))-6;}catch(error){error++;total+=uint64(error);}this.value=total;}}}export function Run(n:uint64):uint64{return new A(n).value;}export c function adjusted(n:uint64):uint64{return Run(n);}`}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "constructor_catch_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "constructor_catch_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(a.Header, []byte("kir_source_error")) || !bytes.Contains(a.Header, []byte("noexcept")) {
		t.Fatal("source error leaked into public boundary")
	}
	const client = `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n){std::cout<<constructor_catch_api::Run(n)<<' '<<adjusted(n)<<'\n';}}`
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
		code := int64(n%13) - 5
		if n%2 == 0 {
			code = int64(n%97) - 45
		}
		expected := n + uint64(code)
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, expected, expected)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs / %d values match Go across imported error helpers and separate C++/scalar C ABI clients", len(nestedStorageInputs()), 2*len(nestedStorageInputs()))
}
