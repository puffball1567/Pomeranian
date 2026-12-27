package kir

import (
	"fmt"
	"strings"
)

func emitGoValuePath(s Statement, bindings map[string]string, functions map[string]Function) (string, error) {
	target, typ := bindings[s.Name], s.Type
	for _, step := range s.Path {
		if step.Index != nil {
			index, err := emitGoExpression(*step.Index, bindings, functions)
			if err != nil {
				return "", err
			}
			target += "[" + index + "]"
		} else {
			slot, _, _ := RecordFieldInfo(typ, step.Field)
			target += "." + recordSlot(slot)
		}
		typ, _ = valueStepType(typ, step)
	}
	rhs, err := emitGoExpression(*s.Value, bindings, functions)
	if err != nil {
		return "", err
	}
	if s.Operator != "<<" && s.Operator != ">>" {
		rhs = goCoerce(typ, s.Value.Type, rhs)
	}
	op := "="
	if s.Op == "value-update" {
		op = s.Operator + "="
	}
	return target + " " + op + " " + rhs, nil
}

// Writes snapshot variable indices before the RHS can modify them. A simple
// read has no intervening evaluation and can use the named indices directly.
func emitCPPValueAddress(typ Type, target string, path []ValueStep, directRead bool, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, string, error) {
	var staging strings.Builder
	for i, step := range path {
		if step.Index != nil {
			index, err := emitCPPExpressionWithEffects(*step.Index, bindings, functions, effects)
			if err != nil {
				return "", "", err
			}
			if step.Index.Op == "constant" {
				target = "(" + target + ")[" + index + "]"
			} else {
				if !directRead {
					name := fmt.Sprintf("kir_selector%d", i)
					fmt.Fprintf(&staging, "auto %s = %s; ", name, index)
					index = name
				}
				target = "kir_array_at(" + target + ", " + index + ")"
			}
		} else {
			slot, _, _ := RecordFieldInfo(typ, step.Field)
			target = "(" + target + ")." + recordSlot(slot)
		}
		typ, _ = valueStepType(typ, step)
	}
	return staging.String(), target, nil
}

func emitCPPValueWrite(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	staging, target, err := emitCPPValueAddress(s.Type, bindings[s.Name], s.Path, false, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	rhs, err := emitCPPExpressionWithEffects(*s.Value, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	element, _ := valuePathElement(s.Type, s.Path)
	if s.Op == "value-set" && isOwnedRecord(s.Type) && (isOwnedScalar(element) || isOwnedArray(element)) {
		return emitCPPOwnedFieldReplacement(target, element, *s.Value, rhs), nil
	}
	if s.Op == "value-set" {
		return "{ " + staging + cppType(element) + " kir_rhs = " + cppCoerce(element, s.Value.Type, rhs) + "; " + target + " = kir_rhs; }", nil
	}
	if element == TypeString && s.Operator == "+" {
		return "{ " + staging + cppStringElementAppend(target, rhs, *s.Value) + " }", nil
	}
	updated, err := emitCPPStagedUpdate(element, s.Operator, *s.Value)
	if err != nil {
		return "", err
	}
	return "{ " + staging + "auto kir_rhs = " + rhs + "; auto& kir_current = " + target + "; " + updated + "; }", nil
}

func emitCPPMixedRead(e, base Expression, path []ValueStep, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	value, err := emitCPPExpressionWithEffects(base, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	direct := base.Op == "variable" && cppScalarLocalValue(e.Type) && simpleValuePath(path)
	root := "kir_base"
	if direct {
		root = value
	}
	staging, target, err := emitCPPValueAddress(base.Type, root, path, direct, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	if direct {
		return "static_cast<" + cppType(e.Type) + ">(" + target + ")", nil
	}
	// auto&& retains the original value or extends a returned temporary only
	// until the checked read completes. The lambda returns a value, never a ref.
	return "([&]() noexcept -> " + cppType(e.Type) + " { auto&& kir_base = " + value + "; " + staging + "return " + target + "; }())", nil
}

func simpleValuePath(path []ValueStep) bool {
	for _, step := range path {
		if step.Index != nil && step.Index.Op != "constant" && step.Index.Op != "variable" {
			return false
		}
	}
	return true
}
