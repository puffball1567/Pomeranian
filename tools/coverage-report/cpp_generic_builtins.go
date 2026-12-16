package main

const cppGenericBuiltinScope = " Function-aware builtin validation admits min/max under integer/signedInteger/unsignedInteger/number/floating constraints, five rounding/absolute functions and four predicates under floating, and population counts and leading/trailing zero and one counts under unsignedInteger. Sixteen builtins retain matching types, IEEE extrema/zero rules, ties-away rounding and unsigned widths after C++ instantiation. Context-free/insufficient constraints, unresolved typed literals, unrelated metadata and builtin type arguments reject. Integer-only generic extrema avoid the floating profile guard; floating-capable declarations retain it. No opcode, runtime type dictionary, boxed numeric value or ownership exemption is introduced."

func connectCPPGenericBuiltins(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "floating-point":
		default:
			continue
		}
		rows[i].Scope += cppGenericBuiltinScope
		rows[i].Scope += " The generated integer, signedInteger and unsignedInteger constraints use the fixed-width native aliases and reject bool and distinct character types. Number, ordered and comparable reuse the same integer families."
		if source {
			rows[i].Scope += " A 2,102-group ten-type matrix compares 25 extrema per integer, 27 results/four predicates per float width, and ten bit counts per unsigned width with handwritten Go; NaN outputs use classification and other bits match exactly. Defaults, concrete contextual callbacks, fixed arrays and re-exports compose. Native traces check min/max actuals and bit operands as 123, math/predicates as 123456789, and zero calls on unreached branches. Generic record declarations and unresolved sibling-effect trees retain their limits."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/minmax.cpp", "frontend/cpp/floating_math.cpp", "frontend/cpp/floating_classification.cpp", "frontend/cpp/scalar_types.cpp", "frontend/cpp/check.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_builtins_test.go", "TestCPPFrontendGenericBuiltins"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/fixed_width_templates_test.go", "TestCPPFrontendFixedWidthTemplates"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/minmax.go", "kir/floating_math.go", "kir/floating_classification.go", "kir/bit_count.go", "kir/validate_expression.go", "kir/emit_cpp.go", "kir/scalar_constraints_cpp.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_builtins_test.go", "TestGenericBuiltinContextsAndTransport"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/emit_test.go", "TestPortableIntegerConstraintGenerics"})
		}
	}
}
