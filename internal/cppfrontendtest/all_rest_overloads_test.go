package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendRestOverloads(t *testing.T) {
	if !t.Run("Transport", testRestOverloadTransport) {
		return
	}
	ok := t.Run("Matrix", testRestOverloadMatrix)
	ok = t.Run("Effects", testRestOverloadEffects) && ok
	ok = t.Run("Library", testRestOverloadLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testRestOverloadMemory)
	}
}

func testRestOverloadTransport(t *testing.T) {
	m := standardTextModule(t, restOverloadFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable rest overload transport", err)
	}
	for _, marker := range []string{"checked-value", "argument-spread", "array-spread", "rest-array"} {
		if bytes.Contains(data, []byte(marker)) {
			t.Fatal("private rest marker entered KIR", marker)
		}
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	restOverloadLibrary(t)
	restOverloadEffectsModule(t)
	testRestOverloadRejections(t)
}

func testRestOverloadMatrix(t *testing.T) {
	m := standardTextModule(t, restOverloadFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness, input, want strings.Builder
	harness.WriteString(writer)
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, f := range collectionFixtures() {
		fn := functions["Ref"+f.name]
		fmt.Fprintf(&harness, "{const auto value=%s(seed,n);", fn.Symbol)
		for _, field := range restOverloadFields {
			index, _, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal(field)
			}
			fmt.Fprintf(&harness, "WriteValues(value.F%d);", index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			all := f.values(row.seed)
			head, tail := all[0], all[4]
			xs := all[:row.n]
			spread := append([]collectionValue{head}, xs...)
			mixed := append([]collectionValue{head, tail}, xs...)
			mixed = append(mixed, head)
			reversed := append([]collectionValue{}, xs...)
			for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
				reversed[i], reversed[j] = reversed[j], reversed[i]
			}
			changed := append([]collectionValue{}, xs...)
			if len(changed) > 0 {
				changed[0] = tail
			}
			for _, items := range [][]collectionValue{{head}, {head, head, tail}, spread, mixed, xs, xs, reversed, xs, xs, changed} {
				writeCollection(&want, items)
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families × ten full arrays: head/rest overloads, rest-only typed spreads, fixed/rest ABI twins, contextual fixed references, empty/mixed packs and independent values match handwritten Go")
}
