package cppfrontendtest

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendClassOperatorEffects(t *testing.T) {
	d := t.TempDir()
	header, err := os.ReadFile("testdata/class_operator_effects.hpp")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "header.cpp")
	if err := os.WriteFile(p, []byte(strings.TrimPrefix(string(header), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, p)
	var functions []any
	for i, symbol := range []string{"reset", "next", "count", "events"} {
		result := kir.TypeU64
		var params []kir.Value
		if i == 0 {
			result = kir.TypeVoid
		}
		if i == 1 {
			params = []kir.Value{{Name: "value", Type: kir.TypeU64}, {Name: "tag", Type: kir.TypeU64}}
		}
		functions = append(functions, map[string]any{"name": []string{"Reset", "Next", "Count", "Trace"}[i], "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "class_operator_effects.hpp", Symbol: "operator_effects::" + symbol, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Reviewed synchronous scalar event recording for evaluation-order verification."}})
	}
	raw, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "effects", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(catalog, raw, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Reset,Next,Count,Trace} from "effects";` + classOperatorsDefinition + `
 function Events(x:uint64):[9]uint64{
 Reset();const sum=new Word(Next(x,uint64(1)))+new Word(Next(uint64(7),uint64(2)));const c1=Count();const t1=Trace();
 Reset();const different=new Word(Next(x,uint64(1)))!=new Word(Next(x+uint64(256),uint64(2)));const c2=Count();const t2=Trace();
 Reset();const inverse=~new Word(Next(x,uint64(3)));return [sum.value,(different?uint64(1):uint64(0)),inverse.value,c1,t1,c2,t2,Count(),Trace()];}
 function result():int64{return 42;}`
	raw, err = generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Events" {
			fn = f
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing event evaluator")
	}
	driver := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x;while(std::cin>>x){for(auto v:%s(x))std::cout<<v<<' ';std::cout<<'\n';}}`, fn.Symbol)
	var input, want strings.Builder
	for _, x := range lazyOwnerInputs() {
		v := uint64(x)
		fmt.Fprintln(&input, v)
		fmt.Fprintln(&want, v+7, 0, ^v, 2, 133, 2, 133, 1, "3 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	t.Logf("%d observations / %d complete values and event counters: operator arguments evaluate once in left-to-right order, including rewritten inequality", len(lazyOwnerInputs()), len(lazyOwnerInputs())*9)
}
