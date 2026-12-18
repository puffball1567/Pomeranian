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

func testFieldReplacementLibrary(t *testing.T) {
	files := fieldReplacementFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Evaluate", "export function Evaluate", 1)
	files["library.kirsrc"] = `import {Evaluate} from "./main.kirsrc";import {Fresh} from "./resources.kirsrc";import {Forward} from "./replacement.kirsrc";export function Run(seed:int64):string{return Evaluate(seed);}export c function replaced(seed:int64):int64{let r=Fresh(seed%1000);const p=box(seed%1000+42);return Forward(r,p);}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "field_replacement"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "field_replacement")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_owned_scalar") {
		t.Fatal("private owner exposed in public header")
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){Text(field_replacement::Run(seed));std::cout<<' '<<replaced(seed)<<'\n';}}
// @koichiro
`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append(append([]byte("// @koichiro\n"), artifact.Source...), []byte("\n// @koichiro\n")...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := lazyOwnerInputs()
	for _, seed := range rows {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, collectionToken(handwrittenFieldReplacement(seed)).token, seed%1000+42)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs: private Box replacement through separate C++ and scalar C ABI clients", len(rows))
}
