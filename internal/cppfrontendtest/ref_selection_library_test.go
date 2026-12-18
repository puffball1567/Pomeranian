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

func testRefSelectionLibrary(t *testing.T) {
	files := refSelectionFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function EvaluateSelect", "export function EvaluateSelect", 1)
	files["library.kirsrc"] = `import {EvaluateSelect} from "./main.kirsrc";import {Fresh} from "./resources.kirsrc";import {ReadView} from "./views.kirsrc";export function Run(seed:int64):string{return EvaluateSelect(seed);}export c function observed(seed:int64):int64{const r=Fresh(seed%1000);const s=Fresh(seed%1000+10);const view=seed%2==0?boxRef(r.owner):boxRef(s.owner);return ReadView(view);}`
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "reference_selection"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "reference_selection")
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
int main(){std::int64_t seed;while(std::cin>>seed){Text(reference_selection::Run(seed));std::cout<<' '<<observed(seed)<<'\n';}}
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
		fmt.Fprintln(&want, collectionToken(handwrittenRefSelection(seed)).token, selectedRefScalar(seed))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs: separate C++ string/scalar C ABI clients with private conditional references", len(rows))
}

func selectedRefScalar(seed int64) int64 {
	if seed%2 == 0 {
		return seed % 1000
	}
	return seed%1000 + 10
}
