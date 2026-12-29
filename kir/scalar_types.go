package kir

import (
	"fmt"
	"math/big"
	"strings"
)

func validUnary(operator string, result, operand Type) bool {
	switch operator {
	case "!":
		return isBoolean(result) && isBoolean(operand)
	case "+", "-":
		return (isInteger(result) || isFloating(result) || isComplex(result)) && assignable(result, operand)
	case "~":
		return isInteger(result) && assignable(result, operand)
	default:
		return false
	}
}

func validBinary(expression Expression) bool {
	left, right := expression.Arguments[0].Type, expression.Arguments[1].Type
	if isNativeEnum(left) || isNativeEnum(right) {
		switch expression.Operator {
		case "==", "!=", "<", "<=", ">", ">=":
			return left == right && expression.Type == TypeBool
		default:
			return false
		}
	}
	if synchronizedCapability(left) || synchronizedCapability(right) {
		return false
	}
	if isTask(left) || isTask(right) || isSharedHandle(left) || isSharedHandle(right) {
		return false
	}
	if isComplex(left) || isComplex(right) {
		if left != right {
			return false
		}
		switch expression.Operator {
		case "==", "!=":
			return expression.Type == TypeBool
		case "+", "-", "*", "/":
			return expression.Type == left
		default:
			return false
		}
	}
	if left == TypeString || right == TypeString {
		return false
	}
	if isFunctionValue(left) || isFunctionValue(right) {
		return false
	}
	switch expression.Operator {
	case "&&", "||":
		return isBoolean(expression.Type) && isBoolean(left) && isBoolean(right)
	case "==", "!=", "<", "<=", ">", ">=":
		if isArray(left) || isArray(right) || isRecord(left) || isRecord(right) {
			return (expression.Operator == "==" || expression.Operator == "!=") && left == right && comparableValueType(left) && isBoolean(expression.Type)
		}
		return isBoolean(expression.Type) && compatibleOperands(left, right)
	case "<<", ">>":
		return isInteger(expression.Type) && assignable(expression.Type, left) && isInteger(right)
	case "+", "-", "*", "/", "%", "&", "|", "^", "&^":
		if isFloating(expression.Type) {
			return (expression.Operator == "+" || expression.Operator == "-" || expression.Operator == "*" || expression.Operator == "/") && left == expression.Type && right == expression.Type
		}
		return isInteger(expression.Type) && assignable(expression.Type, left) && assignable(expression.Type, right)
	default:
		return false
	}
}

func compatibleOperands(left, right Type) bool {
	return left == right || left == TypeConstInt && isInteger(right) || right == TypeConstInt && isInteger(left) || left == TypeConstBool && isBoolean(right) || right == TypeConstBool && isBoolean(left)
}

func assignable(target, source Type) bool {
	return target == source || isRuntimeInteger(target) && source == TypeConstInt || target == TypeBool && source == TypeConstBool
}

func convertible(target, source Type) bool {
	return assignable(target, source) || isRuntimeInteger(target) && (isInteger(source) || isFloating(source)) || isFloating(target) && (isFloating(source) || isRuntimeInteger(source))
}

func validateIntegerConstant(typ Type, value string) error {
	integer, ok := new(big.Int).SetString(value, 0)
	if !ok {
		return fmt.Errorf("integer constant %s is invalid", value)
	}
	if typ == TypeConstInt {
		if integer.Sign() < 0 && !integer.IsInt64() || integer.Sign() >= 0 && !integer.IsUint64() {
			return fmt.Errorf("integer constant %s exceeds the KIR v1 range", value)
		}
		return nil
	}
	bits, signed := integerTypeWidth(typ)
	if bits == 0 {
		return fmt.Errorf("integer constant type %s is invalid", typ)
	}
	if signed {
		minimum := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), uint(bits-1)))
		maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits-1)), big.NewInt(1))
		if integer.Cmp(minimum) < 0 || integer.Cmp(maximum) > 0 {
			return fmt.Errorf("integer constant %s is outside %s", value, typ)
		}
	} else if integer.Sign() < 0 || integer.BitLen() > bits {
		return fmt.Errorf("integer constant %s is outside %s", value, typ)
	}
	return nil
}

