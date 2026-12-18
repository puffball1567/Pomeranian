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

func TestCPPFrontendCapturedOptionalDefaults(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	if !t.Run("Inputs", testCapturedOptionalInputs) {
		return
	}
	if !t.Run("Values", testCapturedOptionalValues) {
		return
	}
	if !t.Run("Effects", testCapturedOptionalEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := capturedOptionalCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d captured/immediate/bound optional compiler inputs", len(cases))
	})
}

func testCapturedOptionalValues(t *testing.T) {
	data, err := generateCPPImport(t, capturedOptionalSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable captured optional transport", err)
	}
	for _, marker := range []string{"bound-capture", "local-function-ref", "checked-value", "class:"} {
		if bytes.Contains(canonical, []byte(marker)) {
			t.Fatal("private captured-call staging escaped", marker)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var harness, input, want strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, fixture := range collectionFixtures() {
		found := false
		for _, f := range m.Functions {
			if f.Name == "Run"+fixture.name {
				fmt.Fprintf(&harness, "%s(x,y);", f.Symbol)
				found = true
			}
		}
		if !found {
			t.Fatal("missing run function", fixture.name)
		}
	}
	harness.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			observed := capturedOptionalObserved(f.values(row[0])[0], f.values(row[1])[0])
			if len(observed) != 38 {
				t.Fatal("unexpected observation count", len(observed))
			}
			for _, value := range observed {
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
	t.Logf("%d pairs × twelve families × 38 values match handwritten Go for captured defaults, aliases, nested calls, immediate arrows and receiver/array/Map snapshots", len(rows))
}
