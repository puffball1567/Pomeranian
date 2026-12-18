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

func TestCPPFrontendNativeValueArrayStandardLibrary(t *testing.T) {
	array := kir.ArrayType(3, kir.TypeI64)
	object := kir.NativeObjectTemplateType("optional", "std::optional", []kir.ForeignTemplateArgument{{Kind: "type", Type: array}})
	var fs []any
	add := func(name, op, symbol, q, mode string, params []kir.Value, result kir.Type) {
		life, _ := kir.NativeReferenceResultLifetime(mode)
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "optional", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, ResultPassing: mode, ResultLifetime: life, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed engaged optional and nonthrowing fixed integer-array snapshots; referenced arrays are copied before reset or owner release."}})
	}
	add("Create", "constructor", "std::optional", "", "", []kir.Value{{Name: "value", Type: array}}, object)
	for i, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		op, q := []string{"const-method", "method", "method", "const-method"}[i], []string{"&", "&", "&&", "&&"}[i]
		add([]string{"Read", "Peek", "Take", "Inspect"}[i], op, "operator*", q, mode, []kir.Value{{Name: "self", Type: object}}, array)
	}
	add("Clear", "method", "reset", "", "", []kir.Value{{Name: "self", Type: object}}, kir.TypeVoid)
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "optional", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Create,Read,Peek,Take,Inspect,Clear} from "optional";function Evaluate(x:uint64,y:uint64):[12]uint64{let a=Create([int64(x),int64(y),int64(x+y)]);const first=Read(a);const second=Peek(a);Clear(a);const b=Create([int64(x),int64(y),int64(x+y)]);const third=Take(b);const c=Create([int64(x),int64(y),int64(x+y)]);const fourth=Inspect(c);return [uint64(first[0]),uint64(first[1]),uint64(first[2]),uint64(second[0]),uint64(second[1]),uint64(second[2]),uint64(third[0]),uint64(third[1]),uint64(third[2]),uint64(fourth[0]),uint64(fourth[1]),uint64(fourth[2])];}function result():int64{return 42;}`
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
		t.Fatal("missing optional array evaluator")
	}
	driver := fmt.Sprintf(`#include <bit>
#include <iostream>
static std::array<std::uint64_t,12> reference(std::uint64_t x,std::uint64_t y){using Values=std::array<std::int64_t,3>;Values v{std::bit_cast<std::int64_t>(x),std::bit_cast<std::int64_t>(y),std::bit_cast<std::int64_t>(x+y)};std::optional<Values> a(v),b(v),c(v);const auto first=*std::as_const(a);const auto second=*a;a.reset();const auto third=*std::move(b);const auto fourth=*std::move(std::as_const(c));return {static_cast<std::uint64_t>(first[0]),static_cast<std::uint64_t>(first[1]),static_cast<std::uint64_t>(first[2]),static_cast<std::uint64_t>(second[0]),static_cast<std::uint64_t>(second[1]),static_cast<std::uint64_t>(second[2]),static_cast<std::uint64_t>(third[0]),static_cast<std::uint64_t>(third[1]),static_cast<std::uint64_t>(third[2]),static_cast<std::uint64_t>(fourth[0]),static_cast<std::uint64_t>(fourth[1]),static_cast<std::uint64_t>(fourth[2])};}
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);if(r!=reference(x,y))return 1;for(auto v:r)std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		for i := 0; i < 4; i++ {
			fmt.Fprint(&want, x, " ", y, " ", x+y, " ")
		}
		fmt.Fprintln(&want)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
