package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDeferredGenerics(t *testing.T) {
	if !t.Run("Transport", testDeferredGenericTransport) || !t.Run("Rejections", testDeferredGenericRejections) {
		return
	}
	ok := t.Run("Matrix", testDeferredGenericMatrix)
	ok = t.Run("Effects", testDeferredGenericEffects) && ok
	ok = t.Run("Modules", testDeferredGenericModules) && ok
	ok = t.Run("Library", testDeferredGenericLibrary) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) {
			cases := deferredGenericCompilerCases()
			checkFrontendCompilerMemoryCases(t, cases)
			t.Logf("%d raw compiler inputs", len(cases))
		})
	}
}

func testDeferredGenericTransport(t *testing.T) {
	for _, source := range []string{deferredGenericSource(), deferredGenericEffectsSource} {
		m, _ := deferredNative(t, source)
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("class:")) {
			t.Fatal("source class identity leaked into KIR generic type arguments")
		}
		decoded, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := kir.Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable deferred template transport", err)
		}
	}
	deferredGenericModuleCPP(t)
	deferredGenericLibrary(t)
	for i, c := range deferredGenericCompilerCases() {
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

func testDeferredGenericMatrix(t *testing.T) {
	m, cpp := deferredNative(t, deferredGenericSource())
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	harness.WriteString("\nint main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{auto value=%s(seed,n);std::cout<<value<<'|';}", symbols["DGRun"+f.name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			deferredGenericExpected(&want, f, row.seed, row.n)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(deferredFullTraceCPP(cpp), []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families: inferred/explicit generic deferred calls, default adapters, typed empty packs, spread snapshots, equality and NaN behavior match handwritten Go")
}
