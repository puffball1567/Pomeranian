package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDeferredValues(t *testing.T) {
	if !t.Run("Transport", testDeferredValuesTransport) || !t.Run("Rejections", testDeferredValuesRejections) {
		return
	}
	ok := t.Run("Matrix", testDeferredValuesMatrix)
	ok = t.Run("Effects", testDeferredValuesEffects) && ok
	ok = t.Run("Modules", testDeferredValuesModules) && ok
	ok = t.Run("Library", testDeferredValuesLibrary) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) {
			cases := deferredValuesCompilerCases()
			checkFrontendCompilerMemoryCases(t, cases)
			t.Logf("%d accepted/rejected raw compiler inputs", len(cases))
		})
	}
}

func testDeferredValuesTransport(t *testing.T) {
	for _, source := range []string{deferredValuesSource(), deferredValuesEffectsSource} {
		m, _ := deferredNative(t, source)
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := kir.Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable deferred-value transport", err)
		}
	}
	deferredValuesModuleCPP(t)
	deferredValuesLibrary(t)
	for i, c := range deferredValuesCompilerCases() {
		out, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid rejection scaffold", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid valid scaffold", i, err, diag)
		}
	}
}

func testDeferredValuesMatrix(t *testing.T) {
	m, cpp := deferredNative(t, deferredValuesSource())
	// Record emits the entire scalar/byte sequence, not just a digest. Its ABI
	// remains scalar-only; source cleanup traverses all retained aggregates.
	cpp = []byte(strings.Replace(string(cpp), "#include <cstdint>", "#include <cstdint>\n#include <iostream>", 1))
	cpp = []byte(strings.Replace(string(cpp), "++count;", "++count; std::cout << static_cast<std::uint64_t>(value) << ';';", 1))
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	harness.WriteString("\nint main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{auto value=%s(seed,n);std::cout<<value<<'|';}", symbols["DVRun"+f.name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			deferredValuesExpected(&want, f, row.seed, row.n)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families; complete retained scalar/fixed-array/record/dynamic-array contents match handwritten Go, including float bits, NUL/UTF-8/long strings and mutation after registration")
}
