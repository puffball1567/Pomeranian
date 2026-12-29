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
		if f.NoThrow {
			return "  static_assert(std::is_nothrow_constructible_v<" + traits +
				">, \"native constructor must be accessible and nonthrowing for the wrapper arguments\");\n" +
				"  return " + cppType(object) + "(" + arguments + ");\n"
		}
		return "  static_assert(std::is_constructible_v<" + traits +
			">, \"native constructor must be accessible for the wrapper arguments\");\n" +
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
	declaringClass, baseCheck := symbol, ""
	if f.DeclaringClass != "" {
		declaringClass = "::" + f.DeclaringClass
		baseCheck = "  static_assert(std::is_convertible_v<" + symbol + "*, " + declaringClass +
			"*>, \"native receiver must have an accessible unambiguous base\");\n"
		receiver = cppNativeQualifiedReceiver(declaringClass, qualifier, receiver)
	} else if cppStandardLibraryName(declaringClass) && f.ObjectOperation == "const-method" {
		// Direct standard-library calls select overloads from the effective
		// receiver type. In particular, a by-value owner must not turn const &&
		// into && when its stored object is moved into the call.
		receiver = cppNativeQualifiedReceiver(declaringClass, qualifier, receiver)
	}
	invocation := cppNativeMemberCall(f, declaringClass, receiver, args)
	call := invocation
	stringType, stringBody, stringResult := cppNativeStringResult(function, call)
	if stringResult {
		result = stringType
	}
	if isNativeObject(function.Result) {
		call = "return " + cppNativeOwnerResultSpec(function.Result, call, cppNativeLambdaSpec(function))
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
	pointerType := result + " (" + declaringClass + "::*)(" + strings.Join(types, ", ") + ")" + qualifier
	// A public using-declaration can expose a protected base member. Take
	// its address through the public interface, retaining the base type.
	checks := cppNativeMemberIdentity(f, symbol, pointerType)
	if cppStandardLibraryName(declaringClass) {
		checks = cppNativeMemberChecks(f, invocation, result)
	}
	return baseCheck + checks + body
}
