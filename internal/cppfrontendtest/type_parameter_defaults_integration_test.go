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

func typeParameterDefaultLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := typeParameterDefaultFiles()
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}export function Get():(v:int64)=>int64{return API.Ops.Common;}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "type_defaults"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "type_defaults")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"template", "PacketCopy", "Common", "std::function"} {
		if strings.Contains(string(artifact.Header), name) || strings.Contains(string(cabi), name) {
			t.Fatal("private type defaults leaked into native API", name)
		}
	}
	return artifact, cabi
}

func testTypeParameterDefaultLibrary(t *testing.T) {
	artifact, cabi := typeParameterDefaultLibrary(t)
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;const auto identity=type_defaults::Get();while(std::cin>>n)std::cout<<type_defaults::Run(n)<<' '<<runC(n)<<' '<<identity(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 31, 255, 1<<63 - 1} {
		score := n%31 + int64(len("a\x00🐱")+len("owned-012345678901234567890")+len("changed")+3+4)
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score, n)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
