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

func TestCPPFrontendVerifiedImportScalarArgumentsModulesAndCLI(t *testing.T) {
	catalog := verifiedScalarCatalog(t)
	dir := writeSourceModules(t, map[string]string{
		"weighted.kirsrc": `// @koichiro
import cpp {Weighted as Native} from "output";export function Total(x:[4]int64,scale:int64):int64{return Native(x,scale,false,17);}`,
		"main.kirsrc": `import {Total} from "./weighted.kirsrc";function result():int64{return Total([1,2,3,4],3);}`,
	})
	var output, diagnostic bytes.Buffer
	args := []string{"-frontend", buildFrontend(t), "-cpp-bindings", catalog, "-koichiro", os.Getenv("KIR_KOICHIRO"), "-executable", filepath.Join(dir, "main.kirsrc")}
	if err := sourcecli.Run("pomeranian", args, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	cpp := output.Bytes()
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "47\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendVerifiedImportScalarArgumentsLibrary(t *testing.T) {
	catalog := verifiedScalarCatalog(t)
	m := verifiedSourceModule(t, verifiedScalarImportSource+`export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`, sourcecompiler.Options{CPPBindings: catalog, Library: "mixed"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "mixed")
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
int main(){std::int64_t n;while(std::cin>>n)std::cout<<mixed::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-9223372036854775808, -999, -1, 0, 1, 999, 9223372036854775807} {
		fmt.Fprintln(&input, n)
		v := handwrittenVerifiedScalarImport(n)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
