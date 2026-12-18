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

func TestCPPFrontendNativeFreeOperatorStandardLibrary(t *testing.T) {
	constant := []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: "64"}}
	owner := kir.NativeObjectTemplateType("bitset", "std::bitset", constant)
	var functions []any
	add := func(name, op, symbol string, params []kir.Value, result kir.Type, modes []string, args []kir.ForeignTemplateArgument) {
		functions = append(functions, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "bitset", Symbol: symbol, ObjectOperation: op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed fixed-size bitset value operators retain no arguments, allocate no storage and throw no exceptions.", ParameterPassing: modes, TemplateSpecialization: args}})
	}
	add("Make", "constructor", "std::bitset", []kir.Value{{Name: "value", Type: kir.TypeU64}}, owner, nil, nil)
	for i, token := range []string{"&", "|", "^", "&"} {
		args := []kir.ForeignTemplateArgument(nil)
		if i == 3 {
			args = constant
		}
		add([]string{"And", "Or", "Xor", "AndExplicit"}[i], "factory", "std::operator"+token, []kir.Value{{Name: "left", Type: owner}, {Name: "right", Type: owner}}, owner, []string{"const-ref", "const-ref"}, args)
	}
	raw, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "bits", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Make,And,Or,Xor,AndExplicit} from "bits";type Bits=CppObject<"bitset","std::bitset",[CppValue<uint64,64>]>;`
	for _, name := range []string{"And", "Or", "Xor", "AndExplicit"} {
		source += `function Run` + name + `(x:uint64,y:uint64):Bits{return ` + name + `(Make(x),Make(y));}`
	}
	source += `function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbols []string
	for _, name := range []string{"RunAnd", "RunOr", "RunXor", "RunAndExplicit"} {
		for _, f := range m.Functions {
			if f.Name == name {
				symbols = append(symbols, f.Symbol)
			}
		}
	}
	if len(symbols) != 4 {
		t.Fatal("missing bitset operator evaluators")
	}
	var driver, input, want strings.Builder
	driver.WriteString("#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, symbol := range symbols {
		fmt.Fprintf(&driver, "std::cout<<%s(x,y).get().to_ullong()<<' ';", symbol)
	}
	driver.WriteString("std::cout<<'\\n';}}")
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		fmt.Fprintln(&want, x&y, x|y, x^y, fmt.Sprint(x&y)+" ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("%d pairs / %d complete 64-bit results match Go: std::bitset<64> free &, | and ^ operators with deduced and explicit constant template targets, no custom C++ header or forwarding function", len(nestedStorageInputs()), len(nestedStorageInputs())*4)
}
