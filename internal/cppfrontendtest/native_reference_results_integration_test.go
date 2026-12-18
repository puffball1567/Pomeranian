package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeReferenceResultCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-I", nativeReferenceDirectory, "-frontend", buildFrontend(t), "-cpp-bindings", nativeReferenceCatalog(t), "-executable", nativeReferenceDirectory + "/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind"}, "-I"+nativeReferenceDirectory)
}

func TestCPPFrontendNativeReferenceResultLibrary(t *testing.T) {
	source := `import cpp {Create,Add,Read,Finish} from "references";export function Snapshot(n:uint64):uint64{let value=Create(n);Add(value,uint64(7));const saved=Read(value);const copied=Finish(value);assert(saved==copied);return copied;}export c function projected(n:uint64):uint64{return Snapshot(n);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeReferenceCatalog(t), Library: "reference_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "reference_api")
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
int main(){std::uint64_t n;while(std::cin>>n)std::cout<<reference_api::Snapshot(n)<<' '<<projected(n)<<'\n';}`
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
