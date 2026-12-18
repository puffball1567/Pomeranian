package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNestedNamespaces(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": nestedNamespacesSource}, "main.kirsrc", sourcecompiler.Options{})
	raw, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(round)
	if err != nil || !bytes.Equal(raw, again) || bytes.Contains(raw, []byte("$namespace-function")) || bytes.Contains(raw, []byte("declaration_namespace")) {
		t.Fatal("namespace transport", err)
	}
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
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);for(auto v:r)std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		for _, v := range handwrittenNestedNamespaces(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs / %d complete values match Go per mode", len(nestedStorageInputs()), len(nestedStorageInputs())*11)
}

func TestCPPFrontendNestedNamespaceLookup(t *testing.T) {
	for _, source := range []string{
		`namespace A.B{function f():int64{return 20;}}namespace A{namespace B{function g():int64{return f()+22;}}}function result():int64{return A.B.g();}`,
		`namespace A{function f():int64{return 10;}namespace B{function f():int64{return 20;}namespace C{function f():int64{return 42;}function run():int64{return f();}}}}function result():int64{return A.B.C.run();}`,
		`namespace S{function f():int64{return 1;}}namespace A{namespace S{function f():int64{return 42;}}namespace B{function run():int64{return S.f();}}}function result():int64{return A.B.run();}`,
		`namespace A{namespace Empty{}namespace B{function run():int64{return 42;}}}function result():int64{return A.B.run();}`,
		`type Local=int64;namespace A{function Local(x:int64):int64{return x+1;}namespace B{function run():int64{return Local(41);}}}function result():int64{return A.B.run();}`,
		`namespace A{function box(x:int64):int64{return x+1;}namespace B{function run():int64{return box(41);}}}function result():int64{return A.B.run();}`,
		`const Width:int64=2;namespace A{function Width():int64{return 42;}namespace B{function run():int64{return Width();}}}function result():int64{return A.B.run();}`,
		`namespace A{function use(fn:(value:int64)=>int64):int64{return fn(41);}namespace B{function f(x:int64):int64{return x+1;}function run():int64{return use(B.f);}}}function result():int64{return A.B.run();}`,
		`namespace A_B{function f():int64{return 20;}}namespace A.B{function f():int64{return 22;}}function result():int64{return A_B.f()+A.B.f();}`,
		`namespace ` + strings.Repeat("N.", 15) + `Last{function f():int64{return 42;}}function result():int64{return ` + strings.Repeat("N.", 15) + `Last.f();}`,
	} {
		m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
