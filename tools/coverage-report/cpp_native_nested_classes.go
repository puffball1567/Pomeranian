package main

const cppNativeNestedClassesScope = " Header discovery follows public nested classes/structs and ordinary public using/typedef class aliases through constructors, members, static factories and nested scoped enums. Alias qualifiers retain lexical scope and canonical native identity; alias and canonical selection plans produce byte-identical catalogs. Namespace aliases, including chains and inline namespace qualification, resolve to the original class declaration. Ancestor access and private alias qualifiers remain enforced, while private scalar aliases in public signatures may resolve to their public value representation. Constructor-alias/member ambiguity uses explicit signature selection. Bounded external queries preserve enclosing class access trees. Source imports, inferred borrows/transfers, independent clones, separate modules and native move/lifetime comparisons compose with existing inline owners. Class-template discovery, private native owner identities and public owner ABI remain separate work." + cppInheritedMethodScope

const cppInheritedMethodScope = " Ordinary inherited instance and static methods resolve across multiple bases when lookup finds one declaring class and a public path. Class using declarations expose selected base methods through named, type-aliased or injected base names. Public re-exports of protected methods and visible overloads mixed with direct declarations are supported. Instance adapters check for an accessible, unambiguous base subobject and use the declaring class pointer, including with shared virtual bases. Read-only, mutable and consuming owners retain their existing contracts. Parameterized ordinary inherited constructors use Clang's visible constructor set and validate nonthrowing construction of the complete derived owner. Explicit zero-argument selectors can request implicit default constructors; public defaulted constructors use Clang-verified value initialization of the complete owner. Computed exception specifications are evaluated by checking actual construction of the complete owner, including inherited overloads. Inherited scalar conversion operators and class using re-exports preserve the exact target and declaring class. Dominance among distinct inherited declarations remains pending."

func cppNativeNestedClassesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_nested_classes_test.go", "TestCPPFrontendNativeNestedClasses"},
		{"internal/cppfrontendtest/native_nested_classes_validation_test.go", "TestCPPFrontendNativeNestedClassesCLI"},
		{"internal/cppfrontendtest/native_nested_classes_validation_test.go", "TestCPPFrontendNativeNestedClassesModules"},
		{"internal/cppfrontendtest/native_nested_classes_validation_test.go", "TestCPPFrontendNativeNestedClassesRejections"},
		{"internal/cppfrontendtest/native_nested_classes_cost_test.go", "TestCPPFrontendNativeNestedClassesNativeReference"},
		{"internal/cppfrontendtest/native_namespace_classes_test.go", "TestCPPFrontendNativeNamespaceAliasClasses"},
		{"internal/cppfrontendtest/native_inherited_methods_test.go", "TestCPPFrontendNativeInheritedMethods"},
		{"internal/cppfrontendtest/native_class_using_test.go", "TestCPPFrontendNativeClassUsing"},
		{"internal/cppfrontendtest/native_inherited_constructors_test.go", "TestCPPFrontendNativeInheritedConstructors"},
		{"internal/cppfrontendtest/native_default_constructors_test.go", "TestCPPFrontendNativeDefaultConstructors"},
		{"internal/cppfrontendtest/computed_constructor_noexcept_test.go", "TestCPPFrontendComputedConstructorNoexceptDiscovery"},
		{"internal/cppfrontendtest/native_inherited_conversions_test.go", "TestCPPFrontendNativeInheritedConversions"},
	}
}
func connectCPPSourceNativeNestedClasses(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeNestedClassesScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeNestedClassesEvidence()...)
	}
}
