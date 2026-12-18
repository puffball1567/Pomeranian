package cppfrontendtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTupleConstants(t *testing.T) {
	m := standardTextModule(t, tupleConstantsFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"tuple-length", "tuple-to-array", "tuple-concat", "tuple-slice", "tuple-reversed", "tuple-with"} {
		if bytes.Contains(compact.Bytes(), []byte(`"op":"`+op+`"`)) {
			t.Fatal("module tuple operation escaped constant evaluation", op)
		}
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("constant tuple transport changed", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, fn := range m.Functions {
		functions[fn.Name] = fn
	}
	var h, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nint main(){")
	for _, f := range tupleConstantFamilies() {
		for i, row := range tupleConstantSeeds() {
			name := fmt.Sprintf("Run%s%d", f.name, i)
			fmt.Fprintf(&h, "WriteValues(%s());", functions[name].Symbol)
			a, b := f.values(row[0])[0], f.values(row[1])[0]
			values := append([]collectionValue(nil), tupleTransformsOracle(a, b)[:8]...)
			values = append(values, a, b, b, a)
			fmt.Fprint(&want, "12 ")
			for _, value := range values {
				fmt.Fprint(&want, value.token, " ")
			}
		}
	}
	h.WriteString("std::cout<<'\\n';}")
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d compile-time seed pairs × %d integer/boolean/string families, twelve values per result", len(tupleConstantSeeds()), len(tupleConstantFamilies()))
}
func TestCPPFrontendTupleConstantBounds(t *testing.T) {
	checkScalarLoopDifferential(t, tupleConstantBounds, func(n int64) int64 { return n + 2 })
	var symbol string
	m := standardTextModule(t, map[string]string{"main.kirsrc": tupleConstantBounds}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluation function")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(std::int64_t n=-100;n<=100;++n)std::cout<<%s(n)<<'\\n';}", symbol))...)
	var want strings.Builder
	for n := int64(-100); n <= 100; n++ {
		fmt.Fprintln(&want, n+2)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", want.String(), []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendTupleConstantsFreestanding(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": tupleConstantBounds}, "main.kirsrc", sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 3})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" || m.Memory != "" {
		t.Fatal("invalid folded tuple core")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 2 })
}
