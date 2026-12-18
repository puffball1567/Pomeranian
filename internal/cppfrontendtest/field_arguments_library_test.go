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

func testFieldArgumentLibrary(t *testing.T) {
	files := fieldArgumentFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateFieldArguments", "export function EvaluateFieldArguments", 1)
	files["library.kirsrc"] = `import cpp {Step} from "argument_trace";import {EvaluateFieldArguments} from "./main.kirsrc";import {Fresh,ViewBox} from "./fields.kirsrc";export function Run(seed:int64):string{return EvaluateFieldArguments(seed);}export c function observed(seed:int64):int64{const r=Fresh(seed%1000);return ViewBox(r.left,Step(22,3));}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "field_arguments", CPPBindings: ownerArgumentCatalog(t)})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "field_arguments")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(h), "kir_box") || strings.Contains(string(h), "Packet") {
			t.Fatal("private owner leaked through public ABI")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){Text(field_arguments::Run(seed));std::cout<<' '<<observed(seed)<<'\n';}}
// @koichiro
`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append(append([]byte("// @koichiro\n"), artifact.Source...), []byte("\n// @koichiro\n")...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir, "-Itestdata"}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, collectionToken(handwrittenFieldArguments(seed)).token, seed%1000+3)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-Itestdata")
	t.Logf("%d Go inputs: separate C++ string and scalar C ABI clients, private packet field borrows", len(lazyOwnerInputs()))
}
