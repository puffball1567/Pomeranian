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

func TestCPPFrontendNativeFreeReferenceResultStandardLibrary(t *testing.T) {
	owner := kir.NativeObjectTemplateType("tuple", "std::tuple", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}, {Kind: "type", Type: kir.TypeU64}})
	var fs []any
	contract := func(symbol, op string, modes []string, mode string) *kir.ForeignCPP {
		life, _ := kir.NativeReferenceResultLifetime(mode)
		return &kir.ForeignCPP{Header: "tuple", Symbol: symbol, ObjectOperation: op, ParameterPassing: modes, ResultPassing: mode, ResultLifetime: life, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed exact tuple element access copies before borrowed or consumed owners release, without retaining native references."}
	}
	fs = append(fs, map[string]any{"name": "Tuple", "parameters": []kir.Value{{Name: "a", Type: kir.TypeI64}, {Name: "b", Type: kir.TypeU64}}, "result": owner, "contract": contract("std::tuple", "constructor", nil, "")})
	for i, typ := range []kir.Type{kir.TypeI64, kir.TypeU64} {
		for j, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
			c := contract("std::get", "function", []string{[]string{"const-ref", "ref", "rvalue-ref", "const-rvalue-ref"}[j]}, mode)
			c.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: fmt.Sprint(i)}}
			fs = append(fs, map[string]any{"name": []string{"Read", "Ref", "Take", "Inspect"}[j] + fmt.Sprint(i), "parameters": []kir.Value{{Name: "value", Type: owner}}, "result": typ, "contract": c})
		}
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "tuples", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Tuple,Read0,Read1,Ref0,Ref1,Take0,Take1,Inspect0,Inspect1} from "tuples";function Evaluate(x:uint64,y:uint64):[8]uint64{let a=Tuple(int64(x),y);const r0=Read0(a);const r1=Read1(a);const m0=Ref0(a);const m1=Ref1(a);const b=Tuple(int64(x),y);const c=Tuple(int64(x),y);const d=Tuple(int64(x),y);const e=Tuple(int64(x),y);const t0=Take0(b);const t1=Take1(c);const q0=Inspect0(d);const q1=Inspect1(e);return [uint64(r0),r1,uint64(m0),m1,uint64(t0),t1,uint64(q0),q1];}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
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
		t.Fatal("missing tuple evaluator")
	}
	driver := fmt.Sprintf(`#include <iostream>
#include <bit>
static std::array<std::uint64_t,8> reference(std::uint64_t x,std::uint64_t y){using Tuple=std::tuple<std::int64_t,std::uint64_t>;Tuple a(std::bit_cast<std::int64_t>(x),y),b(a),c(a),d(a),e(a);return {static_cast<std::uint64_t>(std::get<0>(std::as_const(a))),std::get<1>(std::as_const(a)),static_cast<std::uint64_t>(std::get<0>(a)),std::get<1>(a),static_cast<std::uint64_t>(std::get<0>(std::move(b))),std::get<1>(std::move(c)),static_cast<std::uint64_t>(std::get<0>(std::move(std::as_const(d)))),std::get<1>(std::move(std::as_const(e)))};}
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);if(r!=reference(x,y))return 1;for(auto v:r)std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		fmt.Fprintf(&want, "%d %d %d %d %d %d %d %d \n", x, y, x, y, x, y, x, y)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
