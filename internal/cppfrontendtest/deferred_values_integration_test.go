package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func deferredValuesModuleCPP(t *testing.T) []byte {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{
		"cleanup.kirsrc": `import cpp {Record} from "output";export function Cleanup(words:Array<string>):void{Record(len(words));for(const word of words){Record(len(word));for(let i=0;i<len(word);i+=1){Record(int64(word[i]));}}}`,
		"main.kirsrc":    `import {Cleanup as Done} from "./cleanup.kirsrc";function result():int64{let words:Array<string>=["a\0🐱","owned-012345678901234567890"];defer Done(words);words=arrayWrite(words,0,"changed").value;{defer Done(words);}return len(words);}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", CPPBindings: deferredCatalog(t)}, nil)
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
	header, err := os.ReadFile("testdata/deferred_trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "deferred_trace.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = deferredFullTraceCPP(cpp)
	return append(cpp, []byte(fmt.Sprintf("\nint main(){auto value=%s();std::cout<<value<<\"|\\n\";}\n", m.Entry))...)
}

func testDeferredValuesModules(t *testing.T) {
	var want strings.Builder
	original := []string{"a\x00🐱", "owned-012345678901234567890"}
	changed := append([]string(nil), original...)
	changed[0] = "changed"
	for _, words := range [][]string{changed, original} {
		fmt.Fprintf(&want, "%d;", len(words))
		for _, word := range words {
			deferredWriteValue(&want, collectionToken(word))
		}
	}
	want.WriteString("2|\n")
	checkMapNativeModes(t, deferredValuesModuleCPP(t), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func deferredValuesLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	data, err := generateCPPImport(t, deferredValuesEffectsSource+`export function Run(n:int64):int64{return DVEffects(n);}export c function runC(n:int64):int64{return DVEffects(n);}`, sourcecompiler.Options{Emit: "kir", Library: "deferred_values", CPPBindings: deferredCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "deferred_values")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testDeferredValuesLibrary(t *testing.T) {
	artifact, cabi := deferredValuesLibrary(t)
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "vector") || strings.Contains(string(header), "kir_defer_guard") {
			t.Fatal("private cleanup storage exposed in scalar public API")
		}
	}
	trace, err := os.ReadFile("testdata/deferred_trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include "deferred_trace.hpp"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n){deferred_fixture::hash=0;deferred_fixture::count=0;auto a=deferred_values::Run(n);std::cout<<a<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';deferred_fixture::hash=0;deferred_fixture::count=0;auto b=runC(n);std::cout<<b<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": cabi, "deferred_trace.hpp": trace, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-17, -1, 0, 1, 17} {
		fmt.Fprintln(&input, n)
		sequence := strings.TrimSuffix(handwrittenDeferredValuesEffects(n), "|\n")
		tokens := strings.Split(sequence, ";")
		var hash uint64
		for _, token := range tokens[:len(tokens)-1] {
			v, err := strconv.ParseUint(token, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			hash = hash*131 + v
		}
		for i := 0; i < 2; i++ {
			fmt.Fprintln(&want, n+1, hash, len(tokens)-1)
		}
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
