package main

import "strings"

const cppRestArrowScope = " Module-declared const arrows, including generic and anonymous default-export arrows, collect homogeneous rest arguments into independent owning Arrays. Existing fixed/default argument adapters, mixed Array spreads, inference/default type arguments, recursion, saved immutable references, void optional calls and source reexports share ordinary rest packing. A frontend declaration marker distinguishes module arrows from lifted local lambdas without making arrow overload groups eligible. A 64-pair twelve-type handwritten-Go matrix compares twelve complete owning arrays and four metrics per family; separate traces check once-only operand/default/spread order. No new KIR opcode, native ellipsis, runtime callable object or memory policy is introduced. Escaping local rest lambdas, plain Array-typed rest pointers, mutable/escaping rest values, public native rest ABI and bounded/freestanding packs remain excluded."

func cppRestArrowEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/rest_arrows_test.go", "TestCPPFrontendRestArrows"},
		{"internal/cppfrontendtest/rest_arrows_integration_test.go", "TestCPPFrontendRestArrowsCLI"},
		{"internal/cppfrontendtest/rest_arrows_integration_test.go", "TestCPPFrontendRestArrowsEquivalentIR"},
		{"internal/cppfrontendtest/rest_arrows_integration_test.go", "TestCPPFrontendRestArrowsEffects"},
		{"internal/cppfrontendtest/rest_arrows_library_test.go", "TestCPPFrontendRestArrowsLibrary"},
		{"internal/cppfrontendtest/rest_arrows_validation_test.go", "TestCPPFrontendRestArrowsRejections"},
		{"internal/cppfrontendtest/rest_arrows_validation_test.go", "TestCPPFrontendRestArrowsBoundaries"},
		{"internal/cppfrontendtest/rest_arrows_validation_test.go", "TestCPPFrontendRestArrowsCompilerMemory"},
	}
}
func connectCPPSourceRestArrows(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "variadics", "direct-functions", "portable-generics", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppRestArrowScope
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "arrow rest declarations", "local-arrow rest declarations")
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/variadics.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/syntax.hpp")
		rows[i].Evidence = append(rows[i].Evidence, cppRestArrowEvidence()...)
	}
}
