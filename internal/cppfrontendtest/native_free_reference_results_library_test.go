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

func TestCPPFrontendNativeFreeReferenceResultLibrary(t *testing.T) {
	source := `import cpp {Create,Bump,StaticRead,StaticTake} from "references";export function Snapshot(n:uint64):uint64{let value=Create(n);const saved=Bump(value,uint64(7));assert(saved==StaticRead(value));const copied=StaticTake(value);assert(saved==copied);return copied;}export c function free_projected(n:uint64):uint64{return Snapshot(n);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeFreeReferenceCatalog(t), Library: "free_reference_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "free_reference_api")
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
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<free_reference_api::Snapshot(n)<<' '<<free_projected(n)<<'\n';}`
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": c, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-I" + nativeFreeReferenceDirectory}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, n+7, n+7)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-I"+nativeFreeReferenceDirectory)
}
