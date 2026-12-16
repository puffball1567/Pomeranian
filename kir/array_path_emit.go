package kir

import (
	"fmt"
	"strings"
)

// validateArrayIndex rejects negative and out-of-range constants before emission.
func directScalarSubscript(element Type, index Expression) bool {
	return index.Op == "constant" && (isInteger(element) || isFloating(element) || element == TypeBool)
}

// Staging evaluates each index once. Native struct paths also check each
// dimension before advancing to the next subscript.
func emitCPPArrayAddress(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool, padding string) (string, string, error) {
	var staging strings.Builder
	indices := arrayWriteIndices(s)
	target := bindings[s.Name]
	native := nativeStructArrayValue(s.Type)
	element := arrayWriteElement(s)
	for i, index := range indices {
		value, err := emitCPPExpressionWithEffects(index, bindings, functions, effects)
		if err != nil {
			return "", "", err
		}
		if directScalarSubscript(element, index) {
			target = "(" + target + ")[" + value + "]"
			continue
		}
		name := "kir_index"
		if len(indices) > 1 {
			name = fmt.Sprintf("kir_index%d", i)
		}
		fmt.Fprintf(&staging, "%s  auto %s = %s;\n", padding, name, value)
		target = "kir_array_at(" + target + ", " + name + ")"
		if native {
			element := fmt.Sprintf("kir_element%d", i)
			fmt.Fprintf(&staging, "%s  auto& %s = %s;\n", padding, element, target)
			target = element
		}
	}
	return staging.String(), target, nil
}

// Flatten contiguous nested reads and keep intermediate subarrays by reference.
// Native struct arrays check each dimension as the subscript is evaluated.
func emitCPPNestedArrayRead(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	var indices []Expression
	base := e
	if e.Op == "array-len" {
		base = e.Arguments[0]
	}
	for base.Op == "array-index" {
		indices = append(indices, base.Arguments[1])
		base = base.Arguments[0]
	}
	value, err := emitCPPExpressionWithEffects(base, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	// Plain indices cannot change the receiver or another index. Preserve
	// the value category and check each variable dimension once.
	if base.Op == "variable" && e.Op == "array-index" && cppScalarLocalValue(e.Type) && simpleArrayIndices(indices) {
		target := value
		for i := len(indices) - 1; i >= 0; i-- {
			index, err := emitCPPExpressionWithEffects(indices[i], bindings, functions, effects)
			if err != nil {
				return "", err
			}
			if indices[i].Op == "constant" {
				target = "(" + target + ")[" + index + "]"
			} else {
				target = "kir_array_at(" + target + ", " + index + ")"
			}
		}
		return "static_cast<" + cppType(e.Type) + ">(" + target + ")", nil
	}
	var body strings.Builder
	fmt.Fprintf(&body, "([&]() noexcept -> %s { auto&& kir_array = %s; ", cppType(e.Type), value)
	target := "kir_array"
	native := nativeStructArrayValue(base.Type)
	for i := len(indices) - 1; i >= 0; i-- {
		index, err := emitCPPExpressionWithEffects(indices[i], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("kir_index%d", len(indices)-1-i)
		fmt.Fprintf(&body, "auto %s = %s; ", name, index)
		target = "kir_array_at(" + target + ", " + name + ")"
		if native && i > 0 {
			element := fmt.Sprintf("kir_element%d", i)
			fmt.Fprintf(&body, "auto&& %s = %s; ", element, target)
			target = element
		}
	}
	if e.Op == "array-len" {
		// Evaluate the selected row and check every index, without materializing
		// an intermediate std::array or letting a C array decay to a pointer.
		length, _, _ := ArrayInfo(e.Arguments[0].Type)
		fmt.Fprintf(&body, "(void)(%s); return %d; }())", target, length)
	} else {
		body.WriteString("return " + target + "; }())")
	}
	return body.String(), nil
}

func simpleArrayIndices(indices []Expression) bool {
	for _, index := range indices {
		if index.Op != "constant" && index.Op != "variable" {
			return false
		}
	}
	return true
}
