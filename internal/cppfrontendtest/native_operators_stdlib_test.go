package cppfrontendtest

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/bits"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeOperatorStandardLibrary(t *testing.T) {
	owner := kir.NativeObjectTemplateType("bitset", "std::bitset", []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: "64"}})
	self := []kir.Value{{Name: "self", Type: owner}}
	var functions []any
	add := func(name, op, symbol string, params []kir.Value, result kir.Type, modes []string) {
		functions = append(functions, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "bitset", Symbol: symbol, ObjectOperation: op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed fixed-size bitset value operations retain no arguments, perform no allocation and throw no exceptions.", ParameterPassing: modes}})
	}
	add("Make", "constructor", "std::bitset", []kir.Value{{Name: "value", Type: kir.TypeU64}}, owner, nil)
	add("Count", "const-method", "count", self, kir.TypeU64, nil)
	add("Invert", "const-method", "operator~", self, owner, nil)
	add("Shift", "const-method", "operator<<", append(append([]kir.Value(nil), self...), kir.Value{Name: "amount", Type: kir.TypeU64}), owner, nil)
	add("Equal", "const-method", "operator==", append(append([]kir.Value(nil), self...), kir.Value{Name: "other", Type: owner}), kir.TypeBool, []string{"receiver", "const-ref"})
	raw, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "bits", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Make,Count,Invert,Shift,Equal} from "bits";
 function Evaluate(x:uint64,n:uint64):[4]uint64{const a=Make(x);const b=Invert(a);const c=Shift(a,n);return [Count(a),Count(b),Count(c),Equal(a,Make(x))?uint64(1):uint64(0)];}
 function result():int64{return 42;}`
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
		t.Fatal("missing std::bitset evaluator")
	}
	probe := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x,n;while(std::cin>>x>>n){for(auto v:%s(x,n))std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, pair := range nestedStorageInputs() {
		x, n := uint64(pair[0]), uint64(pair[1])
		fmt.Fprintln(&input, x, n)
		var shifted uint64
		if n < 64 {
			shifted = x << n
		}
		fmt.Fprintln(&want, bits.OnesCount64(x), bits.OnesCount64(^x), bits.OnesCount64(shifted), "1 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("%d pairs / %d complete values match Go math/bits using std::bitset<64> constructors, native operators and owner results without a custom C++ header or forwarding function", len(nestedStorageInputs()), len(nestedStorageInputs())*4)
}
