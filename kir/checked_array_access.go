package kir

import (
	"fmt"
	"strings"
)

func checkedFixedArrayOperation(op string) bool { return op == "array-read" || op == "array-write" }

func validateCheckedArrayAccess(function Function, e Expression) error {
	write := e.Op == "array-write"
	count := 2
	if write {
		count = 3
	}
	if !checkedFixedArrayOperation(e.Op) || len(e.Arguments) != count || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("checked fixed access requires operands without unrelated metadata")
	}
	n, element, ok := ArrayInfo(e.Arguments[0].Type)
	if !ok || n > 4096 || !genericCopyValueType(function, element) || !satisfiesIntegerConstraint(function, e.Arguments[1].Type, "integer") {
		return fmt.Errorf("checked fixed access requires bounded copyable elements and a fixed-width integer index")
	}
	result := element
	if write {
		result = e.Arguments[0].Type
		if e.Arguments[2].Type != element {
			return fmt.Errorf("checked fixed replacement must match the element type")
		}
	}
	if e.Type != dynamicArrayResult(result) {
		return fmt.Errorf("checked fixed access result must contain boolean ok and matching value")
	}
	return nil
}

func emitCPPCheckedArrayAccess(e Expression, args []string) string {
	write := e.Op == "array-write"
	n, _, _ := ArrayInfo(e.Arguments[0].Type)
	binding := cppArrayReadBinding(e, 0)
	if write {
		binding = "auto"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "([&]() noexcept -> %s { %s kir_checked_array = %s; const auto kir_checked_index = %s; (void)kir_checked_array; (void)kir_checked_index; ", cppType(e.Type), binding, args[0], args[1])
	if write {
		fmt.Fprintf(&b, "auto kir_checked_replacement = %s; (void)kir_checked_replacement; ", args[2])
	}
	// The result record initializes every field. Its default constructor
	// avoids a second aggregate empty-list expansion for nested arrays.
	fmt.Fprintf(&b, "%s kir_checked_result; ", cppType(e.Type))
	if n != 0 {
		b.WriteString("kir_checked_result.F0 = kir_array_in_range(kir_checked_array, kir_checked_index); ")
		if write {
			b.WriteString("if (kir_checked_result.F0) kir_checked_array[static_cast<std::size_t>(kir_checked_index)] = std::move(kir_checked_replacement); ")
		} else {
			b.WriteString("if (kir_checked_result.F0) kir_checked_result.F1 = kir_checked_array[static_cast<std::size_t>(kir_checked_index)]; ")
		}
	}
	if write {
		b.WriteString("kir_checked_result.F1 = std::move(kir_checked_array); ")
	}
	b.WriteString("return kir_checked_result; }())")
	return b.String()
}
