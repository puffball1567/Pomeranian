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

func TestCPPFrontendSourceErrorsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"errors.kirsrc": `export function error(n:int64):void{throw n;}`,
		"main.kirsrc":   `import {error} from "./errors.kirsrc";function result():int64{try{error(9);return 0;}catch(error:int64){const saved=error;const read=():int64=>saved+1;return read();}}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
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
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "10\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendSourceErrorsLibrary(t *testing.T) {
	data, err := generateCPPImport(t, sourceErrorsSource+`export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`, sourcecompiler.Options{Emit: "kir", Library: "sample"})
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
	header, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_source_error") || !strings.Contains(string(artifact.Header), "noexcept") {
		t.Fatal("source error escaped public API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<sample::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, contents := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), contents, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range []int64{-999, -5, -1, 0, 1, 5, 999} {
		fmt.Fprintln(&input, seed)
		v := handwrittenSourceErrors(seed)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func TestCPPFrontendSourceErrorsNativeCleanup(t *testing.T) {
	source := `import cpp {Create,Read} from "counter";
function Raise(n:int64):void{const a=Create(n);const b=Create(n+1);if(n<0){throw Read(a);}Read(b);}
function Evaluate(n:int64):int64{const outer=Create(n+3);try{const local=Create(n+2);Raise(n);return Read(local)+Read(outer);}catch(e){const held=Create(e+5);return Read(held)+Read(outer);}}
function result():int64{return Evaluate(1);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeCounterCatalog(t)})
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
	var evaluate string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	cpp = append(cpp, []byte(fmt.Sprintf(`
#include <iostream>
int main(){for(std::int64_t n=-64;n<64;++n){auto before=native_fixture::created;auto prior=native_fixture::released;auto v=%s(n);std::cout<<v<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-prior<<'\n';}}
`, evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	var want strings.Builder
	for n := int64(-64); n < 64; n++ {
		if n < 0 {
			fmt.Fprintf(&want, "%d 0 5 5\n", n*2+8)
		} else {
			fmt.Fprintf(&want, "%d 0 4 4\n", n*2+5)
		}
	}
	checkMapNativeModes(t, cpp, "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
