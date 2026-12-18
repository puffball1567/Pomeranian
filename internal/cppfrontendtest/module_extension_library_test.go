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

func testModuleExtensionLibrary(t *testing.T) {
	files := map[string]string{"core.kirsrc": `function Seed():int64{return 3;}export function Increase(this:int64,step:int64=Seed()):int64{return this+step;}`, "api.kirsrc": `export {Increase as Plus} from "./core.kirsrc";`, "main.kirsrc": `import {Plus} from "./api.kirsrc";function Seed():int64{return 99;}export function Run(v:int64):int64{return v.Plus();}export c function runC(v:int64):int64{return v.Plus();}`}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "module_extensions"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "module_extensions")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"Increase", "Plus", "Seed", "$module"} {
			if strings.Contains(string(header), name) {
				t.Fatal("source extension leaked into native API", name)
			}
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<module_extensions::Run(n)<<' '<<runC(n)<<'\n';}`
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
		v := n + 3
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
