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

func TestCPPFrontendNativeSnapshotArgumentsLibrary(t *testing.T) {
	source := `import cpp {CreateMove,ArrayU64Move,ArrayU64Const} from "snapshots";export function RoundTrip(input:[3]uint64):[3]uint64{let value=CreateMove(input);const first=ArrayU64Move(value,input);const second=ArrayU64Const(value,input);assert(first==input);assert(second==input);return input;}export c function marker(n:uint64):uint64{const result=RoundTrip([n,n+1,n+2]);return result[0]+7;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: nativeSnapshotArgumentCatalog(t), Library: "native_snapshot_api"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "native_snapshot_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{a.Header, cabi} {
		if strings.Contains(string(h), "snapshot_arguments::Carrier") || strings.Contains(string(h), "kir_native_owner") {
			t.Fatal("private native storage escaped public header")
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=native_snapshot_api::RoundTrip({x,y,x+y});for(auto n:r)std::cout<<n<<' ';std::cout<<marker(x)<<'\n';}}`
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(a.Source), "library.hpp": a.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-I" + nativeSnapshotArgumentDirectory}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	var input, want strings.Builder
	for _, p := range snapshotArgumentInputs() {
		x, y := p[0], p[1]
		fmt.Fprintln(&input, x, y)
		fmt.Fprintln(&want, x, y, x+y, x+7)
	}
	checkNativeLibraryClient(t, d, input.String(), want.String(), "-I"+nativeSnapshotArgumentDirectory)
}
