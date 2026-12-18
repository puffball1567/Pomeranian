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

func testBoundedObservationLibrary(t *testing.T) {
	files := boundedObservationFiles()
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "function Evaluate", "export function Evaluate", 1)
	files["library.kirsrc"] = `import {Evaluate} from "./main.kirsrc";export function Run(seed:int64):[36]int64{return Evaluate(seed);}export c function observedValue(seed:int64):int64{const n=seed%1000;return boxHas(tryBox(n))?boxReadChecked(tryBox(n+42)).value:0;}`
	capacity := uint32(1)
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "bounded_observation", BoxSlots: &capacity})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "bounded_observation")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_bounded_box") {
		t.Fatal("private pool leaked into public header")
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:bounded_observation::Run(seed))std::cout<<v<<' ';std::cout<<observedValue(seed)<<'\n';}}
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
		values := handwrittenBoundedObservation(seed, capacity)
		for _, v := range values {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, seed%1000+42)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d inputs: complete public fixed result arrays and scalar C ABI values with private one-slot observation", len(rows))
}
