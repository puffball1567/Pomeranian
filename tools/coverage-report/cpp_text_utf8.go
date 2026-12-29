package main

func connectCPPSourceTextUTF8(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "methods", "aggregates", "standard-library", "direct-functions", "closures-function-values", "arrays":
		default:
			continue
		}
		rows[i].Scope += " Byte strings have explicit strict UTF-8 validation, scalar counting, decoding to owning uint32 code points and encoding from fixed/owning uint32 arrays, plus four std/text wrappers. Malformed text, surrogates, out-of-range values and output-capacity overflow return false/empty checked results without partial data. Encoding/decoding validate before output allocation; one read-only operand is evaluated once. Byte length/indexing, arbitrary string bytes and ASCII APIs retain their meanings. Exhaustive two-byte inputs, Unicode scalar values, malformed boundary forms, source-order effects, owning copies and native/normal-error memory paths have independent Go models. This adds no normalization, grapheme/UTF-16 indexing, replacement decoding, locale/case-folding or JavaScript compatibility."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/text_utf8.cpp", "frontend/cpp/text_utf8.hpp", "frontend/cpp/source_stdlib_text.cpp", "frontend/cpp/strings.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Scope += " Checked utf8CodePointAt and sliceUtf8CodePoints use zero-based int64 positions and half-open ranges. Both validate the complete string. Scalar access reads without output allocation and slicing copies only the selected bytes. Methods and typed std/text wrappers have independent Go comparisons across all two-byte strings, mixed-width scalar boundaries, malformed suffixes and extreme indices."
		rows[i].Scope += " indexOfUtf8 and lastIndexOfUtf8 validate both operands and return first or last exact matches as zero-based scalar positions. A valid miss returns -1. Empty needles select the first or final scalar boundary. Independent Go comparisons cover both directions, overlapping matches and malformed input on method and std/text surfaces."
		rows[i].Scope += " splitUtf8 and splitNUtf8 validate both operands and return owning string arrays. Empty separators split on scalar boundaries. An int64 cap preserves the remaining bytes in the final field, including for empty separators. Independent Go comparisons cover complete field arrays, separator boundaries, malformed input, signed limits and operand effects."
		rows[i].Scope += " replaceUtf8 and replaceAllUtf8 validate the full text, needle and literal replacement, then return independently owned checked strings. Empty needles insert at scalar boundaries. Nonempty matches use the shared byte replacement builder, with exact output sizing checked before allocation. Go comparisons cover complete output bytes, overlapping candidates, malformed operands, evaluation order and arbitrary-precision capacity arithmetic."
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/text_utf8_test.go", "TestCPPFrontendTextUTF8Transport"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_test.go", "TestCPPFrontendTextUTF8"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_integration_test.go", "TestCPPFrontendTextUTF8Shapes"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_integration_test.go", "TestCPPFrontendTextUTF8Effects"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_integration_test.go", "TestCPPFrontendTextUTF8CLI"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_library_test.go", "TestCPPFrontendTextUTF8Library"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_validation_test.go", "TestCPPFrontendTextUTF8Rejections"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_validation_test.go", "TestCPPFrontendTextUTF8CompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_access_test.go", "TestCPPFrontendTextUTF8Access"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_access_test.go", "TestCPPFrontendTextUTF8AccessEffects"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_access_test.go", "TestCPPFrontendTextUTF8AccessCLI"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_access_validation_test.go", "TestCPPFrontendTextUTF8AccessRejections"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_access_validation_test.go", "TestCPPFrontendTextUTF8AccessCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_search_test.go", "TestCPPFrontendTextUTF8Search"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_search_test.go", "TestCPPFrontendTextUTF8SearchEffects"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_search_test.go", "TestCPPFrontendTextUTF8SearchCLI"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_search_validation_test.go", "TestCPPFrontendTextUTF8SearchRejections"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_search_validation_test.go", "TestCPPFrontendTextUTF8SearchCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_split_test.go", "TestCPPFrontendTextUTF8Split"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_split_test.go", "TestCPPFrontendTextUTF8SplitEffects"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_split_test.go", "TestCPPFrontendTextUTF8SplitCLI"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_split_validation_test.go", "TestCPPFrontendTextUTF8SplitRejections"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_split_validation_test.go", "TestCPPFrontendTextUTF8SplitCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_replace_test.go", "TestCPPFrontendTextUTF8Replace"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_replace_test.go", "TestCPPFrontendTextUTF8ReplaceEffects"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_replace_test.go", "TestCPPFrontendTextUTF8ReplaceCLI"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_replace_size_test.go", "TestCPPFrontendTextUTF8ReplaceSize"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_replace_validation_test.go", "TestCPPFrontendTextUTF8ReplaceRejections"},
			backendEvidence{"internal/cppfrontendtest/text_utf8_replace_validation_test.go", "TestCPPFrontendTextUTF8ReplaceCompilerMemory"})
	}
}
