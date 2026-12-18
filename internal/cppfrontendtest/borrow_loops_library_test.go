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

func testBorrowLoopLibrary(t *testing.T) {
	files := borrowLoopFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateLoop", "export function EvaluateLoop", 1)
	files["library.kirsrc"] = `import {EvaluateLoop} from "./main.kirsrc";import {Fresh} from "./resources.kirsrc";export function Run(seed:int64):string{return EvaluateLoop(seed);}export c function observed(seed:int64):int64{const r=Fresh(seed%1000);let total=0;for(let i=0;i<3;i++){total+=boxRead(r.owner);}return total;}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "borrow_loops"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "borrow_loops")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_owned_scalar") || strings.Contains(string(artifact.Header), "kir_scalar_ref") {
		t.Fatal("private owner/reference exposed in public header")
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
int main(){std::int64_t seed;while(std::cin>>seed){Text(borrow_loops::Run(seed));std::cout<<' '<<observed(seed)<<'\n';}}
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
		fmt.Fprintln(&want, collectionToken(handwrittenBorrowLoop(seed)).token, 3*(seed%1000))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs: separate C++ string/scalar C ABI clients with private borrowed loops", len(rows))
}
