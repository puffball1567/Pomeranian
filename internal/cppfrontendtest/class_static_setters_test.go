package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func classStaticSetterModule(t *testing.T, source string, native bool) kir.Module {
	t.Helper()
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}
	if native {
		options.CPPBindings = nativeEnumCatalog(t)
	}
	raw, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(round)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("static setter canonical transport", err)
	}
	for _, marker := range []string{"class-static-write", "class-static-reference", "checked-value", "class:"} {
		if bytes.Contains(encoded, []byte(marker)) {
			t.Fatal("source-only marker escaped", marker)
		}
	}
	return m
}

func checkClassStaticSetterMatrix(t *testing.T, m kir.Module, oracle func(uint64, uint64) []uint64, native bool) {
	t.Helper()
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluator")
	}
	driver := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){for(auto v:%s(x,y))std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		for _, v := range oracle(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	var flags []string
	if native {
		flags = []string{"-Itestdata"}
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, flags...)
	t.Logf("%d pairs / %d full values match handwritten Go per completed native mode", len(nestedStorageInputs()), len(nestedStorageInputs())*len(oracle(0, 0)))
}

func TestCPPFrontendClassStaticSetters(t *testing.T) {
	m := classStaticSetterModule(t, classStaticSetterSource, true)
	var borrowed, consumed bool
	for _, f := range m.Functions {
		if strings.Contains(f.Name, "$class_set_static_Access$resource") {
			borrowed = len(f.Parameters) == 1 && f.Parameters[0].Ownership == kir.OwnershipBorrowMut
		}
		if strings.Contains(f.Name, "$class_set_static_Access$take") {
			consumed = len(f.Parameters) == 1 && f.Parameters[0].Ownership == kir.OwnershipConsume
		}
	}
	if !borrowed || !consumed {
		t.Fatal("static setter argument modes", borrowed, consumed)
	}
	checkClassStaticSetterMatrix(t, m, func(x, y uint64) []uint64 { r := handwrittenClassStaticSetters(x, y); return r[:] }, true)
}

func TestCPPFrontendClassStaticSetterErrors(t *testing.T) {
	m := classStaticSetterModule(t, classStaticSetterPureSource, false)
	checkClassStaticSetterMatrix(t, m, func(x, y uint64) []uint64 { r := handwrittenClassStaticSetterPure(x, y); return r[:] }, false)
}
