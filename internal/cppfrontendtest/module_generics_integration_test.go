package cppfrontendtest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func moduleGenericLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := moduleGenericFiles(true)
	files["main.kirsrc"] += `export function Run(n:int64):int64{return Score(n);}export c function runC(n:int64):int64{return Score(n);}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "module_generics"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "module_generics")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"template", "LocalIdentity", "GDCollect", "vector", "PrivateCount"} {
			if strings.Contains(string(header), name) {
				t.Fatal("source generic leaked into native public API", name)
			}
		}
	}
	return artifact, cabi
}

func testModuleGenericLibrary(t *testing.T) {
	artifact, cabi := moduleGenericLibrary(t)
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<module_generics::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -2, -1, 0, 1, 2, 3, 4, 5, 1<<63 - 1} {
		length := collectionOffset(3, n)
		score := int64(length*100+1+len("a\x00🐱")+len("owned-012345678901234567890")) + n
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
