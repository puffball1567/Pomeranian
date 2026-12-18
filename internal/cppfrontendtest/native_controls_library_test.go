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

func testNativeControlLibrary(t *testing.T) {
	catalog := nativeControlCatalog(t)
	files := nativeControlFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateNativeControl", "export function EvaluateNativeControl", 1)
	files["library.kirsrc"] = `import cpp {Create,Read} from "counter";import {EvaluateNativeControl} from "./main.kirsrc";export function Run(seed:int64):string{return EvaluateNativeControl(seed);}export c function observed(seed:int64):int64{let c=Create(seed%1000);for(let i=0;i<3;i++){const old=c;c=Create(Read(old)+1);}return Read(c);}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "native_controls", CPPBindings: catalog})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "native_controls")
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
int main(){std::int64_t seed;while(std::cin>>seed){const auto before=native_fixture::created,freed=native_fixture::released;Text(native_controls::Run(seed));std::cout<<' '<<observed(seed)<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-freed<<'\n';}}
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
		value, created := handwrittenNativeControl(seed)
		fmt.Fprintln(&want, collectionToken(value).token, seed%1000+3, 0, created+4, created+4)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-Itestdata")
	for _, api := range []string{`export function expose(c:Counter):int64{return Read(c);}`, `export function expose():Counter{return Create(1);}`, `export c function expose(c:Counter):int64{return Read(c);}`} {
		out, err := generateCPPImport(t, nativeControlPreludeSource+api, sourcecompiler.Options{Emit: "cpp", Library: "native_bad", CPPBindings: catalog})
		if err == nil || len(out) != 0 {
			t.Fatal("native public owner boundary opened")
		}
	}
	t.Logf("%d inputs: separate C++/C ABI clients, exact construction/destruction balance and zero live resources", len(lazyOwnerInputs()))
}
