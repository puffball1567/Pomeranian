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

func TestCPPFrontendNativeScalarConversionStandardLibrary(t *testing.T) {
	owner := kir.NativeObjectType("chrono", "std::chrono::month")
	var fs []any
	for _, s := range []struct {
		name, op, symbol string
		params           []kir.Value
		result           kir.Type
	}{
		{"Make", "constructor", "std::chrono::month", []kir.Value{{Name: "value", Type: kir.TypeU32}}, owner},
		{"Read", "const-method", "operator std::uint32_t", []kir.Value{{Name: "self", Type: owner}}, kir.TypeU32},
		{"Valid", "const-method", "ok", []kir.Value{{Name: "self", Type: owner}}, kir.TypeBool},
	} {
		fs = append(fs, map[string]any{"name": s.name, "parameters": s.params, "result": s.result, "contract": kir.ForeignCPP{Header: "chrono", Symbol: s.symbol, ObjectOperation: s.op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "C++20 month stores a scalar value, performs no allocation, retains no arguments and provides nonthrowing value conversion."}})
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "calendar", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Make,Read,Valid} from "calendar";function Evaluate(n:uint64):[2]uint64{const day=Make(uint32(n%uint64(12)+1));return [uint64(Read(day)),Valid(day)?uint64(1):uint64(0)];}function result():int64{return 42;}`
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
		t.Fatal("missing evaluator")
	}
	driver := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t n;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		n := uint64(p[0])
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, n%12+1, "1 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
