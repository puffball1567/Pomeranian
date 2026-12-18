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

func restOverloadLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := restOverloadFiles()
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "rest_groups"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "rest_groups")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Gather", "Hybrid", "Defaults", "std::function"} {
		if strings.Contains(string(a.Header), name) || strings.Contains(string(cabi), name) {
			t.Fatal("private rest group leaked into native API", name)
		}
	}
	return a, cabi
}

func testRestOverloadLibrary(t *testing.T) {
	a, cabi := restOverloadLibrary(t)
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<rest_groups::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), a.Source...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 31, 255, 1<<63 - 1} {
		score := n%31 + int64(2*len("a\x00🐱")+len("changed")+len("owned-012345678901234567890")+len("default")+1+3+2)
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
