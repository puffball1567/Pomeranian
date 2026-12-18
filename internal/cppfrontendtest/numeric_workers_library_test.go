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

func testNumericWorkerLibrary(t *testing.T) {
	files := numericWorkerFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Run", "export function Run", 1)
	files["library.kirsrc"] = fmt.Sprintf(`import {Run} from "./main.kirsrc";export function Evaluate(a:uint64,b:uint32,x:uint64,y:uint64):[%d]uint64{return Run(a,b,x,y);}export c function count(a:uint64,b:uint32,x:uint64,y:uint64):uint64{return Run(a,b,x,y)[%d];}`, numericWorkerFields+4, numericWorkerFields+1)
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "numeric_workers"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "numeric_workers")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{a.Header, cabi} {
		if strings.Contains(string(h), "kir_channel_state") || strings.Contains(string(h), "shared_future") {
			t.Fatal("private concurrent state in public header")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t a,x,y;std::uint32_t b;while(std::cin>>a>>b>>x>>y){for(auto v:numeric_workers::Evaluate(a,b,x,y)){std::cout<<v<<' ';}std::cout<<count(a,b,x,y)<<'\n';}}
// @koichiro
`
	d := t.TempDir()
	for name, b := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(d, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-pthread"}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := numericWorkerVectors(true)
	checkNativeLibraryClient(t, d, input, want, "-pthread", "-fsanitize=float-cast-overflow")
}
