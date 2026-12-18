package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNamespaceDeclarations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": namespaceDeclarationsSource}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("namespace canonical transport", err)
	}
	for _, token := range []string{"$namespace-function", "declaration_namespace"} {
		if bytes.Contains(raw, []byte(token)) {
			t.Fatal("namespace parser metadata escaped", token)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var fn kir.Function
	borrow := false
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			fn = f
		}
		if strings.HasPrefix(f.Name, "_namespace_Storage_Read_") {
			borrow = f.Parameters[0].Ownership == kir.OwnershipBorrow
		}
	}
	if fn.Symbol == "" || !borrow {
		t.Fatal("missing evaluator or automatic namespace owner borrowing")
	}
	driver := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);for(auto v:r.%s)std::cout<<v<<' ';for(auto v:r.%s)std::cout<<v<<' ';std::cout<<'\n';}}`, fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "flags"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		for _, v := range handwrittenNamespaceDeclarations(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs / %d complete Go-modeled values/comparison flags per mode: qualified and lexical lookup, reopening, generic/default/callback/closure/shadowing, bounded recursion and automatic owner replacement", len(nestedStorageInputs()), len(nestedStorageInputs())*15)
}
func TestCPPFrontendNamespaceCompositions(t *testing.T) {
	for _, source := range []string{
		`namespace A{function f(x:int64):int64{return x+1;}function f(x:int32):int64{return int64(x)+2;}}function result():int64{return A.f(int64(19))+A.f(int32(20));}`,
		`type Pair={a:int64;b:int64};namespace A{function make(x:int64):Pair{return {a:x,b:x+2};}function sum(p:Pair):int64{return p.a+p.b;}}function result():int64{return A.sum(A.make(20));}`,
		`namespace A{function values():[2]int64{return [20,22];}}function result():int64{const a=A.values();return a[0]+a[1];}`,
		`namespace Empty{};namespace A{function identity<T>(x:T):T{return x;}}function result():int64{const f:(value:int64)=>int64=A.identity<int64>;return f(42);}`,
		`namespace A{function f(x:int64,y:int64=22):int64{return x+y;}}function result():int64{return A.f(20);}`,
		`type Local=int64;namespace N{function Local(x:int64):int64{return x+1;}function Run():int64{return Local(41);}}function result():int64{return N.Run();}`,
		`namespace N{function box(x:int64):int64{return x+1;}function Run():int64{return box(41);}}function result():int64{return N.Run();}`,
		`const Width:int64=2;namespace N{function Width():int64{return 42;}function Run():int64{return Width();}}function result():int64{return N.Run();}`,
		`namespace N{function N():int64{return 20;}function value():int64{return 22;}function run():int64{return N.N()+N.value();}}function result():int64{return N.run();}`,
	} {
		m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
