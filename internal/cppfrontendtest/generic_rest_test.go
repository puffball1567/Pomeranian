package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericRest(t *testing.T) {
	if !t.Run("Transport", testGenericRestTransport) || !t.Run("Rejections", testGenericRestRejections) {
		return
	}
	ok := t.Run("Matrix", testGenericRestMatrix)
	ok = t.Run("Effects", testGenericRestEffects) && ok
	ok = t.Run("Modules", testGenericRestModules) && ok
	ok = t.Run("Library", testGenericRestLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testGenericRestCompilerMemory)
	}
}

func testGenericRestTransport(t *testing.T) {
	for _, source := range []string{genericRestSource(), genericRestEffectsSource} {
		m := floatingClassificationModule(t, source)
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
			t.Fatal("unstable generic rest transport", err)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{"rest-array", "checked-value", "argument-spread", "array-spread"} {
			if bytes.Contains(data, []byte(marker)) {
				t.Fatal("private rest marker escaped into KIR", marker)
			}
		}
	}
	for i, c := range genericRestCompilerCases() {
		out, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid rejection scaffold", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid raw serialization scaffold", i, err, diag)
		}
	}
	data, diag, err := invokeLibrary(t, buildFrontend(t), genericRestLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "rest_api"); err != nil {
		t.Fatal(err)
	}
	t.Log("12 scalar/string families, generic forwarding/recursion and concrete aggregate instantiations round-trip ordinary KIR")
}

func testGenericRestMatrix(t *testing.T) {
	m := floatingClassificationModule(t, genericRestSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, fixture := range collectionFixtures() {
		f := functions["Rest"+fixture.name]
		fmt.Fprintf(&harness, "{const auto v=%s(seed,n);", f.Symbol)
		for _, field := range []string{"input", "inferred", "explicit", "fixed", "forwarded", "recursive", "changed", "empty", "contextEmpty", "multiple", "count"} {
			index, _, ok := kir.RecordFieldInfo(f.Result, field)
			if !ok {
				t.Fatal(field)
			}
			writer := "WriteValues"
			if field == "count" {
				writer = "WriteValue"
			}
			fmt.Fprintf(&harness, "%s(v.F%d);", writer, index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			genericRestExpected(f, row.seed, row.n, &want)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 element families: ten complete arrays and a comparable count, handwritten Go variadic reference")
}

func testGenericRestEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, genericRestEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s()<<'\\n';}\n", symbols["Order"], symbols["FixedOrder"], symbols["Narrow"], symbols["Shapes"], symbols["Literal"])
	var trace uint64
	mark := func(n int64) int64 { trace = trace*10 + uint64(n); return n }
	values := []int64{mark(1), mark(2), mark(3), mark(4), mark(5)}
	mark(6)
	values = append(values, mark(7))
	order := trace*1000 + uint64(handwrittenRestWeighted(0, values...))
	shapes := 2*100 + 10 + 2 + len("different") + len("a\x00🐱") + len("second")
	want := fmt.Sprintf("%d %d %d %d %d\n", order, order, 255+255+1, shapes, 3+2+2+2)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
