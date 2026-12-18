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

func testCollectionMethodLibrary(t *testing.T) {
	files := map[string]string{"main.kirsrc": `export function Run(v:int64):int64{const xs:Array<int64>=[v,1,2];return xs.map((n:int64):int64=>n+1).reduce((acc:int64,n:int64):int64=>acc+n,0);}export c function runC(v:int64):int64{const xs:[2]int64=[v,3];return xs.toReversed().reduceRight((acc:int64,n:int64):int64=>acc+n,0);}`}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "collection_methods"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "collection_methods")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<collection_methods::Run(n)<<' '<<runC(n)<<'\n';}`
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
