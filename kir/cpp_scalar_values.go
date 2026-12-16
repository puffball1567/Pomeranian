package kir

import "fmt"

// A whole-value copy checks every field. Field access can instead borrow
// the enclosing object and copy just the selected value.
func cppScalarLocalValue(t Type) bool {
	if nativeAggregateScalar(t) {
		return true
	}
	if _, element, ok := ArrayInfo(t); ok {
		return cppScalarLocalValue(element)
	}
	fields, ok := RecordInfo(t)
	if !ok || len(fields) == 0 {
		return false
	}
	for _, field := range fields {
		if !cppScalarLocalValue(field.Type) {
			return false
		}
	}
	return true
}

// Assigning a field does not copy the rest of the enclosing record.
func cppScalarWriteTarget(s Statement) bool {
	if cppScalarLocalValue(s.Type) {
		return true
	}
	var target Type
	var ok bool
	switch s.Op {
	case "record-set":
		_, target, ok = recordPath(s.Type, s.Fields)
	case "value-set", "value-update":
		target, ok = valuePathElement(s.Type, s.Path)
	}
	return ok && cppScalarLocalValue(target)
}

func checkScalarInputs(s Statement, functions map[string]Function) error {
	valid := true
	visitStatementOperands(s, func(e Expression) {
		valid = valid && cppScalarInput(e, functions)
	})
	if !valid {
		return fmt.Errorf("new requires nonthrowing scalar operations until delete")
	}
	return nil
}

func cppScalarInput(e Expression, functions map[string]Function) bool {
	if !cppScalarLocalValue(e.Type) && e.Type != TypeConstInt && e.Type != TypeConstBool && e.Type != TypeVoid {
		return false
	}
	if isArray(e.Type) {
		// A scalar element type alone does not certify a callback.
		switch e.Op {
		case "variable", "record-field", "array-index", "array-new", "bytes-encode-le", "bytes-encode-be", "bit-cast", "select", "call":
		default:
			return false
		}
	}
	if e.Op == "call" {
		callee := functions[e.Target]
		if callee.Throws || callee.ForeignCPP != nil {
			return false
		}
	}
	args := e.Arguments
	if cppScalarBorrow(e) {
		// Skip only the validated named receivers. Indices and payloads still execute.
		args = args[1:]
		if ownedArrayTransfer(e.Op) {
			args = args[1:]
		}
		if ownedArrayInsert(e.Op) || e.Op == "dynamic-box-replace" {
			payload, ok := ownedArrayPayload(e.Arguments[0].Type)
			if !ok || len(args) == 0 || !cppScalarMoveSource(args[len(args)-1], OwnedScalarType(payload)) {
				return false
			}
			args = args[:len(args)-1]
		}
	}
	for _, arg := range args {
		if !cppScalarInput(arg, functions) {
			return false
		}
	}
	return true
}
