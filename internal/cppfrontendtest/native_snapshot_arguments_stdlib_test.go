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

func TestCPPFrontendNativeSnapshotArgumentsStandardLibrary(t *testing.T) {
	array := kir.ArrayType(3, kir.TypeI64)
	owner := kir.NativeObjectTemplateType("optional", "std::optional", []kir.ForeignTemplateArgument{{Kind: "type", Type: array}})
	var functions []any
	add := func(name, op, symbol, q, mode string, params []kir.Value, result kir.Type, passing []string) {
		life, _ := kir.NativeReferenceResultLifetime(mode)
		functions = append(functions, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "optional", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, ResultPassing: mode, ResultLifetime: life, ParameterPassing: passing, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed engaged optional array construction from independent mutable/const rvalue snapshots and copied results before reset/release."}})
	}
	for i, mode := range []string{"rvalue-ref", "const-rvalue-ref"} {
		add([]string{"CreateMove", "CreateConst"}[i], "constructor", "std::optional", "", "", []kir.Value{{Name: "value", Type: array}}, owner, []string{mode})
	}
	for i, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		add([]string{"Read", "Peek", "Take", "Inspect"}[i], []string{"const-method", "method", "method", "const-method"}[i], "operator*", []string{"&", "&", "&&", "&&"}[i], mode, []kir.Value{{Name: "self", Type: owner}}, array, nil)
	}
	add("Clear", "method", "reset", "", "", []kir.Value{{Name: "self", Type: owner}}, kir.TypeVoid, nil)
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "optional", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	var source, reference strings.Builder
	source.WriteString(`import cpp {CreateMove,CreateConst,Read,Peek,Take,Inspect,Clear} from "optional";function Evaluate(x:uint64,y:uint64):[27]uint64{const input:[3]int64=[int64(x),int64(y),int64(x+y)];`)
	reference.WriteString(`
// @contract as_const { borrows: $1 }
#include <bit>
#include <iostream>
static std::array<std::uint64_t,27> reference(std::uint64_t x,std::uint64_t y){using Values=std::array<std::int64_t,3>;const Values input{std::bit_cast<std::int64_t>(x),std::bit_cast<std::int64_t>(y),std::bit_cast<std::int64_t>(x+y)};`)
	var sourceWords, nativeWords []string
	for i, ctor := range []string{"CreateMove", "CreateConst"} {
		for _, name := range []string{"a", "b", "c"} {
			fmt.Fprintf(&source, "let %s%d=%s(input);", name, i, ctor)
			arg := "std::move(input)"
			if i == 0 {
				fmt.Fprintf(&reference, "auto %s_input%d=input;", name, i)
				arg = fmt.Sprintf("std::move(%s_input%d)", name, i)
			}
			fmt.Fprintf(&reference, "std::optional<Values> %s%d(%s);", name, i, arg)
		}
		fmt.Fprintf(&source, "const r%d=Read(a%d),p%d=Peek(a%d);Clear(a%d);const t%d=Take(b%d),z%d=Inspect(c%d);", i, i, i, i, i, i, i, i, i)
		fmt.Fprintf(&reference, "const auto r%d=*std::as_const(a%d),p%d=*a%d;a%d.reset();const auto t%d=*std::move(b%d),z%d=*std::move(std::as_const(c%d));", i, i, i, i, i, i, i, i, i)
		for _, name := range []string{"r", "p", "t", "z"} {
			for j := 0; j < 3; j++ {
				v := fmt.Sprintf("%s%d[%d]", name, i, j)
				sourceWords = append(sourceWords, "uint64("+v+")")
				nativeWords = append(nativeWords, "static_cast<std::uint64_t>("+v+")")
			}
		}
	}
	for j := 0; j < 3; j++ {
		v := fmt.Sprintf("input[%d]", j)
		sourceWords = append(sourceWords, "uint64("+v+")")
		nativeWords = append(nativeWords, "static_cast<std::uint64_t>("+v+")")
	}
	fmt.Fprintf(&source, "return [%s];}function result():int64{return 42;}", strings.Join(sourceWords, ","))
	fmt.Fprintf(&reference, "return {%s};}\n", strings.Join(nativeWords, ","))
	m := standardTextModule(t, map[string]string{"main.kirsrc": source.String()}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluator")
	}
	fmt.Fprintf(&reference, `int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);if(r!=reference(x,y))return 1;for(auto n:r)std::cout<<n<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range snapshotArgumentInputs() {
		x, y := p[0], p[1]
		fmt.Fprintln(&input, x, y)
		for i := 0; i < 9; i++ {
			fmt.Fprint(&want, x, " ", y, " ", x+y, " ")
		}
		fmt.Fprintln(&want)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, reference.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
