package kir

import (
	"fmt"
	"strings"
)

// foreignMayThrow reports a native C++ operation whose declaration does not
// have a nonthrowing exception specification. Its generated adapter is not
// noexcept, so a native exception leaves the adapter unchanged.
func foreignMayThrow(f Function) bool {
	return f.ForeignCPP != nil && !f.ForeignCPP.NoThrow
}

// cppCallMayThrow reports whether a call can raise a C++ exception: either a
// checked source error or a native exception from a potentially throwing
// native operation.
func cppCallMayThrow(f Function) bool {
	return f.Throws || foreignMayThrow(f)
}

// A potentially throwing native operation needs C++ linkage and a direct
// call shape. Wrapper-local output storage is copied back only after a normal
// return, which would not match a native exception that leaves partial
// writes behind, so output marshalling keeps the nonthrowing requirement.
func validateForeignExceptionContract(function Function) error {
	f := function.ForeignCPP
	if f.NoThrow {
		return nil
	}
	switch {
	case f.LanguageLinkage == "c" || f.ObjectOperation == CFunctionOperation:
		return fmt.Errorf("C linkage requires a nonthrowing contract")
	case function.RequireKoichiro:
		return fmt.Errorf("checked native borrows require a nonthrowing contract")
	case f.ResultPassing == "enum-member":
		return fmt.Errorf("native enum members require a nonthrowing contract")
	case len(f.OutputFields) != 0 || len(f.OutputPassing) != 0 || foreignOutResultMode(f.ResultPassing) ||
		strings.HasPrefix(foreignInOutBaseMode(f.ResultPassing), "inout"):
		return fmt.Errorf("output and in-out marshalling require a nonthrowing contract")
	}
	return nil
}

// cppNativeExceptionSpec returns the adapter or pointer specification that
// matches the contract.
func cppNativeExceptionSpec(f *ForeignCPP) string {
	if f.NoThrow {
		return " noexcept"
	}
	return ""
}

func cppNativeLambdaSpec(function Function) string {
	if foreignMayThrow(function) {
		return ""
	}
	return " noexcept"
}

// A function with an escaping source-error effect is not noexcept, but a
// native exception must not leave it. Only the private source-error type
// propagates; any other exception reaches std::terminate exactly as it would
// at a noexcept boundary.
func cppSourceErrorBoundary(function Function, functions map[string]Function, body string) string {
	if !function.Throws || !bodyCallsThrowingNative(function.Body, functions) {
		return body
	}
	return "  try {\n" + body + "  } catch (const kir_source_error&) {\n    throw;\n  } catch (...) {\n    std::terminate();\n  }\n"
}

func bodyCallsThrowingNative(body []Statement, functions map[string]Function) bool {
	found := false
	var visit func([]Statement)
	visit = func(statements []Statement) {
		for _, s := range statements {
			walkStatementInputs(s, func(e Expression) {
				if e.Op == "call" && foreignMayThrow(functions[e.Target]) {
					found = true
				}
			})
			for _, nested := range statementBodies(s) {
				visit(nested)
			}
		}
	}
	visit(body)
	return found
}

// moduleCallsThrowingNative selects the <exception> include for boundaries.
func moduleCallsThrowingNative(m Module) bool {
	for _, f := range m.Functions {
		if foreignMayThrow(f) {
			return true
		}
	}
	return false
}

const cppNativeExceptionPrelude = "#include <exception>\n"
