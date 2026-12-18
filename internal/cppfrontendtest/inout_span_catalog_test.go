package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func inoutSpanBindings() []outBinding {
	var bindings []outBinding
	add := func(name, symbol, mode string, typ kir.Type, params []kir.Value, passing []string) {
		bindings = append(bindings, outBinding{Name: name, Parameters: params, Result: typ, Contract: kir.ForeignCPP{
			Header: "mutable_span.hpp", Symbol: "mutable_span::" + symbol, LanguageLinkage: "cpp",
			Effects: "stateful", NoThrow: true, Safety: "trusted",
			TrustReason:   "Synchronous fixture changes only the initialized call-scoped snapshot, stays within span extent and retains no views or references.",
			ResultPassing: mode, NoEscape: mode != "", ParameterPassing: passing,
		}})
	}
	for _, mode := range []string{"inout-span", "inout-span-fixed"} {
		prefix := "D"
		if mode == "inout-span-fixed" {
			prefix = "F"
		}
		for _, element := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64, kir.TypeBool} {
			typ := kir.ArrayType(3, element)
			add(prefix+string(element), "rotate", mode, typ, []kir.Value{{Name: "input", Type: typ}}, nil)
		}
		for _, shape := range []struct {
			name string
			typ  kir.Type
		}{
			{"Empty", kir.ArrayType(0, kir.TypeU8)}, {"EmptyWords", kir.ArrayType(0, kir.TypeString)},
			{"EmptyRows", kir.ArrayType(0, kir.ArrayType(2, kir.TypeString))},
			{"Words", kir.ArrayType(3, kir.TypeString)}, {"Rows", kir.ArrayType(2, kir.ArrayType(2, kir.TypeString))},
			{"Matrix", kir.ArrayType(2, kir.ArrayType(2, kir.TypeU16))}, {"Large", kir.ArrayType(4096, kir.TypeU8)},
		} {
			add(prefix+shape.name, "rotate", mode, shape.typ, []kir.Value{{Name: "input", Type: shape.typ}}, nil)
		}
		for _, shape := range []struct {
			name    string
			element kir.Type
			passing string
		}{
			{"Partial", kir.TypeU8, "const-ref"}, {"PartialWords", kir.TypeString, "string-const-ref"},
			{"PartialRows", kir.ArrayType(2, kir.TypeString), "array-const-ref"},
		} {
			typ := kir.ArrayType(3, shape.element)
			add(prefix+shape.name, "first", mode, typ, []kir.Value{{Name: "input", Type: typ}, {Name: "replacement", Type: shape.element}}, []string{"value", shape.passing})
		}
	}
	typ := kir.ArrayType(3, kir.TypeU8)
	add("Ordered", "ordered", "inout-span-fixed", typ, []kir.Value{{Name: "input", Type: typ}, {Name: "readOnly", Type: typ}, {Name: "bias", Type: kir.TypeU64}}, []string{"value", "const-buffer", "value"})
	bindings[len(bindings)-1].Contract.NativeArgumentOrder = []int{3, 0, 1, 2}
	for _, item := range []struct {
		name, symbol string
		typ          kir.Type
	}{{"Reset", "reset", kir.TypeVoid}, {"Calls", "calls", kir.TypeU64}, {"Next", "next", kir.TypeU64}} {
		add(item.name, item.symbol, "", item.typ, nil, nil)
	}
	return bindings
}

func inoutSpanImports() string {
	var names []string
	for _, binding := range inoutSpanBindings() {
		names = append(names, binding.Name)
	}
	return `import cpp {` + strings.Join(names, ",") + `} from "output";`
}
