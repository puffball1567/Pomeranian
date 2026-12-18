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

func TestCPPFrontendGenericOptionalCalls(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	if !t.Run("Inputs", testGenericOptionalInputs) {
		return
	}
	if !t.Run("Values", testGenericOptionalValues) {
		return
	}
	if !t.Run("Effects", testGenericOptionalEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := genericOptionalCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d generic and existing optional compiler inputs", len(cases))
	})
}

func testGenericOptionalValues(t *testing.T) {
	m := standardTextModule(t, genericOptionalFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable generic optional transport", err)
	}
	for _, marker := range []string{"bound-capture", "local-function-ref", "checked-value", "class-static-reference"} {
		if bytes.Contains(data, []byte(marker)) {
			t.Fatal("private optional-call staging escaped", marker)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var harness, input, want strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		found := false
		for _, function := range m.Functions {
			if function.Name == "Run"+f.name {
				fmt.Fprintf(&harness, "%s(x,y);", function.Symbol)
				found = true
			}
		}
		if !found {
			t.Fatal("missing run function", f.name)
		}
	}
	harness.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			values := genericOptionalObserved(f.values(row[0])[0], f.values(row[1])[0])
			if len(values) != 42 {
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
	t.Logf("%d pairs × twelve families × 42 complete values match handwritten Go across inferred/explicit generic optional calls, type defaults, saved aliases, nested captures and module re-exports", len(rows))
}
