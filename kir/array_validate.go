package kir

import (
	"fmt"
	"math/big"
)

func validateArrayExpression(e Expression) error {
	switch e.Op {
	case "array-new":
		length, element, ok := ArrayInfo(e.Type)
		if !ok || uint64(len(e.Arguments)) != length {
			return fmt.Errorf("array-new requires exactly the declared number of elements")
		}
		for _, value := range e.Arguments {
			if err := validateArrayElement(element, value); err != nil {
				return err
			}
		}
	case "array-index":
		if len(e.Arguments) != 2 {
			return fmt.Errorf("array-index requires an array and index")
		}
		length, element, ok := ArrayInfo(e.Arguments[0].Type)
		if !ok || e.Type != element {
			return fmt.Errorf("array-index result must match its element type")
		}
		return validateArrayIndex(length, e.Arguments[1])
	case "array-len":
		if e.Type != TypeI64 || len(e.Arguments) != 1 || !isArray(e.Arguments[0].Type) {
			return fmt.Errorf("array-len requires one array and an i64 result")
		}
	}
	return nil
}

func validateArrayElement(element Type, value Expression) error {
	if !assignable(element, value.Type) {
		return fmt.Errorf("array element %s does not match %s", value.Type, element)
	}
	if value.Op == "constant" && isRuntimeInteger(element) {
		return validateIntegerConstant(element, value.Value)
	}
	return nil
}

func validateArrayIndex(length uint64, index Expression) error {
	if !isInteger(index.Type) {
		return fmt.Errorf("array index requires an integer")
	}
	if index.Op == "constant" {
		value, ok := new(big.Int).SetString(index.Value, 0)
		if !ok || !value.IsUint64() || value.Uint64() >= length {
			return fmt.Errorf("constant array index is out of bounds")
		}
	}
	return nil
}

func validateArraySet(f Function, s Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic) error {
	if !isArray(s.Type) || scope[s.Name] != s.Type || s.Value == nil || s.Condition != nil || len(s.Then) != 0 || len(s.Else) != 0 {
		return fmt.Errorf("array write requires an in-scope array, indices and matching value")
	}
	if (s.Index == nil && len(s.Indices) < 2) || (s.Index != nil && len(s.Indices) != 0) {
		return fmt.Errorf("array write requires either index or a multi-level indices path")
	}
	element := s.Type
	for _, index := range arrayWriteIndices(s) {
		length, next, ok := ArrayInfo(element)
		if !ok {
			return fmt.Errorf("array write index path exceeds array rank")
		}
		if err := validateExpression(f, index, scope, functions, intrinsics); err != nil {
			return err
		}
		if err := validateArrayIndex(length, index); err != nil {
			return err
		}
		element = next
	}
	if err := validateExpression(f, *s.Value, scope, functions, intrinsics); err != nil {
		return err
	}
	return validateFunctionIndexedWriteValue(f, element, s)
}

func validateIndexedWriteValue(element Type, s Statement) error {
	return validateFunctionIndexedWriteValue(Function{}, element, s)
}

func validateFunctionIndexedWriteValue(function Function, element Type, s Statement) error {
	if s.Op == "array-update" || s.Op == "value-update" {
		return validateCompoundUpdate(function, element, s.Operator, *s.Value)
	}
	return validateArrayElement(element, *s.Value)
}

func validateCompoundUpdate(function Function, element Type, operator string, right Expression) error {
	if element == TypeString && operator == "+" && right.Type == TypeString {
		return nil
	}
	operation := compoundUpdateType(element, right.Type, operator)
	left := Expression{Op: "variable", Type: operation}
	binary := Expression{Op: "binary", Type: operation, Operator: operator, Arguments: []Expression{left, right}}
	constraint := typeParameterConstraint(function, element)
	genericNumeric := integerParameterConstraint(constraint) || numericParameterConstraint(constraint)
	if (!genericNumeric && !isRuntimeInteger(element) && !isFloating(element) && !isComplex(element)) || !validBinaryForFunction(function, binary) {
		return fmt.Errorf("compound update requires an arithmetic operator and compatible RHS")
	}
	if operator == "<<" || operator == ">>" {
		if right.Op == "constant" {
			count, ok := new(big.Int).SetString(right.Value, 0)
			if !ok || count.Sign() < 0 {
				return fmt.Errorf("constant shift count must not be negative")
			}
		}
		return nil
	}
	return validateArrayElement(operation, right)
}

// A C++ frontend update can carry the promoted operation type in the RHS.
// Equal operand types retain the fixed-width update used by existing KIR.
func compoundUpdateType(element, right Type, operator string) Type {
	if operator == "<<" || operator == ">>" || !isRuntimeInteger(element) || !isRuntimeInteger(right) {
		return element
	}
	leftWidth, leftSigned := integerTypeWidth(element)
	rightWidth, rightSigned := integerTypeWidth(right)
	if leftWidth < 32 {
		leftWidth, leftSigned = 32, true
	}
	if rightWidth > leftWidth || rightWidth == leftWidth && (leftSigned || !rightSigned) {
		return right
	}
	return element
}
