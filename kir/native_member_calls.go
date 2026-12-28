package kir

import "strings"

// The typed member pointer fixes overload selection for ordinary classes.
// Standard-library members are called directly because [namespace.std]
// leaves their address unspecified.
func cppNativeMemberCall(f *ForeignCPP, class, receiver string, args []string) string {
	arguments := strings.Join(args, ", ")
	if !cppStandardLibraryName(class) {
		return "(" + receiver + ".*method)(" + arguments + ")"
	}
	member := cppForeignTarget(f)
	if len(f.TemplateSpecialization) != 0 || len(f.TemplateArguments) != 0 {
		member = "template " + member
	}
	return receiver + "." + member + "(" + arguments + ")"
}

// Set the static type and value category used for direct overload selection.
// Casting to a base reference also preserves the selected declaring class
// when a derived class declares a member with the same name.
func cppNativeQualifiedReceiver(class, qualifier, receiver string) string {
	reference := class + "&"
	if strings.Contains(qualifier, "const") {
		reference = "const " + reference
	}
	if strings.HasSuffix(qualifier, "&&") {
		reference += "&"
	}
	return "static_cast<" + reference + ">(" + receiver + ")"
}

// The adapter checks the selected declaration's result type. A nonthrowing
// contract also requires the call itself to be nonthrowing; otherwise the
// adapter has no noexcept and the native exception leaves it unchanged.
func cppNativeMemberChecks(f *ForeignCPP, invocation, result string) string {
	check := "  static_assert(std::is_same_v<decltype(" + invocation + "), " + result +
		">, \"native member call must select the catalogued declaration\");\n"
	if f.NoThrow {
		check += "  static_assert(noexcept(" + invocation +
			"), \"native member must be noexcept for its nonthrowing contract\");\n"
	}
	return check
}

// The member pointer checks the parameter types, receiver qualifiers and
// noexcept for a nonthrowing contract. Standard-library members are checked
// through the call expression.
func cppNativeMemberIdentity(f *ForeignCPP, class, pointerType string) string {
	if cppStandardLibraryName(class) {
		return ""
	}
	address := "&" + class + "::" + cppForeignTarget(f)
	spec := cppNativeExceptionSpec(f)
	check := "  using native_method = " + pointerType + spec + ";\n" +
		"  constexpr auto method = static_cast<native_method>(" + address + ");\n"
	if f.NoThrow {
		check += cppNativeNoexceptCheck(pointerType, address, "method")
	}
	return check
}

func cppStandardLibraryName(name string) bool {
	name = strings.TrimPrefix(name, "::")
	return name == "std" || strings.HasPrefix(name, "std::")
}
