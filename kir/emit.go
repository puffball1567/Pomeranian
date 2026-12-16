package kir

import (
	"fmt"
	"go/token"
	"strconv"
	"strings"
)

// EmitGo emits the portable Go lowering of a checked KIR module. C++-specific
// intrinsics use the fallback recorded in the module.
func EmitGo(module Module, packageName string) ([]byte, error) {
	if module.Library {
		artifact, err := EmitLibrary(module, BackendGo, packageName)
		return artifact.Source, err
	}
	return emitGoModule(module, packageName)
}

func emitGoModule(module Module, packageName string) ([]byte, error) {
	if moduleUsesType(module, isNativeStruct) {
		return nil, fmt.Errorf("native struct layout requires the C++ target")
	}
	if moduleUsesType(module, isOwnedArray) {
		return nil, fmt.Errorf("owning Box arrays require the C++ target")
	}
	module = InferOwnership(module)
	if err := Validate(module); err != nil {
		return nil, err
	}
	if err := validateTarget(module, BackendGo); err != nil {
		return nil, err
	}
	for _, function := range module.Functions {
		if function.ForeignCPP != nil {
			return nil, fmt.Errorf("KIR foreign C++ function %s: Go output requires a connected C ABI lowering", function.Name)
		}
	}
	if !token.IsIdentifier(packageName) || token.Lookup(packageName).IsKeyword() {
		return nil, fmt.Errorf("Go package name %q is invalid", packageName)
	}
	functions := functionMap(module)
	var output strings.Builder
	output.WriteString("// Code generated from KIR. DO NOT EDIT.\n\n")
	output.WriteString("package " + packageName + "\n\n")
	for index, function := range module.Functions {
		if !token.IsIdentifier(function.Name) || token.Lookup(function.Name).IsKeyword() {
			return nil, fmt.Errorf("KIR function name %q is not a Go identifier", function.Name)
		}
		bindings := make(map[string]string, len(function.Parameters))
		bindingTypes := make(map[string]Type, len(function.Parameters))
		output.WriteString("func " + function.Name)
		if len(function.TypeParameters) != 0 {
			output.WriteByte('[')
			for typeIndex, parameter := range function.TypeParameters {
				if typeIndex != 0 {
					output.WriteString(", ")
				}
				constraint := parameter.Constraint
				if constraint == "integer" {
					constraint = "~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64"
				} else if constraint == "signedInteger" {
					constraint = "~int8 | ~int16 | ~int32 | ~int64"
				} else if constraint == "unsignedInteger" {
					constraint = "~uint8 | ~uint16 | ~uint32 | ~uint64"
				} else if constraint == "comparable" {
					constraint = "comparable"
				} else if constraint == "ordered" {
					constraint = "~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64 | ~string"
				} else if constraint == "number" {
					constraint = "~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64"
				} else if constraint == "floating" {
					constraint = "~float32 | ~float64"
				}
				output.WriteString(parameter.Name + " " + constraint)
			}
			output.WriteByte(']')
		}
		output.WriteByte('(')
		for parameterIndex, parameter := range function.Parameters {
			if parameterIndex != 0 {
				output.WriteString(", ")
			}
			name := fmt.Sprintf("p%d", parameterIndex)
			bindings[parameter.Name] = name
			bindingTypes[parameter.Name] = parameter.Type
			output.WriteString(name + " " + goType(parameter.Type))
		}
		if function.Result == TypeVoid {
			output.WriteString(") {\n")
		} else {
			output.WriteString(") " + goType(function.Result) + " {\n")
		}
		localIndex := 0
		body, err := emitGoStatements(function, function.Body, bindings, bindingTypes, functions, &localIndex, 1)
		if err != nil {
			return nil, err
		}
		output.WriteString(body)
		output.WriteString("}\n")
		if index != len(module.Functions)-1 {
			output.WriteByte('\n')
		}
	}
	return []byte(output.String()), nil
}

