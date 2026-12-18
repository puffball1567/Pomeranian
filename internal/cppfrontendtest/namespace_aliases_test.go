package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNamespaceAliases(t *testing.T) {
	m := standardTextModule(t, namespaceAliasFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("namespace alias canonical transport", err)
	}
	baseFiles := namespaceAliasFiles()
	var lines []string
	for _, line := range strings.Split(baseFiles["main.kirsrc"], "\n") {
		if strings.HasPrefix(line, "namespace ") && strings.Contains(line, "=") {
			continue
		}
		lines = append(lines, line)
	}
	baseFiles["main.kirsrc"] = strings.NewReplacer("ExternalAgain.", "Package.Numbers.", "External.", "Package.Numbers.", "NSRoot.", "Tree.", "Branch.", "Tree.Left.", "Point.", "Tree.Left.Deep.", "Mirror.", "Tree.Left.Deep.", "Trim.", "Text.").Replace(strings.Join(lines, "\n"))
	base := standardTextModule(t, baseFiles, "main.kirsrc", sourcecompiler.Options{})
	baseRaw, _, err := kir.Encode(base)
	if err != nil || !bytes.Equal(raw, baseRaw) {
		t.Fatal("namespace aliases changed lowered functions or calls", err)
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
		for _, v := range handwrittenNamespaceAliases(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs / %d complete values match handwritten Go per mode", len(nestedStorageInputs()), len(nestedStorageInputs())*14)
}

func TestCPPFrontendNamespaceAliasCompositions(t *testing.T) {
	cases := []map[string]string{
		{"main.kirsrc": `namespace Alias=N;namespace N{function f(x:int64):int64{return x+1;}function f(x:int32):int64{return int64(x)+2;}}function result():int64{return Alias.f(int64(19))+Alias.f(int32(20));}`},
		{"main.kirsrc": `namespace Alias=N;namespace N{function f<T>(x:T):T{return x;}}function result():int64{const fn:(value:int64)=>int64=Alias.f<int64>;return fn(42);}`},
		{"main.kirsrc": `namespace _namespace_N_f_0=N;namespace N{function f():int64{return 42;}}function result():int64{return N.f();}`},
		{"main.kirsrc": "namespace Alias=N\nnamespace N{function f():int64{return 42;}}\nfunction result():int64{return Alias.f();}"},
		{"main.kirsrc": `namespace Tail=Head.Empty;namespace Head=N;namespace N{namespace Empty{}}function result():int64{return 42;}`},
		{"main.kirsrc": `namespace Alias=N;namespace N{function f():int64{return 42;}namespace Child{function run():int64{return Alias.f();}}}function result():int64{return N.Child.run();}`},
		{"types.kirsrc": `export type Count=int64;`, "main.kirsrc": `import type * as Types from "./types.kirsrc";namespace Alias=Types;type Word=Alias.Count;function result():Word{return Word(42);}`},
		{"main.kirsrc": `namespace Alias=N;namespace N{namespace Child{function value():int64{return 42;}}}namespace Child=Alias.Child;function result():int64{return Child.value();}`},
		{"dep.kirsrc": `export type Pair=[2]int64;export const Data:Pair=[20,22];`, "main.kirsrc": `import * as Values from "./dep.kirsrc";namespace Alias=Values;const Copy:Alias.Pair=Alias.Data;function result():int64{return Copy[0]+Copy[1];}`},
		{"values.kirsrc": `export function value():int64{return 42;}`, "api.kirsrc": `import * as Values from "./values.kirsrc";export default Values;`, "main.kirsrc": `import * as Package from "./api.kirsrc";namespace Alias=Package.default;function result():int64{return Alias.value();}`},
	}
	var chain strings.Builder
	for i := 0; i < 64; i++ {
		if i == 63 {
			fmt.Fprintf(&chain, "namespace Link%d=N;", i)
		} else {
			fmt.Fprintf(&chain, "namespace Link%d=Link%d;", i, i+1)
		}
	}
	chain.WriteString(`namespace N{function f():int64{return 42;}}function result():int64{return Link0.f();}`)
	cases = append(cases, map[string]string{"main.kirsrc": chain.String()})
	for _, files := range cases {
		m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
