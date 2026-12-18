package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendGenericExtensionMethods(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputsOK := t.Run("Inputs", testGenericExtensionInputs)
	valuesOK := t.Run("Values", testGenericExtensionValues)
	effectsOK := t.Run("Effects", testGenericExtensionEffects)
	if !inputsOK || !valuesOK || !effectsOK {
		return
	}
	if !t.Run("InstanceRegression", testInstanceGenericValues) || !t.Run("InstanceEffects", testInstanceGenericEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := genericExtensionCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d generic-extension and related compiler inputs", len(cases))
	})
}

func testGenericExtensionValues(t *testing.T) {
	data, err := generateCPPImport(t, genericExtensionSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	canonical, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(canonical)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(canonical, again) {
		t.Fatal("unstable generic extension transport", err)
	}
	for _, marker := range []string{"member-call", "argument-spread", "checked-value", "local-function-ref", "bound-capture"} {
		if bytes.Contains(canonical, []byte(marker)) {
			t.Fatal("private generic extension staging escaped", marker)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, fn := range m.Functions {
		symbols[fn.Name] = fn.Symbol
	}
	var harness, input, want strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		if symbols["Run"+f.name] == "" {
			t.Fatal("missing run function", f.name)
		}
		fmt.Fprintf(&harness, "%s(x,y);", symbols["Run"+f.name])
	}
	harness.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			values := genericExtensionObserved(f.values(row[0])[0], f.values(row[1])[0])
			if len(values) != 35 {
				t.Fatal("unexpected observation count", len(values))
			}
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	include, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+include)
	t.Logf("%d pairs × twelve families × 35 complete observations match handwritten Go for generic receiver inference, defaults, rest, saved snapshots and aliases", len(rows))
}
