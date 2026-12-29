package main

const cppTextBase64Scope = " Byte strings expose checked encodeBase64/decodeBase64 and unpadded encodeBase64Url/decodeBase64Url methods, also exported by std/text. Encoders check output capacity and int64 length before arithmetic/allocation; decoders strictly validate alphabet, padding, length and zero unused tail bits before allocating, with no partial output. Whitespace, mixed alphabets and noncanonical tails are rejected; empty inputs succeed. Automatically owned {ok,value:string} records compose with aliases, typed function references, callbacks, containers, nominal value classes and exact generic copies. Receiver effects run once and declared extension priority remains intact. Saved builtin method references, optional/explicit-type builtin calls and allocating freestanding usage remain rejected."

func connectCPPSourceTextBase64(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "methods", "aggregates", "standard-library", "direct-functions", "closures-function-values", "arrays", "maps":
		default:
			continue
		}
		rows[i].Scope += cppTextBase64Scope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/text_base64.cpp", "frontend/cpp/source_stdlib_text.cpp", "frontend/cpp/strings.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/text_base64_test.go", "TestCPPFrontendTextBase64"})
	}
}
