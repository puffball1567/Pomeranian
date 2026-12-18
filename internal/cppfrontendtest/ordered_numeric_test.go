package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOrderedNumeric(t *testing.T) {
	if !t.Run("Transport", testOrderedNumericTransport) {
		return
	}
	if t.Run("Matrix", testOrderedNumericMatrix) {
		t.Run("CompilerMemory", testOrderedNumericMemory)
	}
}

func testOrderedNumericTransport(t *testing.T) {
	m := standardTextModule(t, orderedNumericFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-ordered:")) {
		t.Fatal("unstable or private ordered transport", err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	for i, c := range orderedNumericCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid ordered input rejected", i, err, diag)
		}
	}
}

func testOrderedNumericMatrix(t *testing.T) {
	m := standardTextModule(t, orderedNumericFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t a,b,c;while(std::cin>>a>>b>>c){")
	for _, f := range orderedNumericFamilies() {
		fn := functions["Run"+f.name]
		value, _, _ := kir.RecordFieldInfo(fn.Result, "values")
		flags, _, _ := kir.RecordFieldInfo(fn.Result, "flags")
		fmt.Fprintf(&h, "{const auto v=%s(a,b,c);WriteValues(v.F%d);for(const auto flag:v.F%d)std::cout<<flag<<' ';}", fn.Symbol, value, flags)
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	for _, row := range orderedNumericInputs() {
		fmt.Fprintln(&input, row[0], row[1], row[2])
		writeOrderedNumericExpected(&want, row)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d triples × eleven types × seven complete values and eight comparison flags match handwritten Go; NaN payloads, signed zero, reversed bounds, strings, defaults, callbacks, rest loops and import forwarding", len(orderedNumericInputs()))
}
