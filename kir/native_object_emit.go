package kir

import (
	"strings"
)

func cppNativeObjectBody(function Function) string {
	f := function.ForeignCPP
	object, start := function.Result, 0
	if nativeMethodOperation(f.ObjectOperation) {
		object, start = function.Parameters[0].Type, 1
	}
	symbol := cppNativeObjectName(object)
	var types, args, argumentTypes []string
	for i := start; i < len(function.Parameters); i++ {
		arg := cppNativeObjectArgument(function, i)
		types = append(types, arg.signature)
		args = append(args, arg.expression)
		argumentTypes = append(argumentTypes, arg.actual)

	}
	if f.ObjectOperation == "constructor" {
		traits := symbol
		if len(types) != 0 {
			for _, typ := range argumentTypes {
				traits += ", " + typ
			}
		}
		arguments := "std::in_place"
		if len(args) != 0 {
			arguments += ", " + strings.Join(args, ", ")
		}
		return "  static_assert(std::is_nothrow_constructible_v<" + traits +
			">, \"native constructor must be accessible and nonthrowing for the wrapper arguments\");\n" +
			"  return " + cppType(object) + "(" + arguments + ");\n"
	}
	if nativeFreeOperation(f.ObjectOperation) {
		return cppNativeFreeBody(function, types, args)
	}
	qualifier, receiver := cppNativeReceiver(f)
	result := cppType(function.Result)
	if isNativeObject(function.Result) {
		result = cppNativeObjectName(function.Result)
	}
	result = cppNativeReferenceResult(function, result)
	invocation := "(" + receiver + ".*method)(" + strings.Join(args, ", ") + ")"
	call := invocation
	stringType, stringBody, stringResult := cppNativeStringResult(function, call)
	if stringResult {
		result = stringType
	}
	if isNativeObject(function.Result) {
		call = "return " + cppNativeOwnerResult(function.Result, call)
	} else if function.Result != TypeVoid {
		call = "return " + call
	}
	body := "  " + call + ";\n"
	if nativeStringArrayType(function.Result) && foreignReferenceProjection(f.ResultPassing) {
		body = cppNativeStringArrayCopy(function.Result, invocation)
	}
	if stringResult {
		body = stringBody
	}
	declaringClass, baseCheck := symbol, ""
	if f.DeclaringClass != "" {
		declaringClass = "::" + f.DeclaringClass
		baseCheck = "  static_assert(std::is_convertible_v<" + symbol + "*, " + declaringClass +
			"*>, \"native receiver must have an accessible unambiguous base\");\n"
	}
	pointerType := result + " (" + declaringClass + "::*)(" + strings.Join(types, ", ") + ")" + qualifier
	address := "&" + symbol + "::" + cppForeignTarget(f)
	return baseCheck + "  using native_method = " + pointerType + " noexcept;\n" +
		"  constexpr auto method = static_cast<native_method>(" + address + ");\n" +
		cppNativeNoexceptCheck(pointerType, address, "method") + body
}
