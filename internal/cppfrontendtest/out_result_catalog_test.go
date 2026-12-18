package cppfrontendtest

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type outBinding struct {
	Name       string         `json:"name"`
	Parameters []kir.Value    `json:"parameters"`
	Result     kir.Type       `json:"result"`
	Contract   kir.ForeignCPP `json:"contract"`
}

func outResultBindings() []outBinding {
	var functions []outBinding
	for _, linkage := range []string{"c", "cpp"} {
		add := func(name, symbol, mode string, result kir.Type, params []kir.Value, passing []string, template kir.Type) {
			f := outBinding{Name: linkage + name, Parameters: params, Result: result, Contract: kir.ForeignCPP{Header: "out_result.h", Symbol: symbol, LanguageLinkage: linkage, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture writes only within output capacity and retains/releases no buffer pointers.", ResultPassing: mode, NoEscape: true, ParameterPassing: passing}}
			if linkage == "cpp" {
				f.Contract.Header = "out_result.hpp"
				f.Contract.Symbol = "out_test::" + symbol
				if template != "" {
					f.Contract.TemplateArguments = []kir.Type{template}
				}
			}
			functions = append(functions, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			value, buffer := "c_out_"+string(typ), "c_buffer_"+string(typ)
			if linkage == "cpp" {
				value, buffer = "value", "buffer"
			}
			params := []kir.Value{{Name: "value", Type: typ}}
			add("Value"+string(typ), value, "out-value", typ, params, nil, typ)
			add("Buffer"+string(typ), buffer, "out-buffer", kir.ArrayType(3, typ), params, nil, typ)
		}
		zero, partial, mix, buffer := "c_out_zero", "c_out_partial", "c_out_mix", "c_buffer_u64"
		if linkage == "cpp" {
			zero, partial, mix, buffer = "zero", "partial", "mix", "buffer"
		}
		add("Zero", zero, "out-value", kir.TypeU64, nil, nil, "")
		add("Partial", partial, "out-buffer", kir.ArrayType(3, kir.TypeU64), []kir.Value{{Name: "x", Type: kir.TypeU64}}, nil, "")
		add("Empty", buffer, "out-buffer", kir.ArrayType(0, kir.TypeU64), []kir.Value{{Name: "x", Type: kir.TypeU64}}, nil, kir.TypeU64)
		add("Large", buffer, "out-buffer", kir.ArrayType(4096, kir.TypeU64), []kir.Value{{Name: "x", Type: kir.TypeU64}}, nil, kir.TypeU64)
		add("Mix", mix, "out-buffer", kir.ArrayType(8, kir.TypeU8), []kir.Value{{Name: "input", Type: kir.ArrayType(8, kir.TypeU8)}}, []string{"const-buffer"}, "")
	}
	for _, item := range []struct {
		name, symbol string
		result       kir.Type
	}{{"Reset", "c_out_reset", kir.TypeVoid}, {"Calls", "c_out_calls", kir.TypeU64}} {
		functions = append(functions, outBinding{Name: item.name, Result: item.result, Contract: kir.ForeignCPP{Header: "out_result.h", Symbol: item.symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture call counter."}})
	}
	functions = append(functions, outBinding{Name: "Next", Result: kir.TypeU64, Contract: kir.ForeignCPP{Header: "out_result.h", Symbol: "c_out_next", LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous counter output without pointer retention.", ResultPassing: "out-value", NoEscape: true}})
	return functions
}

func writeOutCatalog(t *testing.T, functions []outBinding) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "output", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func outResultSource() string {
	var names []string
	for _, f := range outResultBindings() {
		names = append(names, f.Name)
	}
	var source strings.Builder
	fmt.Fprintf(&source, "import cpp {%s} from \"output\";function Evaluate(x:int64):int64{Reset();let sum=uint64(0);", strings.Join(names, ","))
	source.WriteString(`const order=[Next(),Next()];assert(order==[uint64(1),uint64(2)]);Reset();`)
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
		for _, linkage := range []string{"c", "cpp"} {
			fmt.Fprintf(&source, "{const value=%sValue%s(%s(x));let data=%sBuffer%s(value);assert(data==[value,value,value]);const copy=data;data[0]=%s(0);assert(copy[0]==value);sum+=uint64(value);for(const v of copy){sum+=uint64(v);}}", linkage, short, typ, linkage, short, typ)
		}
	}
	source.WriteString(`assert(Calls()==uint64(16));const pair=[cValueu64(uint64(1)),cValueu64(uint64(2))];assert(pair==[uint64(1),uint64(2)]);assert(Calls()==uint64(18));`)
	for _, linkage := range []string{"c", "cpp"} {
		fmt.Fprintf(&source, `assert(%sZero()==uint64(0));{const a=%sPartial(uint64(x));assert(a==[uint64(0),uint64(0),uint64(x)]);sum+=a[2];}assert(len(%sEmpty(uint64(x)))==0);{const a=%sLarge(uint64(x));assert(a[0]==uint64(x));assert(a[4095]==uint64(x));sum+=a[4095];}{const input=toBytesLE(uint64(x));let reversed=%sMix(input);assert(reversed==toReversed(input));reversed[0]=uint8(0);assert(input==toBytesLE(uint64(x)));for(const b of input){sum+=uint64(b);}}`, linkage, linkage, linkage, linkage, linkage)
	}
	source.WriteString(`assert(Calls()==uint64(23));return int64(sum);}function result():int64{return Evaluate(1);}`)
	return source.String()
}
