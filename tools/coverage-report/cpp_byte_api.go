package main

const cppByteAPIScope = " Byte-string toBytes and fixed/owning uint8-array toByteString methods lower to existing checked byte-conversion operations, including literal property selectors and chained calls. std/text exports concrete toBytes(string):Array<uint8> and fromBytes(Array<uint8>):string functions for ordinary typed references, aliases, captured callables, callback mapping, record function fields and source reexports. Full byte contents, independent copies, hosted storage and once-only receiver evaluation retain the established conversion profile. Declared extensions and record fields preserve lookup priority; unsupported byte element types, saved/optional/explicit-type builtin methods and allocating globals/freestanding code remain rejected. These source spellings introduce no KIR opcode, schema, allocator or native ABI change."

func cppByteAPIEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/byte_api_hex_test.go", "TestCPPFrontendByteAPIHex"},
		{"internal/cppfrontendtest/byte_api_test.go", "TestCPPFrontendByteAPI"},
		{"internal/cppfrontendtest/byte_api_integration_test.go", "TestCPPFrontendByteAPIEffects"},
		{"internal/cppfrontendtest/byte_api_integration_test.go", "TestCPPFrontendByteAPIComposition"},
		{"internal/cppfrontendtest/byte_api_integration_test.go", "TestCPPFrontendByteAPIExtensions"},
		{"internal/cppfrontendtest/byte_api_integration_test.go", "TestCPPFrontendByteAPICLI"},
		{"internal/cppfrontendtest/byte_api_library_test.go", "TestCPPFrontendByteAPILibrary"},
		{"internal/cppfrontendtest/byte_api_validation_test.go", "TestCPPFrontendByteAPIRejections"},
		{"internal/cppfrontendtest/byte_api_validation_test.go", "TestCPPFrontendByteAPICompilerMemory"},
	}
}
func connectCPPSourceByteAPI(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "slices", "methods", "standard-library", "direct-functions", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppByteAPIScope
		rows[i].Scope += " A 320-input handwritten-Go matrix compares six complete byte arrays, seven strings and two metrics per input through methods, standard functions and typed function values, with a source diamond, literal selectors, every byte value and 65536-byte payloads. Traces, extension priority, callbacks/captures, records, a CLI example, separate scalar clients and normal compiler failure paths provide additional evidence."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/collection_methods.cpp", "frontend/cpp/source_stdlib_text.cpp", "frontend/cpp/source_stdlib.hpp", "frontend/cpp/CMakeLists.txt")
		rows[i].Evidence = append(rows[i].Evidence, cppByteAPIEvidence()...)
	}
}
