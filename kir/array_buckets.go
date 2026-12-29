package kir

import (
	"fmt"
	"strings"
)

func arrayBucketOperation(op string) bool {
	return op == "array-partition" || op == "array-groupBy" || op == "array-distinctBy"
}

func validateArrayBucketResult(function Function, e Expression, element, callbackResult Type) error {
	array := DynamicArrayType(element)
	if !genericCopyValueType(function, element) || !isDynamicArray(array) {
		return fmt.Errorf("array bucketing requires provably copyable value elements")
	}
	if e.Op == "array-groupBy" {
		key, value, ok := MapInfo(e.Type)
		_, symbolic := parameterTypeName(callbackResult)
		if !ok || key != callbackResult || value != array || symbolic && !satisfiesIntegerConstraint(function, key, "integer") {
			return fmt.Errorf("groupBy requires a valid Map key callback and the matching Map of Arrays")
		}
		return nil
	}
	if e.Op == "array-distinctBy" {
		if !arraySetKeyType(function, callbackResult) || e.Type != array {
			return fmt.Errorf("distinctBy requires a valid Map key callback and the matching owning array")
		}
		return nil
	}
	if callbackResult != TypeBool || !matchesRecordLayout(e.Type, []RecordField{{"accepted", array}, {"rejected", array}}) {
		return fmt.Errorf("partition requires a boolean callback and accepted/rejected Arrays")
	}
	return nil
}

func emitCPPArrayBuckets(e Expression, args []string, callbackArity ...int) string {
	var out strings.Builder
	const arity = 2
	captures := len(args) - arity
	indexed := arrayCallbackParameterCount(e, callbackArity) == captures+2
	element, dynamic := DynamicArrayInfo(e.Arguments[0].Type)
	if !dynamic {
		_, element, _ = ArrayInfo(e.Arguments[0].Type)
	}
	result := cppType(e.Type)
	// Use a private mutable snapshot. A computed input can transfer its buffer,
	// and the original elements can move from the snapshot into their buckets.
	fmt.Fprintf(&out, "([&]() noexcept -> %s { auto kir_bucket_input = %s; const auto kir_bucket_callback = %s; ", result, args[0], args[1])
	var callArgs []string
	for i, capture := range args[arity:] {
		name := fmt.Sprintf("kir_bucket_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		callArgs = append(callArgs, name)
	}
	callArgs = append(callArgs, "kir_bucket_value")
	fmt.Fprintf(&out, "%s kir_bucket_result{}; ", result)
	_, key, _ := FunctionInfo(e.Arguments[1].Type)
	if e.Op == "array-distinctBy" {
		fmt.Fprintf(&out, "std::unordered_set<%s> kir_bucket_seen; ", cppArraySetKeyType(key))
	}
	if indexed {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_bucket_index)")
		out.WriteString("std::size_t kir_bucket_index = 0; ")
	}
	out.WriteString("for (auto kir_bucket_item = kir_bucket_input.begin(); kir_bucket_item != kir_bucket_input.end(); ++kir_bucket_item")
	if indexed {
		out.WriteString(", ++kir_bucket_index")
	}
	// This converts vector<bool>'s proxy into an ordinary bool before calling.
	fmt.Fprintf(&out, ") { %s kir_bucket_value = std::move(*kir_bucket_item); ", cppType(element))
	call := "kir_bucket_callback(" + strings.Join(callArgs, ", ") + ")"
	target := "kir_bucket_target"
	switch e.Op {
	case "array-groupBy":
		fmt.Fprintf(&out, "auto& kir_bucket_target = kir_bucket_result.try_emplace(%s).first->second; ", call)
	case "array-distinctBy":
		fmt.Fprintf(&out, "if (kir_bucket_seen.insert(%s).second) ", cppArraySetKey(key, call))
		target = "kir_bucket_result"
	default:
		fmt.Fprintf(&out, "auto& kir_bucket_target = %s ? kir_bucket_result.F0 : kir_bucket_result.F1; ", call)
	}
	fmt.Fprintf(&out, "%s.push_back(std::move(kir_bucket_value)); } return kir_bucket_result; }())", target)
	return out.String()
}
