package kir

import "strings"

// C++20 leaves most standard-library function addresses unspecified. Check
// the invocation with the catalogued argument types and call it directly.
func cppStandardFreeCallChecks(f *ForeignCPP, result string, parameterTypes []string) string {
	operands := make([]string, len(parameterTypes))
	for i, parameter := range parameterTypes {
		operands[i] = "std::declval<" + parameter + ">()"
	}
	call := "::" + strings.TrimPrefix(cppForeignTarget(f), "::") + "(" + strings.Join(operands, ", ") + ")"
	check := "  static_assert(std::is_same_v<decltype(" + call + "), " + result +
		">, \"native standard-library call must return the catalogued type\");\n"
	if f.NoThrow {
		check += "  static_assert(noexcept(" + call +
			"), \"native standard-library call must satisfy its nonthrowing contract\");\n"
	}
	return check
}
