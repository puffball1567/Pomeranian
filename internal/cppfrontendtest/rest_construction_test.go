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

func TestCPPFrontendRestConstruction(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	if !t.Run("Inputs", testRestConstructionInputs) || !t.Run("Values", testRestConstructionValues) || !t.Run("Effects", testRestConstructionEffects) {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := restConstructionCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d rest construction/extension compiler inputs", len(cases))
	})
}

func testRestConstructionValues(t *testing.T) {
	data, err := generateCPPImport(t, restConstructionSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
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
		t.Fatal("unstable rest construction transport", err)
	}
	for _, marker := range []string{"class:", "member-call", "argument-spread", "checked-value", "local-function-ref", "bound-capture"} {
		if bytes.Contains(canonical, []byte(marker)) {
			t.Fatal("private rest construction staging escaped", marker)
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
			values := restConstructionObserved(f.values(row[0])[0], f.values(row[1])[0])
			if len(values) != 33 {
				t.Fatal("unexpected observation count", len(values))
			}
			for _, v := range values {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		x, y := row[0], row[1]
		for _, n := range []uint64{x + 102, y + 2, x, x + 102} {
			fmt.Fprint(&want, n, " ")
		}
		want.WriteByte('\n')
	}
	include, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+include)
	t.Logf("%d pairs × twelve families × 33 complete observations plus four extension-overload results match handwritten Go", len(rows))
}
