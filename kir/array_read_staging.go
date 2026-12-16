package kir

import (
	"fmt"
	"strings"
)

// Borrow only paths whose generated C++ remains an lvalue for the whole
// operation. Checked index/read expressions and call results are values;
// treating them as record roots could leave references into temporaries.
func cppStableValueOperand(e Expression) bool {
	switch e.Op {
	case "variable":
		return true
	case "record-field":
		return len(e.Arguments) == 1 && isRecord(e.Arguments[0].Type) && !isOwnedRecord(e.Arguments[0].Type) && cppStableValueOperand(e.Arguments[0])
	}
	return false
}

// Value-only transformations never mutate a source. A later call or unknown
// operation still requires the earlier value to be snapshotted before it runs;
// effect declarations do not prove the absence of aliases or mutation.
func cppCanBorrowArrayInput(e Expression, index int) bool {
	if !cppStableValueOperand(e.Arguments[index]) {
		return false
	}
	for _, later := range e.Arguments[index+1:] {
		if !cppReadOnlyOperand(later) {
			return false
		}
	}
	return true
}

func cppArrayReadBinding(e Expression, index int) string {
	if cppCanBorrowArrayInput(e, index) {
		return "const auto&"
	}
	return "const auto"
}

// A staged value has private storage and can donate elements to the result.
func stageCPPValueInput(out *strings.Builder, e Expression, index int, name, value string) bool {
	borrow := cppCanBorrowArrayInput(e, index)
	binding := "auto"
	if borrow {
		binding = "const auto&"
	}
	fmt.Fprintf(out, "%s %s = %s; ", binding, name, value)
	return borrow
}

func cppMovePrivateValue(value string, borrowed bool) string {
	if borrowed {
		return value
	}
	return "std::move(" + value + ")"
}

// Fixed arrays of strings use the move assignment of std::array and std::string.
func fixedStringValue(typ Type) bool {
	for typ != TypeString {
		_, element, ok := ArrayInfo(typ)
		if !ok {
			return false
		}
		typ = element
	}
	return true
}

func stageCPPFlatInput(out *strings.Builder, e Expression, input string, element Type) bool {
	if fixedStringValue(element) {
		return !stageCPPValueInput(out, e, 0, "kir_flat_input", input)
	}
	fmt.Fprintf(out, "%s kir_flat_input = %s; ", cppArrayReadBinding(e, 0), input)
	return false
}

// Builders consume validated constant bounds; concat and flatten stage their
// actual runtime operands themselves. A second generic wrapper would copy
// these values again and can leave unused bound temporaries.
func cppArrayReadStagesOperands(op string) bool {
	switch op {
	case "sequence-keys", "sequence-values", "sequence-entries", "sequence-at", "sequence-read", "sequence-at-or", "sequence-read-or", "sequence-with", "sequence-write", "array-flat", "array-concat", "array-repeat", "array-slice", "array-read", "array-write":
		return true
	}
	return false
}
