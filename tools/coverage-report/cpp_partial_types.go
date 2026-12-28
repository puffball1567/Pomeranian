package main

const cppPartialTypesScope = " A leading explicit type-argument prefix may retain unresolved required parameters for inference from checked operands or a complete function-value annotation. Explicit selections stay fixed, earlier operands can context-type later arrays/callbacks, and missing inference still rejects without direct-call result inference. Fully resolved explicit/default calls and references keep their established default selection; if required slots remain unresolved, deduction precedes fallback defaults. Named/module-arrow/static/instance/rest calls, typed or receiver-resolved bound references, lexical forwarding and source reexports share ordinary constraint and recursive copy checks. This adds no polymorphic runtime function value, KIR opcode/schema, allocation mode or public native template API."

func cppPartialTypesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/partial_types_integration_test.go", "TestCPPFrontendPartialTypesPrefix"},
		{"internal/cppfrontendtest/partial_types_test.go", "TestCPPFrontendPartialTypes"},
		{"internal/cppfrontendtest/partial_types_integration_test.go", "TestCPPFrontendPartialTypesEffects"},
		{"internal/cppfrontendtest/partial_types_integration_test.go", "TestCPPFrontendPartialTypesShapes"},
		{"internal/cppfrontendtest/partial_types_integration_test.go", "TestCPPFrontendPartialTypesCLI"},
		{"internal/cppfrontendtest/partial_types_library_test.go", "TestCPPFrontendPartialTypesLibrary"},
		{"internal/cppfrontendtest/partial_types_validation_test.go", "TestCPPFrontendPartialTypesRejections"},
		{"internal/cppfrontendtest/partial_types_validation_test.go", "TestCPPFrontendPartialTypesCompilerMemory"},
		{"internal/cppfrontendtest/partial_types_validation_test.go", "TestCPPFrontendPartialTypesLegacy"},
	}
}
func connectCPPSourcePartialTypes(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "closures-function-values", "methods", "variadics", "source-module-imports", "arrays", "slices":
		default:
			continue
		}
		rows[i].Scope += cppPartialTypesScope
		rows[i].Scope += " A 64-pair twelve-family handwritten-Go matrix compares six complete arrays, eight scalar/string values and two metrics per family. Fixed arrays, contextual literals/callbacks, partial function references, bound receiver deduction, owning records and result-only callback contexts have independent checks. Source-order traces, concrete scalar clients and compiler failure paths retain native/static memory gates."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/generic_argument_context.cpp", "frontend/cpp/generic_argument_context.hpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/type_parameter_defaults.hpp", "frontend/cpp/generic_function_values.cpp", "frontend/cpp/generic_bound_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppPartialTypesEvidence()...)
	}
}
