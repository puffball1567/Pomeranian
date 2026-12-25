package kir

import (
	"fmt"
	"strings"
)

// Tuple segments have a bounded, statically known arity. Ordinary records
// cannot masquerade as positional tuples, and dynamic arrays have no such arity.
func tupleSegmentTypes(typ Type) ([]Type, bool) {
	if fields, ok := RecordInfo(typ); ok {
		if len(fields) > 64 {
			return nil, false
		}
		result := make([]Type, len(fields))
		for i, field := range fields {
			if field.Name != fmt.Sprintf("item_%02d", i) {
				return nil, false
			}
			result[i] = field.Type
		}
		return result, true
	}
	if count, element, ok := ArrayInfo(typ); ok && count <= 64 {
		result := make([]Type, count)
		for i := range result {
			result[i] = element
		}
		return result, true
	}
	return nil, false
}

func validateTupleConcat(function Function, e Expression) error {
	if len(e.Arguments) == 0 || len(e.Arguments) > 64 {
		return fmt.Errorf("tuple concat requires 1..64 segments")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("tuple concat carries unrelated metadata")
	}
	var fields []RecordField
	for _, arg := range e.Arguments {
		elements, ok := tupleSegmentTypes(arg.Type)
		if !ok || !genericCopyValueType(function, arg.Type) {
			return fmt.Errorf("tuple concat requires copyable tuples or fixed arrays")
		}
		if len(fields)+len(elements) > 64 {
			return fmt.Errorf("tuple concat exceeds 64 result fields")
		}
		for _, typ := range elements {
			fields = append(fields, RecordField{fmt.Sprintf("item_%02d", len(fields)), typ})
		}
	}
	if !matchesRecordLayout(e.Type, fields) {
		return fmt.Errorf("tuple concat result must match all segment positions")
	}
	return nil
}

func emitCPPTupleConcat(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	var values []string
	for i, arg := range e.Arguments {
		fmt.Fprintf(&out, "[[maybe_unused]] auto kir_tuple_%d = %s; ", i, args[i])
		elements, _ := tupleSegmentTypes(arg.Type)
		_, record := RecordInfo(arg.Type)
		for j := range elements {
			access := fmt.Sprintf("kir_tuple_%d[%d]", i, j)
			if record {
				access = fmt.Sprintf("kir_tuple_%d.%s", i, recordSlot(j))
			}
			values = append(values, "std::move("+access+")")
		}
	}
	fmt.Fprintf(&out, "return %s{%s}; }())", cppType(e.Type), strings.Join(values, ", "))
	return out.String()
}
