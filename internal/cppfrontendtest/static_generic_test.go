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

func TestCPPFrontendStaticGenericMethods(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	if !t.Run("Inputs", testStaticGenericInputs) || !t.Run("Values", testStaticGenericValues) || !t.Run("Effects", testStaticGenericEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := staticGenericCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d static-generic and related compiler inputs", len(cases))
	})
}

func testStaticGenericValues(t *testing.T) {
	data, err := generateCPPImport(t, staticGenericSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable generic static method transport", err)
	}
	for _, marker := range []string{"class:", "class-static-reference", "local-function-ref", "bound-capture", "checked-value"} {
		if bytes.Contains(canonical, []byte(marker)) {
			t.Fatal("private static method staging escaped", marker)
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
			values := staticGenericObserved(f.values(row[0])[0], f.values(row[1])[0])
			if len(values) != 29 {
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
	t.Logf("%d pairs × twelve families × 29 complete observations match handwritten Go for generic static methods, class aliases, selected references, optional/default calls and independent arrays", len(rows))
}
