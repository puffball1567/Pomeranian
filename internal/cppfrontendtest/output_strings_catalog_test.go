package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func outputStringValue(n uint64) kir.Type {
	return kir.RecordType([]kir.RecordField{{Name: "text", Type: kir.TypeString}, {Name: "copy", Type: kir.TypeString}, {Name: "written", Type: kir.TypeU32}, {Name: "ready", Type: kir.TypeBool}, {Name: "flags", Type: kir.ArrayType(n, kir.TypeBool)}})
}

func outputStringBindings() []outBinding {
	var result []outBinding
	for _, status := range []kir.Type{kir.TypeVoid, kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
		for _, n := range []uint64{0, 3, 4091} {
			name := "Read" + string(status) + fmt.Sprint(n)
			mode, symbol, value := "out-fields", "out_string::fill", outputStringValue(n)
			params := []kir.Value{{Name: "input", Type: kir.TypeString}}
			passing := []string{"string-const-ref"}
			order := []int{2, 0, 6, 7, 3, 4, 5, 1}
			if status != kir.TypeVoid {
				mode, symbol = "out-fields-status", "out_string::read"
				value = outStatusType(status, value)
				params = append(params, kir.Value{Name: "code", Type: status})
				passing = append(passing, "value")
				order = []int{3, 0, 7, 8, 4, 5, 6, 1, 2}
			}
			params = append(params, kir.Value{Name: "mode", Type: kir.TypeI32})
			passing = append(passing, "value")
			result = append(result, outBinding{Name: name, Parameters: params, Result: value, Contract: kir.ForeignCPP{Header: "out_string.hpp", Symbol: symbol, LanguageLinkage: "cpp", ResultPassing: mode, ParameterPassing: passing, OutputFields: []string{"text", "copy", "written", "ready", "flags"}, OutputPassing: []string{"reference", "reference", "pointer", "reference", "buffer"}, NativeArgumentOrder: order, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Synchronous writes to independent initialized owning strings and bounded scalar/buffer outputs; no retention, release or nonlocal exit."}})
		}
	}
	for _, item := range []struct {
		name string
		typ  kir.Type
	}{{"Reset", kir.TypeVoid}, {"Calls", kir.TypeU64}, {"Next", kir.TypeU64}} {
		result = append(result, outBinding{Name: item.name, Result: item.typ, Contract: kir.ForeignCPP{Header: "out_string.hpp", Symbol: "out_string::" + strings.ToLower(item.name), LanguageLinkage: "cpp", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Fixture counter operation with no pointer or resource transfer."}})
	}
	return result
}

func outputStringImports() string {
	var names []string
	for _, binding := range outputStringBindings() {
		names = append(names, binding.Name)
	}
	return `import cpp {` + strings.Join(names, ",") + `} from "output";`
}