func emitGoStatements(function Function, statements []Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int) (string, error) {
	var output strings.Builder
	padding := strings.Repeat("\t", indent)
	for _, statement := range statements {
		switch statement.Op {
		case "value-set", "value-update":
			code, err := emitGoValuePath(statement, bindings, functions)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + code + "\n")
		case "record-set":
			path, typ, _ := recordPath(statement.Type, statement.Fields)
			value, err := emitGoExpression(*statement.Value, bindings, functions)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + bindings[statement.Name] + path + " = " + goCoerce(typ, statement.Value.Type, value) + "\n")
		case "array-set", "array-update":
			target := bindings[statement.Name]
			for _, index := range arrayWriteIndices(statement) {
				value, err := emitGoExpression(index, bindings, functions)
				if err != nil {
					return "", err
				}
				target += "[" + value + "]"
			}
			value, err := emitGoExpression(*statement.Value, bindings, functions)
			if err != nil {
				return "", err
			}
			element := arrayWriteElement(statement)
			operator := "="
			if statement.Op == "array-update" {
				operator = statement.Operator + "="
			}
			if statement.Operator != "<<" && statement.Operator != ">>" {
				value = goCoerce(element, statement.Value.Type, value)
			}
			output.WriteString(padding + target + " " + operator + " " + value + "\n")
		case "switch":
			code, err := emitGoSwitch(function, statement, bindings, bindingTypes, functions, localIndex, indent)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "break", "continue":
			output.WriteString(padding + statement.Op + "\n")
		case "while", "for":
			condition, err := emitGoExpression(*statement.Condition, bindings, functions)
			if err != nil {
				return "", err
			}
			body, err := emitGoStatements(function, statement.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1)
			if err != nil {
				return "", err
			}
			if len(statement.Post) > 0 {
				post, err := emitGoStatements(function, statement.Post, bindings, bindingTypes, functions, localIndex, indent+1)
				if err != nil {
					return "", err
				}
				condition = "; " + condition + "; func() {\n" + post + padding + "}()"
			}
			output.WriteString(padding + "for " + condition + " {\n" + body + padding + "}\n")
		case "discard":
			value, err := emitGoExpression(*statement.Value, bindings, functions)
			if err != nil {
				return "", err
			}
			if statement.Value.Type == TypeVoid {
				output.WriteString(padding + value + "\n")
			} else {
				output.WriteString(padding + "_ = " + value + "\n")
			}
		case "block":
			body, err := emitGoStatements(function, statement.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "{\n" + body + padding + "}\n")
		case "declare":
			name := fmt.Sprintf("l%d", *localIndex)
			*localIndex++
			bindings[statement.Name] = name
			bindingTypes[statement.Name] = statement.Type
			if statement.Value == nil {
				output.WriteString(padding + "var " + name + " " + goType(statement.Type) + "\n")
			} else {
				value, err := emitGoExpression(*statement.Value, bindings, functions)
				if err != nil {
					return "", err
				}
				output.WriteString(padding + "var " + name + " " + goType(statement.Type) + " = " + goCoerce(statement.Type, statement.Value.Type, value) + "\n")
			}
			if isOwnedScalar(statement.Type) {
				output.WriteString(padding + "_ = " + name + "\n")
			}
		case "assign":
			value, err := emitGoExpression(*statement.Value, bindings, functions)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + bindings[statement.Name] + " = " + goCoerce(bindingTypes[statement.Name], statement.Value.Type, value) + "\n")
		case "if":
			condition, err := emitGoExpression(*statement.Condition, bindings, functions)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "if " + condition + " {\n")
			thenBody, err := emitGoStatements(function, statement.Then, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1)
			if err != nil {
				return "", err
			}
			output.WriteString(thenBody)
			output.WriteString(padding + "}")
			if len(statement.Else) != 0 {
				output.WriteString(" else {\n")
				elseBody, err := emitGoStatements(function, statement.Else, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1)
				if err != nil {
					return "", err
				}
				output.WriteString(elseBody)
				output.WriteString(padding + "}")
			}
			output.WriteByte('\n')
		case "return":
			if statement.Value == nil {
				output.WriteString(padding + "return\n")
				continue
			}
			value, err := emitGoExpression(*statement.Value, bindings, functions)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "return " + goCoerce(function.Result, statement.Value.Type, value) + "\n")
		default:
			return "", fmt.Errorf("Go output does not support statement %q", statement.Op)
		}
	}
	return output.String(), nil
}

