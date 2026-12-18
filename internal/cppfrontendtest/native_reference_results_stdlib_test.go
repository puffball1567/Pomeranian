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

func TestCPPFrontendNativeReferenceResultStandardLibrary(t *testing.T) {
	optional := kir.NativeObjectTemplateType("optional", "std::optional", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}})
	bitset := kir.NativeObjectTemplateType("bitset", "std::bitset", []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: "64"}})
	var fs []any
	add := func(name, header, op, symbol, q string, params []kir.Value, result kir.Type, mode string) {
		life, _ := kir.NativeReferenceResultLifetime(mode)
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: header, Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed nonthrowing standard value operations; optional is constructed engaged and read only before reset, and projected references do not escape.", ResultPassing: mode, ResultLifetime: life}})
	}
	add("Optional", "optional", "constructor", "std::optional", "", []kir.Value{{Name: "value", Type: kir.TypeI64}}, optional, "")
	add("Read", "optional", "const-method", "operator*", "&", []kir.Value{{Name: "self", Type: optional}}, kir.TypeI64, "const-ref-copy")
	add("Peek", "optional", "method", "operator*", "&", []kir.Value{{Name: "self", Type: optional}}, kir.TypeI64, "ref-copy")
	add("Clear", "optional", "method", "reset", "", []kir.Value{{Name: "self", Type: optional}}, kir.TypeVoid, "")
	add("Bits", "bitset", "constructor", "std::bitset", "", []kir.Value{{Name: "value", Type: kir.TypeU64}}, bitset, "")
	add("Shift", "bitset", "method", "operator<<=", "", []kir.Value{{Name: "self", Type: bitset}, {Name: "n", Type: kir.TypeU64}}, kir.TypeVoid, "receiver-ref-discard")
	add("Flip", "bitset", "method", "flip", "", []kir.Value{{Name: "self", Type: bitset}}, kir.TypeVoid, "receiver-ref-discard")
	add("Count", "bitset", "const-method", "count", "", []kir.Value{{Name: "self", Type: bitset}}, kir.TypeU64, "")
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "standard", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Optional,Read,Peek,Clear,Bits,Shift,Flip,Count} from "standard";function Evaluate(x:uint64,n:uint64):[4]uint64{let bits=Bits(x);Shift(bits,n);const shifted=Count(bits);Flip(bits);const flipped=Count(bits);let value=Optional(int64(x));const saved=Read(value);const snapshot=Peek(value);Clear(value);return [shifted,flipped,uint64(saved),uint64(snapshot)];}function result():int64{return 42;}`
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
int main(){std::uint64_t x,n;while(std::cin>>x>>n){for(auto v:%s(x,n))std::cout<<v<<' ';std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, n := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, n)
		shift := uint64(0)
		if n < 64 {
			shift = x << n
		}
		fmt.Fprintf(&want, "%d %d %d %d \n", bits.OnesCount64(shift), bits.OnesCount64(^shift), x, x)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
