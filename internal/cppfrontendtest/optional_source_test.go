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

func TestCPPFrontendOptionalSourceCalls(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputs := t.Run("Inputs", testOptionalSourceInputs)
	values := t.Run("Values", testOptionalSourceValues)
	effects := t.Run("Effects", testOptionalSourceEffects)
	if !inputs || !values || !effects {
		return
	}
	if !t.Run("KnownRegression", testOptionalKnownValues) || !t.Run("KnownEffects", testOptionalKnownEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := optionalSourceCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d optional-source and related compiler inputs", len(cases))
	})
}

func testOptionalSourceValues(t *testing.T) {
	data, err := generateCPPImport(t, optionalSourceSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable optional source transport", err)
	}
	for _, marker := range []string{"member-call", "argument-spread", "checked-value", "class-static-reference", "local-function-ref", "bound-capture"} {
		if bytes.Contains(canonical, []byte(marker)) {
			t.Fatal("private optional source staging escaped", marker)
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
	fmt.Fprintf(&harness, "%s(x,y);std::cout<<'\\n';}}", symbols["Extra"])
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			values := optionalSourceObserved(f.values(row[0])[0], f.values(row[1])[0], row[0])
			if len(values) != 40 {
				t.Fatal("unexpected observation count", len(values))
			}
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		for _, v := range []uint64{row[0] + 102, row[0] + 2, row[0], 102, 2, 0} {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	include, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+include)
	t.Logf("%d pairs × twelve families × 40 complete observations plus six method-overload results match handwritten Go", len(rows))
}
