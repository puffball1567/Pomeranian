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

func TestCPPFrontendNativeRvalueResultStandardLibrary(t *testing.T) {
	var fs []any
	for _, typ := range []kir.Type{kir.TypeI64, kir.TypeU64} {
		object := kir.NativeObjectTemplateType("optional", "std::optional", []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}})
		add := func(name, op, symbol, q, mode string, params []kir.Value, result kir.Type) {
			life, _ := kir.NativeReferenceResultLifetime(mode)
			fs = append(fs, map[string]any{"name": name + string(typ), "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "optional", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed engaged optional remains valid through immediate scalar copy before automatic receiver destruction.", ResultPassing: mode, ResultLifetime: life}})
		}
		add("Create", "constructor", "std::optional", "", "", []kir.Value{{Name: "value", Type: typ}}, object)
		add("Take", "method", "operator*", "&&", "rvalue-ref-copy", []kir.Value{{Name: "self", Type: object}}, typ)
		add("Const", "const-method", "operator*", "&&", "const-rvalue-ref-copy", []kir.Value{{Name: "self", Type: object}}, typ)
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "standard", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Createi64,Createu64,Takei64,Takeu64,Consti64,Constu64} from "standard";function Evaluate(x:uint64,y:uint64):[4]uint64{const a=Createi64(int64(x));const b=Createi64(int64(y));const c=Createu64(x);const d=Createu64(y);const p=Takei64(a);const q=Consti64(b);const r=Takeu64(c);const s=Constu64(d);return [uint64(p),uint64(q),r,s];}function result():int64{return 42;}`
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
		t.Fatal("missing optional evaluator")
	}
	driver := fmt.Sprintf(`#include <iostream>
#include <bit>
static std::array<std::uint64_t,4> reference(std::uint64_t x,std::uint64_t y){std::optional<std::int64_t> a(std::bit_cast<std::int64_t>(x)),b(std::bit_cast<std::int64_t>(y));std::optional<std::uint64_t> c(x),d(y);return {static_cast<std::uint64_t>(*std::move(a)),static_cast<std::uint64_t>(*std::move(std::as_const(b))),*std::move(c),*std::move(std::as_const(d))};}
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);if(r!=reference(x,y))return 1;for(auto v:r)std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		fmt.Fprintf(&want, "%d %d %d %d \n", x, y, x, y)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