func emitGoExpression(expression Expression, bindings map[string]string, functions map[string]Function) (string, error) {
	arguments := make([]string, len(expression.Arguments))
	for index, argument := range expression.Arguments {
		value, err := emitGoExpression(argument, bindings, functions)
		if err != nil {
			return "", err
		}
		arguments[index] = value
	}
	switch expression.Op {
	case "select":
		return emitSelect(expression, arguments, false), nil
	case "record-new", "record-field":
		return emitRecordExpression(expression, arguments, false), nil
	case "array-new", "array-index", "array-len":
		return emitGoArray(expression, arguments), nil
	case "owned-new":
		element, _ := ownedScalarElement(expression.Type)
		return "func(value " + goType(element) + ") *" + goType(element) + " { return &value }(" + goCoerce(element, expression.Arguments[0].Type, arguments[0]) + ")", nil
	case "owned-read":
		return "(*(" + arguments[0] + "))", nil
	case "owned-write":
		return "", fmt.Errorf("mutable scalar owners currently require C++ output")
	case "constant":
		if isRuntimeInteger(expression.Type) {
			return goType(expression.Type) + "(" + expression.Value + ")", nil
		}
		return expression.Value, nil
	case "variable":
		return bindings[expression.Name], nil
	case "convert":
		return goType(expression.Type) + "(" + arguments[0] + ")", nil
	case "unary":
		operator := expression.Operator
		if operator == "~" {
			operator = "^"
		}
		return "(" + operator + arguments[0] + ")", nil
	case "binary":
		left, right := arguments[0], arguments[1]
		if expression.Operator != "<<" && expression.Operator != ">>" {
			operandType := expression.Type
			if isBoolean(expression.Type) && expression.Operator != "&&" && expression.Operator != "||" {
				operandType = commonOperandType(expression.Arguments[0].Type, expression.Arguments[1].Type)
			}
			left = goCoerce(operandType, expression.Arguments[0].Type, left)
			right = goCoerce(operandType, expression.Arguments[1].Type, right)
		} else {
			left = goCoerce(expression.Type, expression.Arguments[0].Type, left)
		}
		return "(" + left + " " + expression.Operator + " " + right + ")", nil
	case "function-nil", "function-isnil":
		return emitFunctionNil(expression, arguments, false), nil
	case "function-coalesce":
		return emitFunctionCoalesce(expression, arguments, false), nil
	case "optional-call":
		return emitGoOptionalCall(expression, arguments), nil
	case "minmax":
		return emitMinMax(expression, arguments, false), nil
	case "function-ref":
		if len(expression.TypeArguments) != 0 {
			types := make([]string, len(expression.TypeArguments))
			for i, t := range expression.TypeArguments {
				types[i] = goType(t)
			}
			return functions[expression.Target].Name + "[" + strings.Join(types, ", ") + "]", nil
		}
		return functions[expression.Target].Name, nil
	case "indirect-call":
		return emitIndirectCall(expression, arguments, false), nil
	case "call":
		callee := functions[expression.Target]
		substitutions := make(map[string]Type, len(expression.TypeArguments))
		for index, typ := range expression.TypeArguments {
			substitutions[callee.TypeParameters[index].Name] = typ
		}
		for index := range arguments {
			arguments[index] = goCoerce(substituteType(callee.Parameters[index].Type, substitutions), expression.Arguments[index].Type, arguments[index])
		}
		name := callee.Name
		if len(expression.TypeArguments) != 0 {
			types := make([]string, len(expression.TypeArguments))
			for index, typ := range expression.TypeArguments {
				types[index] = goType(typ)
			}
			name += "[" + strings.Join(types, ", ") + "]"
		}
		return name + "(" + strings.Join(arguments, ", ") + ")", nil
	case "intrinsic":
		if expression.Intrinsic == CPPMoveIntrinsic {
			return arguments[0], nil
		}
	}
	return "", fmt.Errorf("emit Go expression operation %s", expression.Op)
}

func goCoerce(target, source Type, value string) string {
	if target == source || target == TypeBool && source == TypeConstBool {
		return value
	}
	return goType(target) + "(" + value + ")"
}

func goType(typ Type) string {
	if isFunctionValue(typ) {
		return functionValueType(typ, false)
	}
	if isRecord(typ) {
		return goRecordType(typ)
	}
	if length, element, ok := ArrayInfo(typ); ok {
		return fmt.Sprintf("[%d]%s", length, goType(element))
	}
	if element, ok := ownedScalarElement(typ); ok {
		return "*" + goType(element)
	}
	if name, ok := parameterTypeName(typ); ok {
		return name
	}
	switch typ {
	case TypeBool:
		return "bool"
	case TypeI8:
		return "int8"
	case TypeI16:
		return "int16"
	case TypeI32:
		return "int32"
	case TypeI64:
		return "int64"
	case TypeU8:
		return "uint8"
	case TypeU16:
		return "uint16"
	case TypeU32:
		return "uint32"
	case TypeU64:
		return "uint64"
	default:
		return string(typ)
	}
}

func commonOperandType(left, right Type) Type {
	if left == TypeConstInt || left == TypeConstBool {
		return right
	}
	return left
}

func functionMap(module Module) map[string]Function {
	result := make(map[string]Function, len(module.Functions))
	for _, function := range module.Functions {
		result[function.Symbol] = function
	}
	return result
}

func copyNames(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for name, value := range source {
		result[name] = value
	}
	return result
}

func copyTypes(source map[string]Type) map[string]Type {
	result := make(map[string]Type, len(source))
	for name, value := range source {
		result[name] = value
	}
	return result
}

func cppIntegerLiteral(value string) string {
	if parsed, err := strconv.ParseInt(value, 0, 64); err == nil {
		if parsed == -1<<63 {
			return "(-9223372036854775807LL - 1LL)"
		}
		return strconv.FormatInt(parsed, 10) + "LL"
	}
	parsed, _ := strconv.ParseUint(value, 0, 64)
	return strconv.FormatUint(parsed, 10) + "ULL"
}
