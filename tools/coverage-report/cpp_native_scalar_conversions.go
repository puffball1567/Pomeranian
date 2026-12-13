package main

const cppNativeScalarConversionsScope = " Native scalar conversion members cover bool, all eight fixed-width integers, float and double through canonical operator names and ordinary named imports. Target Clang probes match typedef/alias spellings to exact scalar identities; qualified scalar types do not split the receiver name. Contracts require one receiver, the exact scalar result and no explicit template arguments. Readonly/mutable and &/&& receiver contracts preserve borrowing, mutation, consumption and automatic destruction. Derived receivers support inherited and using-re-exported conversions with an accessible, unambiguous base subobject. Target-specific lookup and exact member pointers preserve hiding and receiver overloads. Complete Go/native C++ values, floating bit patterns, lifecycle counters, selected public wrappers and direct C++20 std::chrono::month conversion provide executable evidence. Implicit source coercion, arbitrary native conversion targets, pointers/references and conversion-template selection remain separate work."

func cppNativeScalarConversionsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_scalar_conversions_test.go", "TestCPPFrontendNativeScalarConversions"},
		{"internal/cppfrontendtest/native_scalar_conversions_integration_test.go", "TestCPPFrontendNativeScalarConversionCLI"},
		{"internal/cppfrontendtest/native_scalar_conversions_integration_test.go", "TestCPPFrontendNativeScalarConversionLibrary"},
		{"internal/cppfrontendtest/native_scalar_conversions_stdlib_test.go", "TestCPPFrontendNativeScalarConversionStandardLibrary"},
		{"internal/cppfrontendtest/native_scalar_conversions_validation_test.go", "TestCPPFrontendNativeScalarConversionRejections"},
		{"internal/cppfrontendtest/native_scalar_conversions_validation_test.go", "TestCPPFrontendNativeScalarConversionDiscoveryGuards"},
		{"internal/cppfrontendtest/native_inherited_conversions_test.go", "TestCPPFrontendNativeInheritedConversions"},
	}
}
