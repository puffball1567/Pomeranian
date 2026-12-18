package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendVerifiedImportModulesAndCLI(t *testing.T) {
	header := verifiedHeader(t)
	catalog := verifiedCatalog(t, header, "input")
	dir := writeSourceModules(t, map[string]string{
		"read.kirsrc": `// @koichiro
import cpp {Sum} from "output";export function Total(x:[4]int64):int64{return Sum(x);}`,
		"main.kirsrc": `import {Total} from "./read.kirsrc";function result():int64{return Total([1,2,3,4]);}`,
	})
	var output, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", catalog, "-koichiro", os.Getenv("KIR_KOICHIRO"), filepath.Join(dir, "main.kirsrc")}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	cpp := []byte(strings.ReplaceAll(output.String(), `#include "verified_borrow.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	// The CLI default emits a private parameterless result, not main.
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", CPPBindings: catalog, Koichiro: os.Getenv("KIR_KOICHIRO")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var m kir.Module
	if err = json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "10\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	output.Reset()
	diagnostic.Reset()
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-cpp-bindings", catalog, "-koichiro", "", filepath.Join(dir, "main.kirsrc")}, nil, &output, &diagnostic); err == nil || output.Len() != 0 {
		t.Fatal("CLI emitted output without required verifier")
	}
}

func TestCPPFrontendVerifiedImportLibrary(t *testing.T) {
	header := verifiedHeader(t)
	catalog := verifiedCatalog(t, header, "input")
	m := verifiedSourceModule(t, verifiedImportSource+`export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`, sourcecompiler.Options{CPPBindings: catalog, Library: "sample"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	implementation := strings.ReplaceAll(string(artifact.Source), `#include "verified_borrow.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n"))
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<sample::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": []byte("// @koichiro\n" + implementation), "library.hpp": artifact.Header, "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-9223372036854775808, -999, -1, 0, 1, 999, 9223372036854775807} {
		fmt.Fprintln(&input, n)
		v := handwrittenVerifiedImport(n)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
