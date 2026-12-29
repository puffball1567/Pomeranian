package main

import "strings"

const cppFixedRestScope = " Fixed-array rest spreads provide their exact element type as generic inference evidence, including typed zero-length arrays and fixed-array-producing calls. Evidence overrides a default type argument while untyped empty spreads remain non-evidence. Non-generic function/static/instance rest overload selection accepts fixed spreads only for exact element-type matches, without numeric conversion, result ranking or fixed-over-rest priority. Existing checked-value staging preserves once-only source evaluation before ordinary fixed/dynamic concatenation. A 64-pair twelve-type handwritten-Go matrix compares thirteen full owning arrays and two metrics per family across named/module/local/static/forwarded calls and source reexports. Additional nested fixed arrays, records, callbacks, traces and scalar library clients retain value copies and cleanup. New generic overloads, fixed-slot spreading, unproved symbolic storage and bounded/freestanding packs remain excluded; no KIR opcode or allocator policy changes."

func cppFixedRestEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/fixed_rest_library_test.go", "TestCPPFrontendFixedRestLibrary"},
		{"internal/cppfrontendtest/fixed_rest_test.go", "TestCPPFrontendFixedRest"},
		{"internal/cppfrontendtest/fixed_rest_integration_test.go", "TestCPPFrontendFixedRestCLI"},
		{"internal/cppfrontendtest/fixed_rest_integration_test.go", "TestCPPFrontendFixedRestEffects"},
		{"internal/cppfrontendtest/fixed_rest_integration_test.go", "TestCPPFrontendFixedRestShapes"},
		{"internal/cppfrontendtest/fixed_rest_validation_test.go", "TestCPPFrontendFixedRestRejections"},
		{"internal/cppfrontendtest/fixed_rest_validation_test.go", "TestCPPFrontendFixedRestCompilerMemory"},
		{"internal/cppfrontendtest/fixed_rest_validation_test.go", "TestCPPFrontendFixedRestFreestanding"},
	}
}
func connectCPPSourceFixedRest(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "variadics", "portable-generics", "direct-functions", "methods", "arrays", "slices", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppFixedRestScope
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "general fixed-array inference or fixed-argument spread expansion", "fixed-argument spread expansion")
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/rest_inference.cpp", "frontend/cpp/rest_overloads.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppFixedRestEvidence()...)
	}
}
