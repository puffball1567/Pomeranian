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

func TestCPPFrontendNativeFreeOperatorLibrary(t *testing.T) {
	files := map[string]string{
		"worker.kirsrc": nativeFreeOperatorPrefix + `export function Merge(x:uint64,y:uint64):uint64{return Inspect(Add(Create(x),Create(y)));}`,
		"main.kirsrc":   `import {Merge as Worker} from "./worker.kirsrc";export function Run(x:uint64,y:uint64):uint64{return Worker(x,y);}export c function total(x:uint64,y:uint64):uint64{return Worker(x,y);}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{Library: "free_operator_api", CPPBindings: nativeFreeOperatorCatalog(t)})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "free_operator_api")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(h), "native_owner") || strings.Contains(string(h), "free_ops::Number") {
			t.Fatal("private native storage escaped public header")
		}
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include "number.hpp"
#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto created=free_ops::created,released=free_ops::released,moves=free_ops::moves;std::cout<<free_operator_api::Run(x,y)<<' '<<total(x,y)<<' '<<free_ops::live<<' '<<free_ops::created-created<<' '<<free_ops::released-released<<' '<<free_ops::moves-moves<<'\n';}}
`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": enumMapKeyChecked(artifact.Source), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": enumMapKeyChecked([]byte(client))} {
		if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir, "-I" + nativeFreeOperatorDirectory}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		fmt.Fprintln(&want, x+y, x+y, 0, 6, 6, 0)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-I"+nativeFreeOperatorDirectory)
	t.Logf("%d inputs / %d complete values: separate source module, C++ library object and public C++/C ABI calls, six balanced resources and no native moves", len(nestedStorageInputs()), len(nestedStorageInputs())*6)
}
