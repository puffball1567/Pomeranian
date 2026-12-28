package main

import "strings"

const cppLocalRestScope = " Local arrows admit typed rest parameters for immediate calls and inferred immutable saved bindings, including capture-free and scope-bound immutable captures. Aliases, nested captured callables, supplied/omitted fixed defaults, empty/mixed spreads, context-typed fixed-array spreads and void optional calls retain lexical type arguments and source packing. Default-adapter arity subtracts the hidden capture prefix; caller-visible slots keep their original positions. Every inherited symbolic type argument still needs the ordinary copy proof. A 64-pair twelve-type handwritten-Go matrix compares twelve complete owning arrays and three metrics per family, with one/two captures, shadowing and independent updates; separate traces and scalar library clients check ordering and cleanup. No new KIR opcode, runtime closure allocation or manual lifetime mode is added. New generic lists on local arrows, mutable/resource captures, escaping rest values, general Array-typed rest pointers and direct variadic collection callbacks remain rejected; bounded/freestanding rest allocation stays excluded."

func cppLocalRestEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/local_rest_test.go", "TestCPPFrontendLocalRest"},
		{"internal/cppfrontendtest/local_rest_integration_test.go", "TestCPPFrontendLocalRestCLI"},
		{"internal/cppfrontendtest/local_rest_integration_test.go", "TestCPPFrontendLocalRestEffects"},
		{"internal/cppfrontendtest/local_rest_library_test.go", "TestCPPFrontendLocalRestLibrary"},
		{"internal/cppfrontendtest/local_rest_validation_test.go", "TestCPPFrontendLocalRestRejections"},
		{"internal/cppfrontendtest/local_rest_validation_test.go", "TestCPPFrontendLocalRestCompilerMemory"},
		{"internal/cppfrontendtest/local_rest_validation_test.go", "TestCPPFrontendLocalRestFreestanding"},
	}
}
func connectCPPSourceLocalRest(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "variadics", "direct-functions", "portable-generics", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppLocalRestScope
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "local-arrow rest declarations", "escaping/mutable local-rest environments")
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "fixed-array or fixed-argument spread expansion", "general fixed-array inference or fixed-argument spread expansion")
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/syntax.hpp", "frontend/cpp/variadics.cpp", "frontend/cpp/variadics.hpp", "frontend/cpp/check.cpp", "frontend/cpp/capture_lower.cpp", "frontend/cpp/callable_defaults.cpp", "frontend/cpp/optional_source_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppLocalRestEvidence()...)
	}
}
