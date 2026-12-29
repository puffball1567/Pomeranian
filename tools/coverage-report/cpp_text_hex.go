package main

const cppTextHexScope = " Byte strings expose checked encodeHex/decodeHex methods and std/text exports, with int64-safe encoded length checks, lowercase canonical encoding, case-insensitive strict decoding, no whitespace/prefix coercion and no partial result on failure. Empty inputs succeed. Automatically owned {ok,value:string} records compose with arrays, Maps, callbacks, aliases, exact generic copies and public string/scalar wrappers. Receiver evaluation occurs once; existing extension lookup and literal selectors apply. Stored/optional/explicit-type builtin method calls and allocating freestanding usage remain rejected."

func connectCPPSourceTextHex(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "methods", "aggregates", "standard-library", "direct-functions", "closures-function-values", "arrays", "maps":
		default:
			continue
		}
		rows[i].Scope += cppTextHexScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/text_hex.cpp", "frontend/cpp/source_stdlib_text.cpp", "frontend/cpp/strings.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/text_hex_test.go", "TestCPPFrontendTextHex"})
	}
}
