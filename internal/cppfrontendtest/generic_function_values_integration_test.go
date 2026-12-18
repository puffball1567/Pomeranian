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

func genericFunctionValueLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := genericFunctionValueFiles()
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}export function Get():(value:int64)=>int64{return API.Copy<int64>;}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "generic_values"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "generic_values")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"template", "Copy", "ArrayCopy", "std::function"} {
		if strings.Contains(string(artifact.Header), name) || strings.Contains(string(cabi), name) {
			t.Fatal("generic implementation leaked into native interface", name)
		}
	}
	return artifact, cabi
}

func testGenericFunctionValueLibrary(t *testing.T) {
	artifact, cabi := genericFunctionValueLibrary(t)
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;const auto identity=generic_values::Get();while(std::cin>>n)std::cout<<generic_values::Run(n)<<' '<<runC(n)<<' '<<identity(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 31, 255, 1<<63 - 1} {
		score := n%31 + int64(len("a\x00🐱")+len("owned-012345678901234567890")+len("changed")+len("a\x00🐱")+len("changed"))
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score, n)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
