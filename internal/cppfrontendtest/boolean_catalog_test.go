package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func booleanBindings() []outBinding {
	var bindings []outBinding
	add := func(name, symbol, mode string, value, status kir.Type, params []kir.Value, passing []string) {
		result := value
		if status != kir.TypeVoid {
			result = outStatusType(status, value)
		}
		bindings = append(bindings, outBinding{Name: name, Parameters: params, Result: result, Contract: kir.ForeignCPP{Header: "boolean_api.hpp", Symbol: symbol, LanguageLinkage: "cpp", Effects: "stateful", NoThrow: true, NoEscape: mode != "", ResultPassing: mode, ParameterPassing: passing, Safety: "trusted", TrustReason: "Synchronous fixture accesses only initialized call-scoped values within declared capacity, retains no arguments and preserves the raw Boolean or integer status."}})
	}
	params := func(value, leaf, status kir.Type) []kir.Value {
		p := []kir.Value{{Name: "input", Type: value}, {Name: "replacement", Type: leaf}}
		if status != kir.TypeVoid {
			p = append(p, kir.Value{Name: "code", Type: status})
		}
		return append(p, kir.Value{Name: "mode", Type: kir.TypeI32})
	}
	passing := func(leaf, status kir.Type) []string {
		second := "const-ref"
		if leaf == kir.TypeString {
			second = "string-const-ref"
		} else if strings.HasPrefix(string(leaf), "array:") {
			second = "array-const-ref"
		}
		p := []string{"value", second}
		if status != kir.TypeVoid {
			p = append(p, "value")
		}
		return append(p, "value")
	}
	integers := []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64}
	for _, shape := range inoutStatusShapes {
		for _, status := range []kir.Type{kir.TypeVoid, kir.TypeI32, kir.TypeBool} {
			value := kir.TypeBool
			if shape.array {
				value = kir.ArrayType(3, kir.TypeBool)
			}
			name, symbol, mode := shape.prefix, "inout_status::"+shape.symbol, shape.mode
			if status == kir.TypeVoid {
				name += "Plain"
				symbol = "boolean_api::" + shape.symbol + "_plain"
				mode = strings.TrimSuffix(mode, "-status")
			} else if status == kir.TypeI32 {
				name += "Integer"
			} else {
				name += "Bool"
			}
			add(name, symbol, mode, value, status, params(value, kir.TypeBool, status), passing(kir.TypeBool, status))
		}
		for _, leaf := range integers {
			value := leaf
			if shape.array {
				value = kir.ArrayType(3, leaf)
			}
			add(shape.prefix+string(leaf), "inout_status::"+shape.symbol, shape.mode, value, kir.TypeBool, params(value, leaf, kir.TypeBool), passing(leaf, kir.TypeBool))
		}
		if shape.array {
			for _, n := range []uint64{0, 4095} {
				value := kir.ArrayType(n, kir.TypeBool)
				add(fmt.Sprintf("%sSize%d", shape.prefix, n), "inout_status::"+shape.symbol, shape.mode, value, kir.TypeBool, params(value, kir.TypeBool, kir.TypeBool), passing(kir.TypeBool, kir.TypeBool))
			}
			value := kir.ArrayType(4096, kir.TypeBool)
			add(shape.prefix+"Max", "boolean_api::"+shape.symbol+"_plain", strings.TrimSuffix(shape.mode, "-status"), value, kir.TypeVoid, params(value, kir.TypeBool, kir.TypeVoid), passing(kir.TypeBool, kir.TypeVoid))
		}
		if shape.prefix == "R" {
			add("Word", "inout_status::reference", shape.mode, kir.TypeString, kir.TypeBool, params(kir.TypeString, kir.TypeString, kir.TypeBool), passing(kir.TypeString, kir.TypeBool))
		}
		if shape.prefix == "A" || shape.prefix == "D" || shape.prefix == "F" {
			value := kir.ArrayType(3, kir.TypeString)
			add(shape.prefix+"Words", "inout_status::"+shape.symbol, shape.mode, value, kir.TypeBool, params(value, kir.TypeString, kir.TypeBool), passing(kir.TypeString, kir.TypeBool))
			if shape.prefix != "A" {
				leaf := kir.ArrayType(2, kir.TypeString)
				value := kir.ArrayType(3, leaf)
				add(shape.prefix+"Rows", "inout_status::"+shape.symbol, shape.mode, value, kir.TypeBool, params(value, leaf, kir.TypeBool), passing(leaf, kir.TypeBool))
			}
		}
	}
	for _, base := range []string{"out-value", "out-buffer"} {
		prefix, symbol := "V", "output"
		if base == "out-buffer" {
			prefix, symbol = "O", "output_buffer"
		}
		for _, leaf := range append(append([]kir.Type{}, integers...), kir.TypeBool) {
			value := leaf
			if base == "out-buffer" {
				value = kir.ArrayType(3, leaf)
			}
			add(prefix+string(leaf), "boolean_api::"+symbol, base+"-status", value, kir.TypeBool, []kir.Value{{Name: "replacement", Type: leaf}, {Name: "code", Type: kir.TypeBool}, {Name: "mode", Type: kir.TypeI32}}, nil)
		}
		value := kir.TypeBool
		if base == "out-buffer" {
			value = kir.ArrayType(3, kir.TypeBool)
		}
		add(prefix+"Plain", "boolean_api::"+symbol+"_plain", base, value, kir.TypeVoid, []kir.Value{{Name: "replacement", Type: kir.TypeBool}, {Name: "mode", Type: kir.TypeI32}}, nil)
		add(prefix+"Integer", "boolean_api::"+symbol, base+"-status", value, kir.TypeI32, []kir.Value{{Name: "replacement", Type: kir.TypeBool}, {Name: "code", Type: kir.TypeI32}, {Name: "mode", Type: kir.TypeI32}}, nil)
		if base == "out-buffer" {
			for _, n := range []uint64{0, 4095} {
				add(fmt.Sprintf("OSize%d", n), "boolean_api::output_buffer", base+"-status", kir.ArrayType(n, kir.TypeBool), kir.TypeBool, []kir.Value{{Name: "replacement", Type: kir.TypeBool}, {Name: "code", Type: kir.TypeBool}, {Name: "mode", Type: kir.TypeI32}}, nil)
			}
			add("OMax", "boolean_api::output_buffer_plain", base, kir.ArrayType(4096, kir.TypeBool), kir.TypeVoid, []kir.Value{{Name: "replacement", Type: kir.TypeBool}, {Name: "mode", Type: kir.TypeI32}}, nil)
		}
	}
	fields := kir.RecordType([]kir.RecordField{{Name: "mask", Type: kir.ArrayType(3, kir.TypeBool)}, {Name: "ready", Type: kir.TypeBool}, {Name: "tag", Type: kir.TypeU8}})
	for _, status := range []kir.Type{kir.TypeVoid, kir.TypeBool} {
		name, symbol, mode, p := "Fields", "fields", "out-fields", []kir.Value{{Name: "input", Type: kir.TypeBool}}
		if status == kir.TypeBool {
			name += "Status"
			symbol += "_status"
			mode += "-status"
			p = append(p, kir.Value{Name: "code", Type: kir.TypeBool})
		}
		p = append(p, kir.Value{Name: "mode", Type: kir.TypeI32})
		add(name, "boolean_api::"+symbol, mode, fields, status, p, nil)
		bindings[len(bindings)-1].Contract.OutputFields = []string{"ready", "tag", "mask"}
		bindings[len(bindings)-1].Contract.OutputPassing = []string{"reference", "pointer", "buffer"}
		if status == kir.TypeVoid {
			bindings[len(bindings)-1].Contract.NativeArgumentOrder = []int{0, 1, 4, 5, 2, 3}
		} else {
			bindings[len(bindings)-1].Contract.NativeArgumentOrder = []int{0, 1, 2, 5, 6, 3, 4}
		}
	}
	value := kir.ArrayType(3, kir.TypeBool)
	add("Ordered", "boolean_api::ordered", "inout-span-fixed-status", value, kir.TypeBool, []kir.Value{{Name: "input", Type: value}, {Name: "original", Type: value}, {Name: "code", Type: kir.TypeBool}}, []string{"value", "const-buffer", "value"})
	bindings[len(bindings)-1].Contract.NativeArgumentOrder = []int{3, 0, 1, 2}
	for _, item := range []struct {
		name, symbol string
		typ          kir.Type
	}{{"Reset", "reset", kir.TypeVoid}, {"Calls", "calls", kir.TypeU64}, {"Next", "next", kir.TypeU64}} {
		add(item.name, "inout_status::"+item.symbol, "", item.typ, kir.TypeVoid, nil, nil)
	}
	return bindings
}

func booleanImports() string {
	var names []string
	for _, f := range booleanBindings() {
		names = append(names, f.Name)
	}
	return `import cpp {` + strings.Join(names, ",") + `} from "output";`
}
