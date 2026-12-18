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

func TestCPPFrontendOptionalKnownCalls(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	if !t.Run("Inputs", testOptionalKnownInputs) {
		return
	}
	if !t.Run("Values", testOptionalKnownValues) {
		return
	}
	if !t.Run("Effects", testOptionalKnownEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := optionalKnownCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d accepted/rejected optional known-call compiler inputs", len(cases))
	})
}

func testOptionalKnownValues(t *testing.T) {
	data, err := generateCPPImport(t, optionalKnownSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable optional-call transport", err)
	}
	for _, marker := range []string{"class-static-reference", "checked-value"} {
		if bytes.Contains(canonical, []byte(marker)) {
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
		for _, function := range m.Functions {
			if function.Name == "Run"+f.name {
				fmt.Fprintf(&harness, "%s(x,y);", function.Symbol)
			}
		}
	}
	harness.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			for _, value := range optionalKnownObserved(f.values(row[0])[0], f.values(row[1])[0]) {
				fmt.Fprint(&want, value.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	include, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+include)
	t.Logf("%d input pairs × twelve scalar/string families match all 21 observed values per family with handwritten Go", len(rows))
}
