package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNamespaceData(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": namespaceDataSource}, "main.kirsrc", sourcecompiler.Options{})
	raw, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(round)
	if err != nil || !bytes.Equal(raw, again) || bytes.Contains(raw, []byte("declaration_namespace")) || bytes.Contains(raw, []byte("$namespace-function")) {
		t.Fatal("namespace data canonical transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	borrow := false
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
		if strings.HasPrefix(f.Name, "_namespace_Config_Read_") {
			borrow = f.Parameters[0].Ownership == kir.OwnershipBorrow
		}
	}
	if symbol == "" || !borrow {
		t.Fatal("missing evaluator or automatic owning-record borrow")
	}
	driver := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto result=%s(x,y);for(auto v:result)std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		for _, v := range handwrittenNamespaceData(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs / %d complete values match handwritten Go per mode", len(nestedStorageInputs()), len(nestedStorageInputs())*13)
}

func TestCPPFrontendNamespaceDataCompositions(t *testing.T) {
	for _, source := range []string{
		"namespace N{type Word=int64\nconst Width:Word=2\nconst Values:[Width]Word=[20,22]\nfunction run():Word{return Values[0]+Values[1];}}function result():int64{return N.run();}",
		`namespace N{type Word=int64;function run():Word{return Value;}}namespace N{const Value:Word=42;}function result():int64{return N.run();}`,
		`namespace A{const Value:int64=20;namespace B{type Word=int64;const Value:Word=22;function run():Word{return A.Value+Value;}}}function result():int64{return A.B.run();}`,
		`namespace N{type Fn=(value:int64)=>int64;function plus(x:int64):int64{return x+1;}function run(fn:Fn=plus):int64{return fn(41);}}function result():int64{return N.run();}`,
		`namespace N{type Word=int64;function identity<T>(x:T):T{return x;}}function result():int64{return N.identity<N.Word>(42);}`,
		`namespace N{type Word=int32;function run():int64{type Word=int64;const data:[Word(2)]Word=[20,22];return data[0]+data[1];}}function result():int64{return N.run();}`,
		`namespace N{const Width:int64=7;function run():int64{type Width=int64;const data:[Width(2)]int64=[20,22];return data[0]+data[1];}}function result():int64{return N.run();}`,
		`namespace N{type box=int64;function run():box{return box(42);}}function result():int64{return N.run();}`,
		`namespace N{const box:int64=42;function run():int64{return box;}}function result():int64{return N.run();}`,
		`namespace N{const Width:int64=2;type Row={Width:int64};const Default:Row={Width:42};function run():int64{return Default.Width;}}function result():int64{return N.run();}`,
		`namespace N{type Word=int64;const Width:int64=2;}namespace A=N;type Values=[A.Width]A.Word;function result():int64{const data:Values=[20,22];return data[0]+data[1];}`,
		namespaceDataTypeShadowSource,
	} {
		m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
