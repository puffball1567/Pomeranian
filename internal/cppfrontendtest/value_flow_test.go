package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendAutomaticValueFlow(t *testing.T) {
	m := standardTextModule(t, valueFlowFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: deferredCatalog(t)})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-comparable:")) {
		t.Fatal("automatic value-flow transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/deferred_trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "deferred_trace.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	if !t.Run("Rejections", testAutomaticValueFlowRejections) {
		return
	}
	ok := t.Run("Values", func(t *testing.T) { testAutomaticValueFlowValues(t, m, cpp) })
	ok = t.Run("Effects", testAutomaticValueFlowEffects) && ok
	ok = t.Run("Complex", testAutomaticValueFlowComplex) && ok
	if !ok {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := automaticValueFlowCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d accepted/rejected raw compiler inputs", len(cases))
	})
}

func testAutomaticValueFlowValues(t *testing.T, m kir.Module, cpp []byte) {
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString("\nint main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&h, "{const auto value=%s(x,y,flag!=0);std::cout<<value<<\"|\";}", symbols["Run"+f.name])
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(valueFlowExpected(f, row[0], row[1], flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(deferredFullTraceCPP(cpp), []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve value families: complete deferred Map/array/record payloads and nullable callable targets match handwritten Go; generic copy proofs, conditional Maps, independent changes, lexical snapshots and module re-exports preserve floating bits and string bytes", len(rows))
}
