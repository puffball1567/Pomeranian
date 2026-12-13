package main

const cppGenericLoopScope = " Generic while/for and array snapshot iteration admit recursively copyable value shapes proven by integer/signedInteger/unsignedInteger/comparable constraints. Comparable includes owning byte strings and comparable fixed-array/record string storage with typed value equality. All 12 dynamic scalar/string element families support constrained iteration, copy, equality-count, indexed let bindings, snapshot mutation, nested/labeled jumps, early return and constraint-preserving forwarding. Eight integer widths support while/for/fixed-array accumulators. Generic loop arguments still exclude unconstrained parameters, move-only owners, shared handles, tasks and references."

func cppGenericLoopEvidence() []backendEvidence {
	return []backendEvidence{
		{"kir/generic_loops_test.go", "TestGenericLoopConstraintSafety"},
		{"kir/generic_loops_test.go", "TestGenericLoopModuleTransport"},
		{"kir/generic_loops_test.go", "TestComparableStringValueShapes"},
		{"kir/generic_string_sequence_test.go", "TestGenericStringValueSequencing"},
		{"internal/cppfrontendtest/generic_loop_test.go", "TestCPPFrontendGenericLoopDifferential"},
		{"internal/cppfrontendtest/generic_loop_integration_test.go", "TestCPPFrontendGenericLoopModules"},
		{"internal/cppfrontendtest/generic_loop_integration_test.go", "TestCPPFrontendGenericLoopLibrary"},
		{"internal/cppfrontendtest/generic_loop_validation_test.go", "TestCPPFrontendGenericLoopCompilerMemory"},
		{"internal/cppfrontendtest/generic_loop_validation_test.go", "TestCPPFrontendGenericLoopRejections"},
		{"internal/cppfrontendtest/generic_loop_validation_test.go", "TestGenericLoopOracleCorpus"},
	}
}

func connectCPPSourceGenericLoops(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "for-loops", "while-loops", "portable-generics":
			rows[i].Scope += cppGenericLoopScope
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/range_lower.cpp", "frontend/cpp/range_access.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppGenericLoopSourceEvidence()...)
			if rows[i].ID == "while-loops" || rows[i].ID == "for-loops" {
				rows[i].Remaining = "Generic loop arguments without a structural copy proof; general guaranteed-return analysis."
			}
		}
	}
}

func cppGenericLoopSourceEvidence() []backendEvidence {
	var evidence []backendEvidence
	for _, item := range cppGenericLoopEvidence() {
		if item.Path == "kir/generic_loops_test.go" || item.Path == "kir/generic_string_sequence_test.go" {
			continue
		}
		evidence = append(evidence, item)
	}
	return evidence
}

func connectCPPBackendGenericLoops(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "for-loops", "while-loops", "portable-generics":
			rows[i].Scope += cppGenericLoopScope
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_loops.go", "kir/value_storage.go", "kir/validate_statements.go", "kir/foreign_effects.go")
			rows[i].Evidence = append(rows[i].Evidence, cppGenericLoopEvidence()...)
			if rows[i].ID == "while-loops" || rows[i].ID == "for-loops" {
				rows[i].Remaining = "Generic loop arguments without a structural copy proof; checked-Go source connection and general guaranteed-return analysis."
			}
		}
	}
}