func integerTypeWidth(typ Type) (int, bool) {
	switch typ {
	case TypeI8:
		return 8, true
	case TypeI16:
		return 16, true
	case TypeI32:
		return 32, true
	case TypeI64:
		return 64, true
	case TypeU8:
		return 8, false
	case TypeU16:
		return 16, false
	case TypeU32:
		return 32, false
	case TypeU64:
		return 64, false
	default:
		return 0, false
	}
}

func functionTypeParameters(function Function) map[string]bool {
	result := make(map[string]bool, len(function.TypeParameters))
	for _, parameter := range function.TypeParameters {
		result[parameter.Name] = true
	}
	return result
}

func validFunctionType(typ Type, parameters map[string]bool) bool {
	if isTaggedUnion(typ) || isNativeUnion(typ) || isNativeStruct(typ) {
		return true
	}
	if slots, result, ok := FunctionInfo(typ); ok {
		for _, slot := range slots {
			if !validFunctionType(slot, parameters) {
				return false
			}
		}
		return result == TypeVoid || validFunctionType(result, parameters)
	}
	if synchronizedCapability(typ) {
		return true
	}
	if key, value, ok := MapInfo(typ); ok {
		return validFunctionType(key, parameters) && validFunctionType(value, parameters)
	}
	if isNativeEnum(typ) || isTask(typ) || typ == TypeString || isRuntimeType(typ) || isComplex(typ) || isSharedHandle(typ) || isOwnedScalar(typ) || isNativeObject(typ) || isBoundedBox(typ) || isScalarRef(typ) || isNativeSpan(typ) {
		return true
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return validFunctionType(element, parameters)
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return validFunctionType(element, parameters)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if !validFunctionType(field.Type, parameters) {
				return false
			}
		}
		return true
	}
	name, ok := parameterTypeName(typ)
	return ok && parameters[name]
}

func typeParameterConstraint(function Function, typ Type) string {
	name, ok := parameterTypeName(typ)
	if !ok {
		return ""
	}
	for _, parameter := range function.TypeParameters {
		if parameter.Name == name {
			return parameter.Constraint
		}
	}
	return ""
}

func isIntegerParameterWithConstraint(function Function, typ Type, constraint string) bool {
	return typeParameterConstraint(function, typ) == constraint
}

func integerParameterConstraint(constraint string) bool {
	return constraint == "integer" || constraint == "signedInteger" || constraint == "unsignedInteger"
}

func satisfiesIntegerConstraint(function Function, typ Type, constraint string) bool {
	if isRuntimeInteger(typ) {
		_, signed := integerTypeWidth(typ)
		if constraint == "integer" {
			return true
		}
		return signed == (constraint == "signedInteger")
	}
	actual := typeParameterConstraint(function, typ)
	if constraint == "integer" {
		return integerParameterConstraint(actual)
	}
	return actual == constraint
}

func satisfiesTypeParameterConstraint(function Function, typ Type, constraint string) bool {
	switch constraint {
	case "any":
		return validFunctionType(typ, functionTypeParameters(function))
	case "integer":
		return satisfiesIntegerConstraint(function, typ, constraint)
	case "signedInteger", "unsignedInteger":
		return satisfiesIntegerConstraint(function, typ, constraint)
	case "comparable":
		return functionComparableValueType(function, typ)
	case "ordered":
		return isNativeEnum(typ) || isRuntimeInteger(typ) || isFloating(typ) || typ == TypeString || integerParameterConstraint(typeParameterConstraint(function, typ)) || numericParameterConstraint(typeParameterConstraint(function, typ)) || isIntegerParameterWithConstraint(function, typ, "ordered")
	case "number":
		return isRuntimeInteger(typ) || isFloating(typ) || integerParameterConstraint(typeParameterConstraint(function, typ)) || numericParameterConstraint(typeParameterConstraint(function, typ))
	case "floating":
		return isFloating(typ) || isIntegerParameterWithConstraint(function, typ, "floating")
	default:
		return false
	}
}

func validUnaryForFunction(function Function, operator string, result, operand Type) bool {
	if numericParameterConstraint(typeParameterConstraint(function, result)) {
		return result == operand && (operator == "+" || operator == "-")
	}
	if integerParameterConstraint(typeParameterConstraint(function, result)) && result == operand {
		return operator == "+" || operator == "-" || operator == "~"
	}
	return validUnary(operator, result, operand)
}

