package main

const cppNativeOperatorsScope = " Reviewed native member bindings select canonical operator names directly, including arithmetic/comparison, call/index, mutation, prefix/postfix and explicit bool conversion forms under the existing scalar/enum/owner signature profile. Exact member-pointer types preserve constness, &/&& qualifiers, noexcept, borrowed/consuming arguments and automatic owner results. Clang header discovery accepts public nontemplate operators with explicit signatures for overloads; concrete operator() template specializations use structured catalogs. Deleted declarations reject during discovery. Inherited member operators support class aliases, visible overloads and public using re-exports. Implicit assignment hides base assignment operators during lookup and remains under the native owner contract. Source helper borrow/mutation/consume inference, full Go/native C++ values and resource/move traces provide evidence. Direct std::bitset<64> constructor/operator/count bindings require no custom header or forwarding function. Named imports are explicit calls: native logical operators do not create source short-circuit syntax, synthesized != is not a declared member, and native infix syntax, ADL lookup, general conversions/reference results and automatic operator-template discovery remain separate work." + cppNativeScalarConversionsScope + cppNativeReferenceResultsScope

func cppNativeOperatorsEvidence() []backendEvidence {
	return append([]backendEvidence{
		{"internal/cppfrontendtest/native_operators_stdlib_test.go", "TestCPPFrontendNativeOperatorStandardLibrary"},
		{"internal/cppfrontendtest/native_operators_test.go", "TestCPPFrontendNativeOperators"},
		{"internal/cppfrontendtest/native_operators_test.go", "TestCPPFrontendNativeOperatorCLI"},
		{"internal/cppfrontendtest/native_operators_reference_test.go", "TestCPPFrontendNativeOperatorReference"},
		{"internal/cppfrontendtest/native_operators_reference_test.go", "TestCPPFrontendNativeOperatorCompositions"},
		{"internal/cppfrontendtest/native_operators_validation_test.go", "TestCPPFrontendNativeOperatorRejections"},
		{"internal/cppfrontendtest/native_operators_validation_test.go", "TestCPPFrontendNativeOperatorDiscoveryGuards"},
		{"internal/cppfrontendtest/native_operators_validation_test.go", "TestCPPFrontendNativeOperatorSignatureGuards"},
		{"internal/cppfrontendtest/native_inherited_operators_test.go", "TestCPPFrontendNativeInheritedOperators"},
	}, append(cppNativeScalarConversionsEvidence(), cppNativeReferenceResultsEvidence()...)...)
}
func connectCPPSourceNativeOperators(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases", "returns":
		default:
			continue
		}
		rows[i].Scope += cppNativeOperatorsScope
		if rows[i].ID == "cpp-foreign-functions" || rows[i].ID == "cpp-foreign-objects" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_scalar_conversions.go", "internal/cppbindings/discovery_member_lookup.go", "internal/cppbindings/discovery_query_aliases.go", "internal/cppbindings/discovery_reference_results.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, cppNativeOperatorsEvidence()...)
	}
}
