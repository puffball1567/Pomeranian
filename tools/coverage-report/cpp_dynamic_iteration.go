package main

const cppDynamicIterationScope = " Concrete scalar/string Array<T> values support snapshot for-of loops and indexed .entries() loops with independent let bindings, once-evaluated inputs, empty input, nested/labeled break/continue and early return. Guarded iteration lowers to ordinary checked dynamic reads, not user-accessible unchecked indexing. concat accepts 2..64 same-element Arrays with contextual literal operands, generic wrappers and independent copied results; effectful inputs complete once left-to-right with borrow/consume validation. Unconstrained and resource-bearing generic loop backedges remain rejected."

func cppDynamicIterationEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/dynamic_iteration_test.go", "TestCPPFrontendDynamicIterationDifferential"},
		{"internal/cppfrontendtest/dynamic_iteration_integration_test.go", "TestCPPFrontendDynamicIterationModules"},
		{"internal/cppfrontendtest/dynamic_iteration_integration_test.go", "TestCPPFrontendDynamicIterationLibrary"},
		{"internal/cppfrontendtest/dynamic_iteration_validation_test.go", "TestCPPFrontendDynamicIterationCompilerMemory"},
		{"internal/cppfrontendtest/dynamic_iteration_validation_test.go", "TestCPPFrontendDynamicIterationRejections"},
	}
}

func connectCPPSourceDynamicIteration(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "for-loops" {
			continue
		}
		rows[i].Scope += cppDynamicIterationScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/range_access.cpp", "frontend/cpp/range_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicIterationEvidence()...)
		if rows[i].ID == "for-loops" {
			rows[i].Remaining = "Generic loop arguments without a structural copy proof; general guaranteed-return analysis."
		}
	}
}
