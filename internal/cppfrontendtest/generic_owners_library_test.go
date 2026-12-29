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

func testGenericOwnerLibrary(t *testing.T) {
	files := genericOwnerFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateGenericOwners", "export function EvaluateGenericOwners", 1)
	files["library.kirsrc"] = `import cpp {Step} from "argument_trace";import {Read} from "./generic.kirsrc";import {EvaluateGenericOwners} from "./main.kirsrc";export function Run(seed:int64):string{return EvaluateGenericOwners(seed);}export c function observed(seed:int64):int64{const owner:Box<int64>=box(1);return Read<int64>(owner,Step(40,seed%1000+3));}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "generic_owners", CPPBindings: ownerArgumentCatalog(t)})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "generic_owners")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "kir_owned_scalar") || strings.Contains(string(header), "native_owner") {
			t.Fatal("private generic owner leaked through ABI")
		}
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include "native_counter.hpp"
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(generic_owners::Run(seed));std::cout<<' '<<observed(seed)<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}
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
		fmt.Fprintln(&want, collectionToken(handwrittenGenericOwners(seed)).token, seed%1000+3, 0, 3, 3)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-Itestdata")
	t.Logf("%d Go inputs: separate C++/scalar C ABI clients, concrete generic calls and three native resources constructed/released per evaluation", len(lazyOwnerInputs()))
}
