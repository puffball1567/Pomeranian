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

func moduleOverloadLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	files := moduleOverloadFiles(true)
	files["main.kirsrc"] += `export function Run(value:int64):int64{return Evaluate(value);}export c function runC(value:int64):int64{return Evaluate(value);}`
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "module_overloads"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "module_overloads")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"Pick", "Echo", "Own", "Clone", "PrivateDefault"} {
			if strings.Contains(string(header), name) {
				t.Fatal("source overload group leaked into native API", name)
			}
		}
	}
	return artifact, cabi
}

func testModuleOverloadLibrary(t *testing.T) {
	artifact, cabi := moduleOverloadLibrary(t)
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<module_overloads::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-1 << 63, -255, -31, -1, 0, 1, 31, 255, 1<<63 - 1} {
		fmt.Fprintln(&input, n)
		score := functionOverloadOracle(n)
		fmt.Fprintln(&want, score, score)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
