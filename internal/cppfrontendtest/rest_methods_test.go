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

func TestCPPFrontendRestMethods(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	if !t.Run("Inputs", testRestMethodInputs) || !t.Run("Values", testRestMethodValues) || !t.Run("Effects", testRestMethodEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := restMethodCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d rest-method and related compiler inputs", len(cases))
	})
}

func testRestMethodValues(t *testing.T) {
	data, err := generateCPPImport(t, restMethodsSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable rest-method transport", err)
	}
	for _, marker := range []string{"class:", "member-call", "argument-spread", "checked-value", "local-function-ref", "bound-capture"} {
		if bytes.Contains(canonical, []byte(marker)) {
			t.Fatal("private rest method staging escaped", marker)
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
			values := restMethodsObserved(f.values(row[0])[0], f.values(row[1])[0], row[0], row[1])
			if len(values) != 54 {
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
	t.Logf("%d pairs × twelve families × 54 complete observations match handwritten Go for static/instance rest methods, spread/default calls, exact overloads and independent arrays", len(rows))
}
