package main

const cppStringAppendScope = " Whole-string self-concatenation reuses std::string::append only when the suffix is independently read-only, does not reference the destination and the destination is a local or value parameter. Self/slice reads, calls and unknown operations, alternate destinations, general expression trees and borrowed/consuming parameters retain snapshot assignment. The optimization changes only C++ lowering, not KIR semantics/schema or caller-owned values. Full-byte tests cover ordinary/loop/shadowed appends and self/effectful fallbacks; no runtime throughput or bounded-allocation claim is inferred."

func connectCPPStringAppend(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "strings" {
			continue
		}
		rows[i].Scope += cppStringAppendScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_stdlib_text.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/string_append.go", "kir/emit_cpp_statement.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/string_append_test.go", "TestCPPStringAppendAssignments"}, backendEvidence{"kir/string_append_test.go", "TestCPPStringAppendTransport"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/text_builders_test.go", "TestCPPFrontendTextBuilders"})
	}
}
