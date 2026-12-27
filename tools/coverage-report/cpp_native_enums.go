package main

const cppNativeEnumScope = " Reviewed catalogs preserve scoped C++ enum identity, header and exact fixed integer representation through CppEnum, including named enum members, by-value calls and nonescaping scalar const-reference calls. enumValue and enumFromValue require the exact underlying type; all representable fixed-underlying values are valid, including unnamed values. Eight signed/unsigned widths compose with copies, record/fixed-array snapshots, iteration, comparisons and native effect sequencing in a 64×179 handwritten-Go matrix. Fixed-base unscoped enums preserve identity for exact matches, convert at arithmetic value boundaries and support integral switch promotions. Native compilation rejects scope and representation mismatches and unreviewed ADL comparison overloads." + cppEnumDiscoveryScope + cppEnumOperationsScope + cppNativeTypeModuleScope + cppEnumContainerScope + cppEnumOrderingScope + cppEnumMapKeyScope + cppEnumFlagsScope + cppEnumOwnerScope + cppEnumLifetimeScope + cppEnumBitScope + cppEnumAggregateScope + cppAutomaticEnumScope

const cppEnumAggregateScope = " Scoped enum types retain their identity in native struct fields, inline array members and local native unions. The generated code matches handwritten C++ for initialization, assignment, copies, and native layout. Type-based alignment requests preserve header dependencies."
const cppAutomaticEnumScope = " Project-registered headers resolve named scoped enum types and by-value enum functions through import cpp. Source aliases, module re-exports and C++ namespace using declarations preserve the Clang-resolved enum identity and underlying type. Namespace re-exports also resolve C++ enum aliases declared by using or typedef. Derived classes and their public aliases can expose base scoped enums, including class using selections and class-qualified function signatures. Unambiguous re-exported C++ functions preserve scoped enum identity and const-reference passing using their resolved function types without a separate enum import. Explicit signatures select re-exported enum overloads by canonical type and passing mode, including adjacent scalar overloads. Automatic imports from different headers share a scoped enum when Clang observes the same definition and values or a shared forward declaration with a unique observed definition. EnumName.Member emits the original C++ enumerator, including in module constants, aggregate initialization and static assertions. Discovery checks the member name and native compilation guards against macro substitution."

func cppAutomaticEnumEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/unscoped_enums_test.go", "TestCPPFrontendUnscopedEnums"},
		{"internal/cppfrontendtest/unscoped_enums_test.go", "TestCPPFrontendUnscopedEnumRejections"},
		{"internal/cppfrontendtest/native_enum_alias_exports_test.go", "TestCPPFrontendNativeEnumAliasExports"},
		{"internal/cppfrontendtest/native_enum_alias_exports_test.go", "TestCPPFrontendNativeEnumAliasExportsRejections"},
		{"internal/cppfrontendtest/native_enum_forward_test.go", "TestCPPFrontendNativeEnumForward"},
		{"internal/cppfrontendtest/native_enum_forward_test.go", "TestCPPFrontendNativeEnumForwardRejections"},
		{"internal/cppfrontendtest/native_enum_headers_test.go", "TestCPPFrontendNativeEnumHeaders"},
		{"internal/cppfrontendtest/native_enum_headers_test.go", "TestCPPFrontendNativeEnumHeadersRejections"},
		{"internal/cppfrontendtest/native_enum_using_test.go", "TestCPPFrontendNativeEnumUsing"},
		{"internal/cppfrontendtest/native_enum_using_test.go", "TestCPPFrontendNativeEnumUsingRejections"},
		{"internal/cppfrontendtest/native_enum_member_values_test.go", "TestCPPFrontendNativeEnumMemberValues"},
		{"internal/cppfrontendtest/native_enum_member_values_test.go", "TestCPPFrontendNativeEnumMemberRejections"},
		{"internal/cppfrontendtest/automatic_enum_imports_test.go", "TestCPPFrontendAutomaticEnumImports"},
		{"internal/cppfrontendtest/automatic_enum_imports_test.go", "TestCPPFrontendAutomaticEnumImportRejections"},
		{"internal/cppfrontendtest/native_inherited_enums_test.go", "TestCPPFrontendNativeInheritedEnums"},
		{"internal/cppfrontendtest/native_enum_signatures_test.go", "TestCPPFrontendNativeEnumSignatures"},
		{"internal/cppfrontendtest/native_enum_overloads_test.go", "TestCPPFrontendNativeEnumOverloads"},
	}
}

func cppNativeEnumEvidence() []backendEvidence {
	result := append(cppAutomaticEnumEvidence(), []backendEvidence{
		{"internal/cppfrontendtest/native_enums_test.go", "TestCPPFrontendNativeEnums"},
		{"internal/cppfrontendtest/native_enums_validation_test.go", "TestCPPFrontendNativeEnumsRejections"},
		{"internal/cppfrontendtest/native_enums_validation_test.go", "TestCPPFrontendNativeEnumsCompilerMemory"},
		{"internal/cppfrontendtest/native_enums_integration_test.go", "TestCPPFrontendNativeEnumsModules"},
		{"internal/cppfrontendtest/native_enums_integration_test.go", "TestCPPFrontendNativeEnumsLibrary"},
		{"internal/cppfrontendtest/native_enums_integration_test.go", "TestCPPFrontendNativeEnumsCLI"},
		{"internal/cppfrontendtest/native_enums_traits_test.go", "TestCPPFrontendNativeEnumsTraits"},
		{"internal/cppfrontendtest/native_enums_traits_test.go", "TestCPPFrontendNativeEnumsLaterHeader"},
		{"internal/cppfrontendtest/native_enums_layout_test.go", "TestCPPFrontendNativeEnumsLayoutOnly"},
	}...)
	result = append(result, cppEnumDiscoveryEvidence()...)
	result = append(result, cppEnumOperationsEvidence()...)
	result = append(result, cppNativeTypeModuleEvidence()...)
	result = append(result, cppEnumContainerEvidence()...)
	result = append(result, cppEnumOrderingEvidence()...)
	result = append(result, cppEnumMapKeyEvidence()...)
	result = append(result, cppEnumFlagsEvidence()...)
	result = append(result, cppEnumOwnerEvidence()...)
	result = append(result, cppEnumLifetimeEvidence()...)
	result = append(result, cppEnumBitEvidence()...)
	result = append(result,
		backendEvidence{"internal/cppfrontendtest/native_enum_aggregates_test.go", "TestCPPFrontendNativeEnumAggregates"},
		backendEvidence{"internal/cppfrontendtest/native_enum_aggregates_test.go", "TestCPPFrontendNativeEnumAggregateRejections"},
		backendEvidence{"internal/cppfrontendtest/native_enum_aggregates_test.go", "TestCPPFrontendNativeEnumAlignmentDependency"},
	)
	return result
}

func connectCPPSourceNativeEnums(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-functions" {
			continue
		}
		rows[i].Scope += cppNativeEnumScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/native_enums.cpp", "frontend/cpp/native_enums.hpp", "frontend/cpp/native_enum_flags.cpp")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_enums.go", "internal/cppbindings/automatic_enums.go", "internal/cppbindings/discovery_using_enums.go", "internal/cppbindings/discovery_using_enum_aliases.go", "internal/cppbindings/automatic_enum_identity.go", "frontend/cpp/parser.cpp")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_class_signature_types.go")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_using_enum_signatures.go")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_using_enum_overloads.go")
		rows[i].Evidence = append(rows[i].Evidence, cppNativeEnumEvidence()...)
	}
}
