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

func testSavedRestMethodLibrary(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `function Seed():int64{return 3;}export function Sum(this:int64,head:int64=Seed(),...xs:Array<int64>):int64{let out=this+head;for(const n of xs){out+=n;}return out;}`,
		"api.kirsrc":  `export {Sum as Add} from "./core.kirsrc";`,
		"main.kirsrc": `import {Add} from "./api.kirsrc";function Seed():int64{return 99;}export function Run(v:int64):int64{const f=v.Add;const g=f;g?.();return (g)(1,...[2,3]);}export c function runC(v:int64):int64{const f=v.Add;return f();}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "saved_rest"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "saved_rest")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{artifact.Header, cabi} {
		for _, name := range []string{"Sum", "Add", "Seed", "$module"} {
			if strings.Contains(string(h), name) {
				t.Fatal("private saved method leaked", name)
			}
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<saved_rest::Run(n)<<' '<<runC(n)<<'\n';}`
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
		fmt.Fprintln(&want, n+6, n+3)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
