package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericLayout(t *testing.T) {
	if !t.Run("Transport", testGenericLayoutTransport) {
		return
	}
	if t.Run("Matrix", testGenericLayoutMatrix) {
		t.Run("CompilerMemory", testGenericLayoutMemory)
	}
}

func testGenericLayoutTransport(t *testing.T) {
	m := standardTextModule(t, genericLayoutFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-number:")) {
		t.Fatal("unstable layout transport or private constraint tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	for i, c := range genericLayoutCompilerInputs() {
		out, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid layout rejected", i, err, diag)
		}
	}
}

func testGenericLayoutMatrix(t *testing.T) {
	m := standardTextModule(t, genericLayoutFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, want strings.Builder
	h.WriteString("\n#include <iostream>\nint main(){")
	oracle := genericLayoutReference()
	write := func(symbol, args string, values []int64) {
		fmt.Fprintf(&h, "for(auto v:%s(%s))std::cout<<v<<' ';std::cout<<'\\n';", symbol, args)
		for _, v := range values {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	for i, a := range numericConstraintFamilies() {
		for j, b := range numericConstraintFamilies() {
			write(functions["Run"+a.name+"_"+b.name].Symbol, "{},{}", oracle[i][j])
		}
		write(functions["Specific"+a.name].Symbol, "{}", oracle[i][i])
	}
	write(functions["Defaults"].Symbol, "", []int64{8, 8, 4})
	h.WriteString("}")
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("100 ordered numeric-type pairs and ten narrower-constraint forwarding cases × twenty independent layout observations, plus three default/callback results, match handwritten Go; empty-object positivity is a separate C++ contract")
}
