package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendSavedRestMethods(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputs := t.Run("Inputs", testSavedRestMethodInputs)
	values := t.Run("Values", testSavedRestMethodValues)
	effects := t.Run("Effects", testSavedRestMethodEffects)
	if !inputs || !values || !effects {
		return
	}
	if !t.Run("Library", testSavedRestMethodLibrary) {
		return
	}
	t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/saved-rest-methods.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	t.Run("RelatedInputs", func(t *testing.T) {
		t.Run("Rest", testRestMethodInputs)
		t.Run("Modules", testModuleExtensionInputs)
		t.Run("Optional", testOptionalSourceInputs)
	})
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := savedRestMethodCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d saved rest-method graphs", len(inputs))
	})
}

func testSavedRestMethodValues(t *testing.T) {
	checkSavedRestValueMatrix(t, savedRestMethodFiles(), 38, savedRestMethodObserved)
}

func checkSavedRestValueMatrix(t *testing.T, files map[string]string, observations int, oracle func(collectionValue, collectionValue, uint64) []collectionValue) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable saved rest method transport", err)
	}
	for _, marker := range []string{"member-call", "argument-spread", "checked-value", "bound-capture", "method_lookup", "local-function-ref"} {
		if bytes.Contains(data, []byte(marker)) {
			t.Fatal("private staging escaped", marker)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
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
			values := oracle(f.values(row[0])[0], f.values(row[1])[0], row[0])
			if len(values) != observations {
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
	t.Logf("%d pairs × twelve families × %d complete observations match handwritten Go", len(rows), observations)
}
