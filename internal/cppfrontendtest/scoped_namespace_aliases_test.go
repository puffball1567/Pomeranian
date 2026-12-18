package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendScopedNamespaceAliases(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": scopedNamespaceAliasSource}, "main.kirsrc", sourcecompiler.Options{})
	raw, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(round)
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal("canonical scoped alias transport", err)
	}
	plain := strings.NewReplacer("namespace Public=App;", "", "namespace Root=Public.Local;", "", "namespace N=Local;", "", "namespace Local=Library.Numbers;", "", "namespace N=Library.Narrow;", "", "Public.N.", "Library.Numbers.", "Public.Local.", "Library.Numbers.", "Public.", "App.", "Root.", "Library.Numbers.", "N.value(", "Library.Narrow.value(", "N.", "Library.Numbers.", "Local.", "Library.Numbers.").Replace(scopedNamespaceAliasSource)
	base := standardTextModule(t, map[string]string{"main.kirsrc": plain}, "main.kirsrc", sourcecompiler.Options{})
	baseRaw, _, err := kir.Encode(base)
	if err != nil || !bytes.Equal(raw, baseRaw) {
		t.Fatal("scoped aliases changed canonical KIR", err)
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
		for _, v := range handwrittenScopedNamespaceAliases(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs / %d full values match handwritten Go per mode", len(nestedStorageInputs()), len(nestedStorageInputs())*10)
}

func scopedNamespaceAliasCompositions() []map[string]string {
	cases := []map[string]string{
		{"main.kirsrc": `namespace Target{function value():int64{return 42;}}namespace App{namespace Local=Target;function run():int64{return Local.value();}}function result():int64{return App.run();}`},
		{"main.kirsrc": "namespace Target{const Value:int64=42;}\nnamespace App{namespace Local=Target\nfunction run():int64{return Local.Value;}}\nfunction result():int64{return App.Local.Value;}"},
		{"main.kirsrc": `namespace Outer{namespace Real{function value():int64{return 42;}}namespace Child{namespace Alias=Real;function run():int64{return Alias.value();}}}function result():int64{return Outer.Child.run();}`},
		{"main.kirsrc": `namespace Outer{namespace Child{namespace Alias=Next;function run():int64{return Alias.value();}}}namespace Outer.Child{namespace Next=Target;}namespace Target{function value():int64{return 42;}}function result():int64{return Outer.Child.run();}`},
		{"main.kirsrc": `namespace Root=Outer;namespace Outer{namespace Local=Target;}namespace Target{namespace Inner{const Value:int64=42;}}namespace Sub=Root.Local.Inner;function result():int64{return Sub.Value;}`},
		{"main.kirsrc": `namespace Outer{namespace Local=Middle.Child;}namespace Middle{namespace Child=Target;}namespace Target{const Value:int64=42;}function result():int64{return Outer.Local.Value;}`},
		{"main.kirsrc": `namespace Outer{namespace Empty=Target.Empty;}namespace Target{namespace Empty{}}namespace Alias=Outer.Empty;function result():int64{return 42;}`},
		{"main.kirsrc": `namespace Real{function f(x:int64):int64{return x+1;}function f(x:int32):int64{return int64(x)+2;}}namespace App{namespace Local=Real;}function result():int64{return App.Local.f(int64(19))+App.Local.f(int32(20));}`},
		{"dep.kirsrc": `export type Word=int64;export const Value:Word=42;`, "main.kirsrc": `import * as Package from "./dep.kirsrc";namespace App{namespace Local=Package;type Word=Local.Word;const Value:Word=Local.Value;}function result():int64{return App.Value;}`},
		{"dep.kirsrc": `export type Word=int64;`, "main.kirsrc": `import type * as Package from "./dep.kirsrc";namespace App{namespace Local=Package;function value(x:Local.Word):Local.Word{return x;}}function result():int64{return App.value(42);}`},
		{"main.kirsrc": `namespace Local{const Value:int64=99;}namespace Other{const Value:int64=42;}namespace App{namespace Local=Other;namespace Child{function run():int64{return Local.Value;}}}function result():int64{return App.Child.run();}`},
		{"main.kirsrc": `namespace Target{const Value:int64=42;}namespace App{namespace Local=Target;function run():int64{const fn=(x:int64):int64=>x+Local.Value;return fn(0);}}function result():int64{return App.run();}`},
	}
	var chain strings.Builder
	chain.WriteString(`namespace Root=App;namespace App{`)
	for i := 0; i < 63; i++ {
		if i == 62 {
			fmt.Fprintf(&chain, "namespace A%d=Target;", i)
		} else {
			fmt.Fprintf(&chain, "namespace A%d=A%d;", i, i+1)
		}
	}
	chain.WriteString(`}namespace Target{const Value:int64=42;}function result():int64{return Root.A0.Value;}`)
	return append(cases, map[string]string{"main.kirsrc": chain.String()})
}

func TestCPPFrontendScopedNamespaceAliasCompositions(t *testing.T) {
	for _, files := range scopedNamespaceAliasCompositions() {
		m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
