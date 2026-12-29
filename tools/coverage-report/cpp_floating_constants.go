package main

func connectCPPSourceFloatingConstants(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "floating-point", "constants", "global-initialization", "numeric-operations", "multiple-results", "aggregates", "arrays", "named-types", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Module float32/float64 constants support finite decimal literals, scalar conversion and bitCast, arithmetic, comparisons, classification, rounding, neighboring values, roots, and selected trigonometric, hyperbolic, exponential and logarithmic functions. Folded elementary functions use the compiler host's C++ math library. Floating results retain their width and cover negative zero, subnormals, infinities and NaNs. Constants compose with modules, defaults, fixed arrays, records, tuples, pure shape expressions and integer-only freestanding output. User-defined calls, byte-array floating bit casts and arbitrary constexpr execution remain outside this folding subset. The checker requires IEEE binary32/binary64, round-to-nearest and gradual underflow. Arithmetic NaN payloads remain unspecified."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_floating.cpp", "frontend/cpp/constant_floating.hpp", "frontend/cpp/constant_floating_math.cpp", "frontend/cpp/constant_floating_values.cpp", "frontend/cpp/constant_floating_values.hpp", "frontend/cpp/constant_evaluation.cpp", "frontend/cpp/module_constants.cpp", "frontend/cpp/constant_aggregates.cpp", "frontend/cpp/constant_bounds.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/floating_constants_test.go", "TestCPPFrontendFloatingConstants"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_test.go", "TestCPPFrontendFloatingConstantsFreestanding"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantShapes"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantRejections"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantScalarBoundary"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendConstantBitCastNative"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantsModules"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantsCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/floating_math_constants_test.go", "TestCPPFrontendFloatingMathConstants"},
			backendEvidence{"internal/cppfrontendtest/floating_math_constants_test.go", "TestCPPFrontendFloatingMathConstantExtent"},
			backendEvidence{"internal/cppfrontendtest/floating_math_constants_test.go", "TestCPPFrontendFloatingMathConstantRejections"},
			backendEvidence{"internal/cppfrontendtest/floating_elementary_test.go", "TestCPPFrontendFloatingElementaryFunctions"})
	}
}
