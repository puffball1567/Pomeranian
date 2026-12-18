package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

type inoutStatusShape struct {
	prefix, mode, symbol string
	array                bool
}

var inoutStatusShapes = []inoutStatusShape{
	{"P", "inout-value-status", "pointer", false},
	{"B", "inout-buffer-status", "buffer", true},
	{"U", "inout-buffer-uncounted-status", "uncounted", true},
	{"R", "inout-ref-status", "reference", false},
	{"A", "inout-array-ref-status", "array", true},
	{"D", "inout-span-status", "span", true},
	{"F", "inout-span-fixed-status", "span", true},
}

func inoutStatusBindings() []outBinding {
	var bindings []outBinding
	add := func(name, symbol, mode string, value, status kir.Type, params []kir.Value, passing []string, linkage string) {
		header := "inout_status.hpp"
		if linkage == "c" {
			header = "inout_status.h"
		} else {
			symbol = "inout_status::" + symbol
		}
		bindings = append(bindings, outBinding{Name: name, Parameters: params, Result: outStatusType(status, value), Contract: kir.ForeignCPP{Header: header, Symbol: symbol, LanguageLinkage: linkage, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Synchronous fixture retains and releases no argument, writes within initialized snapshot capacity and returns an uninterpreted integer code.", ResultPassing: mode, ParameterPassing: passing}})
	}
	params := func(value, leaf, status kir.Type) []kir.Value {
		return []kir.Value{{Name: "input", Type: value}, {Name: "replacement", Type: leaf}, {Name: "code", Type: status}, {Name: "mode", Type: kir.TypeI32}}
	}
	passing := func(leaf kir.Type) []string {
		second := "const-ref"
		if leaf == kir.TypeString {
			second = "string-const-ref"
		} else if strings.HasPrefix(string(leaf), "array:") {
			second = "array-const-ref"
		}
		return []string{"value", second, "value", "value"}
	}
	integers := []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64}
	for _, shape := range inoutStatusShapes {
		for _, leaf := range integers {
			value := leaf
			if shape.array {
				value = kir.ArrayType(3, leaf)
			}
			add(shape.prefix+string(leaf), shape.symbol, shape.mode, value, kir.TypeI32, params(value, leaf, kir.TypeI32), passing(leaf), "cpp")
			if shape.prefix == "P" || shape.prefix == "B" || shape.prefix == "U" {
				symbol := "c_update_" + string(leaf)
				if shape.prefix == "B" {
					symbol = "c_update_buffer_" + string(leaf)
				} else if shape.prefix == "U" {
					symbol = "c_update_uncounted_" + string(leaf)
				}
				add("c"+shape.prefix+string(leaf), symbol, shape.mode, value, kir.TypeI32, params(value, leaf, kir.TypeI32), nil, "c")
			}
		}
		if shape.array {
			for _, n := range []uint64{0, 4095} {
				value := kir.ArrayType(n, kir.TypeU8)
				add(fmt.Sprintf("%sSize%d", shape.prefix, n), shape.symbol, shape.mode, value, kir.TypeI32, params(value, kir.TypeU8, kir.TypeI32), passing(kir.TypeU8), "cpp")
			}
		}
		if shape.prefix == "R" {
			add("RWord", shape.symbol, shape.mode, kir.TypeString, kir.TypeI32, params(kir.TypeString, kir.TypeString, kir.TypeI32), passing(kir.TypeString), "cpp")
		}
		if shape.prefix == "A" || shape.prefix == "D" || shape.prefix == "F" {
			leaves := []kir.Type{kir.TypeString}
			if shape.prefix != "A" {
				leaves = append(leaves, kir.TypeBool, kir.ArrayType(2, kir.TypeString))
			}
			for i, leaf := range leaves {
				value := kir.ArrayType(3, leaf)
				add(fmt.Sprintf("%sOwned%d", shape.prefix, i), shape.symbol, shape.mode, value, kir.TypeI32, params(value, leaf, kir.TypeI32), passing(leaf), "cpp")
			}
		}
	}
	for _, status := range integers {
		add("Code"+string(status), "pointer", "inout-value-status", kir.TypeU8, status, params(kir.TypeU8, kir.TypeU8, status), passing(kir.TypeU8), "cpp")
		add("cCode"+string(status), "c_update_code_"+string(status), "inout-value-status", kir.TypeU8, status, params(kir.TypeU8, kir.TypeU8, status), nil, "c")
	}
	value := kir.ArrayType(3, kir.TypeU8)
	add("Ordered", "ordered", "inout-span-fixed-status", value, kir.TypeU64, []kir.Value{{Name: "input", Type: value}, {Name: "original", Type: value}, {Name: "code", Type: kir.TypeU64}}, []string{"value", "const-buffer", "value"}, "cpp")
	bindings[len(bindings)-1].Contract.NativeArgumentOrder = []int{3, 0, 1, 2}
	for _, item := range []struct {
		name, symbol string
		typ          kir.Type
	}{{"Reset", "reset", kir.TypeVoid}, {"Calls", "calls", kir.TypeU64}, {"Next", "next", kir.TypeU64}} {
		bindings = append(bindings, outBinding{Name: item.name, Result: item.typ, Contract: kir.ForeignCPP{Header: "inout_status.hpp", Symbol: "inout_status::" + item.symbol, LanguageLinkage: "cpp", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous counter operation."}})
	}
	return bindings
}

func inoutStatusImports() string {
	var names []string
	for _, f := range inoutStatusBindings() {
		names = append(names, f.Name)
	}
	return `import cpp {` + strings.Join(names, ",") + `} from "output";`
}
