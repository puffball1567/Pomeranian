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

func TestCPPFrontendNativeRvalueResultLibrary(t *testing.T) {
	source := `import cpp {Create,BumpR,PeekR,TakeU64} from "references";export function Snapshot(n:uint64):uint64{let value=Create(n);const saved=BumpR(value);assert(saved==PeekR(value));const copied=TakeU64(value);assert(saved==copied);return copied;}export c function rvalue_projected(n:uint64):uint64{return Snapshot(n);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeRvalueCatalog(t), Library: "rvalue_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "rvalue_api")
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
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<rvalue_api::Snapshot(n)<<' '<<rvalue_projected(n)<<'\n';}`
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": c, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-I" + nativeReferenceDirectory}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, n+7, n+7)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-I"+nativeReferenceDirectory)
}
