package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeObjectsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"counter.kirsrc": nativeCounterSource + `export function Run(seed:int64):int64{return Evaluate(seed);}`,
		"main.kirsrc":    `import {Run as Evaluate} from "./counter.kirsrc";function result():int64{return Evaluate(7);}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", CPPBindings: nativeCounterCatalog(t)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/native_counter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "native_counter.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", handwrittenNativeCounter(7)), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendNativeObjectsLibrary(t *testing.T) {
	source := nativeCounterSource + `export function Run(seed:int64):int64{return Evaluate(seed);}export c function runC(seed:int64):int64{return Evaluate(seed);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "sample", CPPBindings: nativeCounterCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "native_owner") || strings.Contains(string(artifact.Header), "native_counter") || strings.Contains(string(cabi), "native_owner") {
		t.Fatal("native owner leaked into public API")
	}
	header, err := os.ReadFile("testdata/native_counter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	client := `#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){std::cout<<sample::Run(seed)<<' '<<runC(seed)<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "native_counter.hpp": header, "client.cpp": []byte("// @koichiro\n" + client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range []int64{-999, -1, 0, 1, 7, 42, 999} {
		fmt.Fprintln(&input, seed)
		v := handwrittenNativeCounter(seed)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	for _, api := range []string{
		`export function expose(c:Counter):int64{return Read(c);}`,
		`export function expose():Counter{return Create(1);}`,
		`export c function expose(c:Counter):int64{return Read(c);}`,
	} {
		out, err := generateCPPImport(t, nativeCounterSource+api, sourcecompiler.Options{Emit: "cpp", Library: "sample", CPPBindings: nativeCounterCatalog(t)})
		if err == nil || len(out) != 0 {
			t.Fatalf("public native owner accepted: %s", api)
		}
	}
}
