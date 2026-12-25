package kir

import (
	"fmt"
	"strconv"
	"strings"
)

func tupleTransformOperation(op string) bool {
	return op == "tuple-slice" || op == "tuple-reversed" || op == "tuple-with"
}

func tupleTransformBound(e Expression, length int, inclusive bool) (int, bool) {
	if e.Op != "constant" || e.Type != TypeI64 {
		return 0, false
	}
	n, err := strconv.ParseUint(e.Value, 10, 64)
	return int(n), err == nil && n <= uint64(length) && (inclusive || n < uint64(length))
}

func validateTupleTransform(f Function, e Expression) error {
	arity := 1
	if e.Op != "tuple-reversed" {
		arity = 3
	}
	if !tupleTransformOperation(e.Op) || len(e.Arguments) != arity || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("tuple transform has invalid operands or metadata")
	}
	source := e.Arguments[0].Type
	if _, ok := RecordInfo(source); !ok {
		return fmt.Errorf("tuple transform requires a positional tuple")
	}
	elements, ok := tupleSegmentTypes(source)
	if !ok || !genericCopyValueType(f, source) {
		return fmt.Errorf("tuple transform requires bounded copyable tuple fields")
	}
	start, end := 0, len(elements)
	var result []Type
	switch e.Op {
	case "tuple-slice":
		var first, last bool
		start, first = tupleTransformBound(e.Arguments[1], len(elements), true)
		end, last = tupleTransformBound(e.Arguments[2], len(elements), true)
		if !first || !last || start > end {
			return fmt.Errorf("tuple slice requires normalized constant bounds")
		}
		result = elements[start:end]
	case "tuple-reversed":
		for i := len(elements) - 1; i >= 0; i-- {
			result = append(result, elements[i])
		}
	case "tuple-with":
		position, valid := tupleTransformBound(e.Arguments[1], len(elements), false)
		if !valid || e.Arguments[2].Type != elements[position] {
			return fmt.Errorf("tuple replacement requires a valid position and matching field type")
		}
		result = elements
	}
	var fields []RecordField
	for i, typ := range result {
		fields = append(fields, RecordField{fmt.Sprintf("item_%02d", i), typ})
	}
	if !matchesRecordLayout(e.Type, fields) {
		return fmt.Errorf("tuple transform result fields do not match")
	}
	return nil
}

func emitCPPTupleTransform(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { [[maybe_unused]] auto kir_tuple = %s; ", cppType(e.Type), args[0])
	elements, _ := tupleSegmentTypes(e.Arguments[0].Type)
	if e.Op == "tuple-with" {
		position, _ := tupleTransformBound(e.Arguments[1], len(elements), false)
		fmt.Fprintf(&out, "auto kir_tuple_value = %s; kir_tuple.%s = std::move(kir_tuple_value); return kir_tuple; }())", args[2], recordSlot(position))
		return out.String()
	}
	start, end := 0, len(elements)
	if e.Op == "tuple-slice" {
		start, _ = tupleTransformBound(e.Arguments[1], len(elements), true)
		end, _ = tupleTransformBound(e.Arguments[2], len(elements), true)
	}
	var values []string
	for i := start; i < end; i++ {
		index := i
		if e.Op == "tuple-reversed" {
			index = len(elements) - 1 - i
		}
		values = append(values, "std::move(kir_tuple."+recordSlot(index)+")")
	}
	fmt.Fprintf(&out, "return %s{%s}; }())", cppType(e.Type), strings.Join(values, ", "))
	return out.String()
}
