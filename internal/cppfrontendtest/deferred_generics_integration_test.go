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

func deferredGenericModuleCPP(t *testing.T) []byte {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{
		"cleanup.kirsrc": `import cpp {Record} from "output";` + deferredGenericHelpers + `export function Flush(words:Array<string>):void{defer DGCheck("head","head",...words);defer DGSize(words);defer DGOnly<string>();}`,
		"main.kirsrc":    `import {Flush as Done} from "./cleanup.kirsrc";function result():int64{let words:Array<string>=["head","owned-012345678901234567890"];defer Done(words);words=arrayWrite(words,0,"changed").value;return len(words);}`,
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
	return append(deferredFullTraceCPP(cpp), []byte(fmt.Sprintf("\nint main(){auto value=%s();std::cout<<value<<\"|\\n\";}\n", m.Entry))...)
}

func testDeferredGenericModules(t *testing.T) {
	var want strings.Builder
	words := []string{"head", "owned-012345678901234567890"}
	func() {
		defer func() {
			fmt.Fprintf(&want, "12;1;%d;", len(words))
			for _, s := range words {
				if s == "head" {
					fmt.Fprint(&want, "1;")
				} else {
					fmt.Fprint(&want, "0;")
				}
			}
		}()
		defer func() { fmt.Fprintf(&want, "11;%d;", len(words)) }()
		defer func() { fmt.Fprint(&want, "10;0;") }()
	}()
	want.WriteString("2|\n")
	checkMapNativeModes(t, deferredGenericModuleCPP(t), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func deferredGenericLibrary(t *testing.T) (kir.LibraryArtifact, []byte) {
	t.Helper()
	data, err := generateCPPImport(t, deferredGenericEffectsSource+`export function Run(n:int64):int64{return DGEffects(n);}export c function runC(n:int64):int64{return DGEffects(n);}`, sourcecompiler.Options{Emit: "kir", Library: "deferred_generics", CPPBindings: deferredCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "deferred_generics")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	return artifact, cabi
}

func testDeferredGenericLibrary(t *testing.T) {
	artifact, cabi := deferredGenericLibrary(t)
	for _, header := range [][]byte{artifact.Header, cabi} {
		if strings.Contains(string(header), "template") || strings.Contains(string(header), "kir_defer_guard") {
			t.Fatal("private generic cleanup leaked into public scalar API")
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
int main(){std::int64_t n;while(std::cin>>n){deferred_fixture::hash=0;deferred_fixture::count=0;auto a=deferred_generics::Run(n);std::cout<<a<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';deferred_fixture::hash=0;deferred_fixture::count=0;auto b=runC(n);std::cout<<b<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';}}`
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
		tokens := strings.Split(strings.TrimSuffix(handwrittenDeferredGenericEffects(n), "|\n"), ";")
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
