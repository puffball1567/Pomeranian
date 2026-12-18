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

func TestCPPFrontendConstructorTryFieldsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/constructor-try-fields/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendConstructorTryFieldsLibrary(t *testing.T) {
	checkConstructorTryFieldsLibrary(t, `import {Check} from "./errors.kirsrc";class A{value:uint64;constructor(n:uint64){const code=int64(n%uint64(97))-48;try{Check(code);this.value=n+1;}catch(error){this.value=n+uint64(error)+2;}}}export function Run(n:uint64):uint64{return new A(n).value;}export c function adjusted(n:uint64):uint64{return Run(n);}`)
}

func checkConstructorTryFieldsLibrary(t *testing.T, mainSource string) {
	t.Helper()
	files := map[string]string{"errors.kirsrc": `export function Check(v:int64):void{if(v<0){throw v;}}`, "main.kirsrc": mainSource}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "constructor_try_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "constructor_try_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(a.Header, []byte("kir_source_error")) || !bytes.Contains(a.Header, []byte("noexcept")) {
		t.Fatal("initializer error escaped public boundary")
	}
	const client = `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n){std::cout<<constructor_try_api::Run(n)<<' '<<adjusted(n)<<'\n';}}`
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
		expected := n + 1
		code := int64(n%97) - 48
		if code < 0 {
			expected = n + uint64(code) + 2
		}
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, expected, expected)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs / %d values match Go across imported validation helpers and separate C++/scalar C ABI clients", len(nestedStorageInputs()), 2*len(nestedStorageInputs()))
}
