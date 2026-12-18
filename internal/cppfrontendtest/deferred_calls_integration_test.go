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

func TestCPPFrontendDeferredCallsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"cleanup.kirsrc": `import cpp {Record} from "output";export function Cleanup(n:int64):void{Record(n);}`,
		"main.kirsrc":    `import {Cleanup as Done} from "./cleanup.kirsrc";function result():int64{defer Done(11);{defer Done(22);}return 7;}`,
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
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){auto result=%s();std::cout<<result<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "7 2893 2\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendDeferredCallsScalarWidths(t *testing.T) {
	source := `import cpp {Record,Pair} from "output";
function Values(a:int8,b:uint64,flag:boolean):void{Record(int64(a));Record(int64(b));Pair(9,flag);}
function Evaluate(n:int64):int64{defer Values(int8(n),uint64(n),n<0);n=17;return n;}
function result():int64{return Evaluate(1);}`
	m, cpp := deferredNative(t, source)
	var target string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f.Symbol
		}
	}
	cpp = append(cpp, []byte(fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n){deferred_fixture::hash=0;deferred_fixture::count=0;auto result=%s(n);std::cout<<result<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';}}
`, target))...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	for _, n := range []int64{-9223372036854775808, -129, -128, -1, 0, 1, 127, 128, 9223372036854775807} {
		fmt.Fprintln(&input, n)
		h := uint64(int8(n))
		h = h*131 + uint64(n)
		h = h*131 + 9
		flag := uint64(900)
		if n < 0 {
			flag++
		}
		h = h*131 + flag
		fmt.Fprintln(&want, 17, h, 4)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendDeferredCallsLibrary(t *testing.T) {
	data, err := generateCPPImport(t, deferredCallsSource+`export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`, sourcecompiler.Options{Emit: "kir", Library: "sample", CPPBindings: deferredCatalog(t)})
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
	trace, err := os.ReadFile("testdata/deferred_trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	implementation := strings.ReplaceAll(string(artifact.Source), `#include "deferred_trace.hpp"`, strings.TrimPrefix(string(trace), "#pragma once\n"))
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include "deferred_trace.hpp"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n){deferred_fixture::hash=0;deferred_fixture::count=0;auto a=sample::Run(n);std::cout<<a<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';deferred_fixture::hash=0;deferred_fixture::count=0;auto b=runC(n);std::cout<<b<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": []byte("// @koichiro\n" + implementation), "library.hpp": artifact.Header, "cabi.h": header, "deferred_trace.hpp": trace, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, n := range []int64{-999, -5, -1, 0, 1, 5, 999} {
		fmt.Fprintln(&input, n)
		a, h, c := handwrittenDeferredCalls(n)
		fmt.Fprintln(&want, a, h, c)
		fmt.Fprintln(&want, a, h, c)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

// Constructed KIR retains contextual constants that source checking normally
// concretizes. This is backend evidence, not additional source reach credit.
func TestCPPFrontendDeferredCallsContextualConstants(t *testing.T) {
	call := kir.Expression{Op: "call", Target: "cleanup", Type: kir.TypeVoid, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeConstInt, Value: "7"}}}
	result := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	m := kir.Module{Version: kir.Version, Name: "contextual", Entry: "entry", Memory: kir.MemoryHosted, Functions: []kir.Function{
		{Name: "Cleanup", Symbol: "cleanup", Parameters: []kir.Value{{Name: "n", Type: kir.TypeI64}}, Result: kir.TypeVoid, ForeignCPP: &kir.ForeignCPP{Header: "deferred_trace.hpp", Symbol: "deferred_fixture::record", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Scalar trace fixture retains no pointers and cannot throw."}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: kir.TypeI64, Body: []kir.Statement{{Op: "defer", Value: &call}, {Op: "return", Value: &result}}},
	}}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/deferred_trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "deferred_trace.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){auto result=entry();std::cout<<result<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\\n';}\n")...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "1 7 1\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
