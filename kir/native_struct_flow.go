package kir

import (
	"fmt"
	"maps"
)

func nativeStructValueType(t Type) bool {
	return isNativeStruct(t) || nativeStructArrayValue(t)
}

func validateNativeStructValues(m Module) error {
	if !moduleUsesType(m, isNativeStruct) {
		return nil
	}
	for _, f := range m.Functions {
		if err := checkNativeStructSignature(f, f.Result); err != nil {
			return err
		}
		locals := make(map[string]bool)
		for _, parameter := range f.Parameters {
			if err := checkNativeStructSignature(f, parameter.Type); err != nil {
				return err
			}
			if nativeStructValueType(parameter.Type) {
				if parameter.Ownership != OwnershipAuto && parameter.Ownership != OwnershipValue {
					return fmt.Errorf("KIR function %s: native struct parameters cannot transfer ownership", f.Name)
				}
				locals[parameter.Name] = parameter.cppConstAlias()
			}
		}
		if err := checkNativeStructBlock(f.Body, locals); err != nil {
			return fmt.Errorf("KIR function %s: %w", f.Name, err)
		}
	}
	return nil
}

func checkNativeStructSignature(f Function, t Type) error {
	if !typeUses(t, isNativeStruct) {
		return nil
	}
	if f.ExportC {
		// Library C exports pass a C ABI struct by value; the validator checks
		// the module mode and the member layout with the other signature rules.
		if f.ForeignCPP == nil && len(f.TypeParameters) == 0 && cABIStruct(t) {
			return nil
		}
		return fmt.Errorf("KIR function %s: native struct signatures in the C ABI require a by-value C ABI struct", f.Name)
	}
	// A generated C adapter passes and returns a declared C struct by value.
	if isNativeCStruct(t) && f.ForeignCPP != nil && f.ForeignCPP.ObjectOperation == CFunctionOperation {
		return nil
	}
	if !nativeStructValueType(t) || f.ForeignCPP != nil || len(f.TypeParameters) != 0 {
		return fmt.Errorf("KIR function %s: native struct signatures require a direct internal function", f.Name)
	}
	return nil
}

func checkNativeStructBlock(body []Statement, locals map[string]bool) error {
	for _, s := range body {
		if err := checkNativeStructStatement(s, locals); err != nil {
			return err
		}
		for _, branch := range statementBodies(s) {
			if len(branch) != 0 {
				if err := checkNativeStructBlock(branch, maps.Clone(locals)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func checkNativeStructStatement(s Statement, locals map[string]bool) error {
	if typeUses(s.Type, isNativeStruct) {
		if !nativeStructValueType(s.Type) || (s.Op != "declare" && s.Op != "assign" && s.Op != "array-set") || s.Value == nil {
			return fmt.Errorf("native struct requires an initialized local declaration or assignment")
		}
		if s.Op != "declare" {
			if readOnly, ok := locals[s.Name]; !ok || readOnly {
				return fmt.Errorf("native struct assignment requires a mutable local")
			}
		}
		if err := checkNativeStructUse(*s.Value, locals); err != nil {
			return err
		}
		for _, index := range arrayWriteIndices(s) {
			if err := checkNativeStructUse(index, locals); err != nil {
				return err
			}
		}
		if s.Op == "declare" {
			locals[s.Name] = s.ReadOnly
		}
		return nil
	}
	if s.Op == "discard" && s.Value != nil && nativeStructWrite(s.Value.Op) {
		receiver := s.Value.Arguments[0]
		root, lvalue := nativeStructLValue(receiver)
		if readOnly, ok := locals[root]; !lvalue || !ok || readOnly {
			return fmt.Errorf("native struct member assignment requires a mutable local")
		}
		for _, argument := range s.Value.Arguments {
			if err := checkNativeStructUse(argument, locals); err != nil {
				return err
			}
		}
		return nil
	}
	for _, value := range []*Expression{s.Value, s.Condition} {
		if value != nil {
			if err := checkNativeStructUse(*value, locals); err != nil {
				return err
			}
		}
	}
	for _, index := range statementIndices(s) {
		if err := checkNativeStructUse(index, locals); err != nil {
			return err
		}
	}
	for _, branch := range s.Cases {
		for _, value := range branch.Values {
			if err := checkNativeStructUse(value, locals); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkNativeStructUse(e Expression, locals map[string]bool) error {
	if nativeStructWrite(e.Op) {
		return fmt.Errorf("native struct member writes require a direct mutable binding")
	}
	if e.Op != "native-struct-array-init" && typeUses(e.Type, isNativeStruct) {
		if !nativeStructValueType(e.Type) {
			return fmt.Errorf("native structs require direct value types")
		}
		switch e.Op {
		case "variable":
			if _, ok := locals[e.Name]; !ok {
				return fmt.Errorf("native struct value requires an initialized binding")
			}
			return nil
		case "native-struct-new", "native-struct-read", "native-struct-array-read", "native-struct-array-ref", "array-new", "array-index", "select", "call", "bit-cast":
		default:
			return fmt.Errorf("native struct value requires an initializer, binding, member or direct call")
		}
	}
	if e.Op != "layout-size" && e.Op != "layout-align" && e.Op != "layout-offset" {
		for _, t := range e.TypeArguments {
			if typeUses(t, isNativeStruct) {
				return fmt.Errorf("native struct type arguments require a layout query")
			}
		}
	}
	for _, argument := range e.Arguments {
		if err := checkNativeStructUse(argument, locals); err != nil {
			return err
		}
	}
	return nil
}