func validBinaryForFunction(function Function, expression Expression) bool {
	if len(expression.Arguments) != 2 {
		return false
	}
	left, right := expression.Arguments[0].Type, expression.Arguments[1].Type
	if (isRecord(left) || isArray(left)) && left == right && expression.Type == TypeBool &&
		(expression.Operator == "==" || expression.Operator == "!=") {
		return functionComparableValueType(function, left)
	}
	constraint := typeParameterConstraint(function, left)
	if numericParameterConstraint(constraint) {
		if left != right {
			return false
		}
		switch expression.Operator {
		case "+", "-", "*", "/":
			return expression.Type == left
		default:
			return orderedComparisonOperator(expression.Operator) && expression.Type == TypeBool
		}
	}
	if constraint == "ordered" {
		return left == right && orderedComparisonOperator(expression.Operator) && expression.Type == TypeBool
	}
	if constraint == "comparable" {
		return left == right && (expression.Operator == "==" || expression.Operator == "!=") && expression.Type == TypeBool
	}
	if _, isTypeParameter := parameterTypeName(left); isTypeParameter && !integerParameterConstraint(constraint) {
		// Unconstrained type parameters have no built-in operators. Concrete
		// calls being comparable is not enough to make the generic body valid.
		return false
	}
	if !integerParameterConstraint(constraint) {
		return validBinary(expression)
	}
	switch expression.Operator {
	case "<<", ">>":
		return expression.Type == left && (isInteger(right) || integerParameterConstraint(typeParameterConstraint(function, right)))
	case "+", "-", "*", "/", "%", "&", "|", "^", "&^":
		return left == right && expression.Type == left
	case "==", "!=", "<", "<=", ">", ">=":
		return left == right && expression.Type == TypeBool
	default:
		return false
	}
}

func validValueType(typ Type, parameters map[string]bool) bool {
	return validFunctionType(typ, parameters) || typ == TypeConstInt || typ == TypeConstBool
}

func parameterTypeName(typ Type) (string, bool) {
	name := strings.TrimPrefix(string(typ), "parameter:")
	return name, name != string(typ) && name != ""
}

func substituteType(typ Type, substitutions map[string]Type) Type {
	if len(substitutions) == 0 || !strings.Contains(string(typ), "parameter:") {
		return typ
	}
	if key, value, ok := MapInfo(typ); ok {
		return MapType(substituteType(key, substitutions), substituteType(value, substitutions))
	}
	if params, result, ok := FunctionInfo(typ); ok {
		for i := range params {
			params[i] = substituteType(params[i], substitutions)
		}
		return FunctionType(params, substituteType(result, substitutions))
	}
	if fields, ok := recordFields(typ); ok {
		var replaced []RecordField
		for i, field := range fields {
			replacement := substituteType(field.Type, substitutions)
			if replacement == field.Type {
				continue
			}
			if replaced == nil {
				replaced = append([]RecordField(nil), fields...)
			}
			replaced[i].Type = replacement
		}
		if replaced != nil {
			return RecordType(replaced)
		}
		return typ
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return DynamicArrayType(substituteType(element, substitutions))
	}
	if length, element, ok := ArrayInfo(typ); ok {
		return ArrayType(length, substituteType(element, substitutions))
	}
	name, ok := parameterTypeName(typ)
	if !ok {
		return typ
	}
	if replacement, exists := substitutions[name]; exists {
		return replacement
	}
	return typ
}

func isRuntimeType(typ Type) bool { return typ == TypeBool || isRuntimeInteger(typ) || isFloating(typ) }

func nativeAggregateScalar(typ Type) bool { return isRuntimeType(typ) || isNativeEnum(typ) }
func isBoolean(typ Type) bool             { return typ == TypeBool || typ == TypeConstBool }

func isInteger(typ Type) bool {
	return isRuntimeInteger(typ) || typ == TypeConstInt
}

func isRuntimeInteger(typ Type) bool {
	switch typ {
	case TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64:
		return true
	default:
		return false
	}
}

func copyScope(scope map[string]Type) map[string]Type {
	result := make(map[string]Type, len(scope))
	for name, typ := range scope {
		result[name] = typ
	}
	return result
}
