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

func TestCPPFrontendNativeValueArrayLibrary(t *testing.T) {
	source := `import cpp {FromArray,ReadU64,Replace,FreeTake} from "arrays";export function Snapshot(n:uint64):uint64{let value=FromArray([n,uint64(1),uint64(2)]);const saved=ReadU64(value);Replace(value,[uint64(0),uint64(0),uint64(0)]);const changed=FreeTake(value);assert(changed[0]==uint64(0));return saved[0]+saved[1]+saved[2];}export c function array_projected(n:uint64):uint64{return Snapshot(n);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeValueArrayCatalog(t), Library: "native_array_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "native_array_api")
	if err != nil {
		t.Fatal(err)
	}
	c, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<native_array_api::Snapshot(n)<<' '<<array_projected(n)<<'\n';}`
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": c, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-I" + nativeValueArrayDirectory}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, n+3, n+3)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-I"+nativeValueArrayDirectory)
}
