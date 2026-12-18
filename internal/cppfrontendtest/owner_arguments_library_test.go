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

func testOwnerArgumentLibrary(t *testing.T) {
	catalog := ownerArgumentCatalog(t)
	files := ownerArgumentFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateOwnerArguments", "export function EvaluateOwnerArguments", 1)
	files["library.kirsrc"] = `import cpp {Step} from "argument_trace";import {EvaluateOwnerArguments} from "./main.kirsrc";function Read(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}export function Run(seed:int64):string{return EvaluateOwnerArguments(seed);}export c function observed(seed:int64):int64{let p=box(seed%1000);return Read(p,Step(16,3));}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "owner_arguments", CPPBindings: catalog})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "owner_arguments")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "native_owner") || strings.Contains(string(header), "native_counter") {
			t.Fatal("private native owner exposed")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include "native_counter.hpp"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(owner_arguments::Run(seed));std::cout<<' '<<observed(seed)<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}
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
		value := handwrittenOwnerArguments(seed)
		created := int64(4)
		fmt.Fprintln(&want, collectionToken(value).token, seed%1000+3, 0, created, created)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-Itestdata")
	t.Logf("%d inputs: separate C++/C ABI clients, stable owner argument calls and zero live native resources", len(lazyOwnerInputs()))
}
