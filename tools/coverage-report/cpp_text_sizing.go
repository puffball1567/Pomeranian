package main

func connectCPPSourceTextSizing(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "methods", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Byte-string repeatBytes, padStartBytes and padEndBytes are checked methods and std/text exports. A caller-specified int64 output byte limit is checked before result storage grows. Tests compare raw bytes, checked status, overflow boundaries and operand evaluation order against handwritten C++."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/text_sizing.cpp", "frontend/cpp/source_stdlib_text.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/text_sizing_test.go", "TestCPPFrontendTextSizing"})
	}
}
