package kir

import "strings"

// A native owner returned by a checked call has a distinct by-value result
// slot. Evaluate it before replacing the destination; ordinary liveness and
// alias validation still checks every argument. Direct self-moves stay invalid.
func nativeOwnerCallReplacement(e Expression, functions map[string]Function) bool {
	if e.Op != "call" || !isNativeObject(e.Type) {
		return false
	}
	f, ok := functions[e.Target]
	return ok && f.Result == e.Type
}

// Direct prvalue initialization preserves C++17 result elision. This callable
// is a synchronous stack lambda, not an erased or heap-allocated closure.
// The factory lambda shares the adapter's exception specification so a
// native exception from the call passes through unchanged.
func cppNativeOwnerResult(result Type, call string) string {
	return cppNativeOwnerResultSpec(result, call, " noexcept")
}

func cppNativeOwnerResultSpec(result Type, call, spec string) string {
	return cppType(result) + "::from_result([&]()" + spec + " -> " + cppNativeObjectName(result) + " { return " + call + "; })"
}

func cppNativeFreeBody(function Function, types, args []string) string {
	f := function.ForeignCPP
	result := cppType(function.Result)
	if isNativeObject(function.Result) {
		result = cppNativeObjectName(function.Result)
	}
	result = cppNativeReferenceResult(function, result)
	target := "native_function"
	standard := cppStandardLibraryName(f.Symbol)
	if standard {
		target = "::" + strings.TrimPrefix(cppForeignTarget(f), "::")
	}
	invocation := target + "(" + strings.Join(args, ", ") + ")"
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
	if standard {
		return cppStandardFreeCallChecks(f, result, types) + body
	}
	pointerType := result + " (*)(" + strings.Join(types, ", ") + ")"
	address := "&" + cppForeignTarget(f)
	check := ""
	if f.NoThrow {
		check = cppNativeNoexceptCheck(pointerType, address, "native_function")
	}
	return "  using native_function_type = " + pointerType + cppNativeExceptionSpec(f) + ";\n" +
		"  constexpr auto native_function = static_cast<native_function_type>(" + address + ");\n" +
		check + body
}
