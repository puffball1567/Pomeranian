package main

const cppMethodOverloadInferenceScope = " Immediate array callbacks select direct class/extension method groups containing generics by receiver, element, optional int64 index, constraints and once-checked reduction seed evidence. Deduction is followed by exact specialized parameter matching; dependent defaults and explicit prefixes retain established policy. Selection requires one candidate without result-context, declaration-order or generic/non-generic tie breaking. Borrowed owning receivers and independent copy-value receivers keep their existing transport. Ordinary calls/saved generic method overloads, generic free/static overload groups and rest callbacks remain separate profiles."

func cppMethodOverloadInferenceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/method_overload_inference_00_preflight_test.go", "TestCPPFrontendMethodOverloadInferencePreflight"},
		{"internal/cppfrontendtest/method_overload_inference_contracts_test.go", "TestCPPFrontendMethodOverloadInferenceContracts"},
		{"internal/cppfrontendtest/method_overload_inference_constraints_test.go", "TestCPPFrontendMethodOverloadInferenceConstraintKinds"},
		{"internal/cppfrontendtest/method_overload_inference_adapters_test.go", "TestCPPFrontendMethodOverloadInferenceRetainedAdapters"},
		{"internal/cppfrontendtest/method_overload_inference_test.go", "TestCPPFrontendMethodOverloadInference"},
		{"internal/cppfrontendtest/method_overload_inference_validation_test.go", "TestCPPFrontendMethodOverloadInferenceShapes"},
		{"internal/cppfrontendtest/method_overload_inference_validation_test.go", "TestCPPFrontendMethodOverloadInferenceRejections"},
		{"internal/cppfrontendtest/method_overload_inference_validation_test.go", "TestCPPFrontendMethodOverloadInferenceAllocations"},
		{"internal/cppfrontendtest/method_overload_inference_validation_test.go", "TestCPPFrontendMethodOverloadInferenceCompilerMemory"},
		{"internal/cppfrontendtest/method_overload_inference_cli_test.go", "TestCPPFrontendMethodOverloadInferenceCLI"},
	}
}

func connectCPPSourceMethodOverloadInference(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppMethodOverloadInferenceScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_method_overload_inference.cpp", "frontend/cpp/value_methods.cpp", "frontend/cpp/class_generic_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppMethodOverloadInferenceEvidence()...)
	}
}
