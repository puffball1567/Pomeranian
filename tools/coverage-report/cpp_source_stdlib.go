package main

func connectCPPSourceStandardLibrary(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "standard-library" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Built-in `std/numeric` and `std/text` modules are imported as ordinary checked source functions. Numeric `clamp` and inclusive `inRange` normalize int64 endpoints. Text exposes fourteen owning-byte utilities: isEmpty, isBlankAscii, trimAsciiStart/End, trimAscii, stripPrefix/Suffix, cut/cutLast, split/splitN, string-array join with an empty default separator and toLowerAscii/toUpperAscii. ASCII whitespace is exactly bytes 9..13 and 32; empty separators split bytes rather than Unicode scalars or UTF-16 units. Split limits are int64: zero yields no elements, negative means unlimited, positive bounds the number of fields while retaining the suffix. Cut results distinguish absence from empty matched pieces. Repeated aliases and diamond imports share one standard-module instance, private helpers stay isolated, and callbacks/defaults, numeric composition and private text behind scalar C++/C APIs execute through existing KIR without new opcodes or FFI. A 384-row byte-exact handwritten Go matrix covers sixteen complete result fields, NUL/invalid UTF-8/long payloads, overlap and extreme limits; 387 additional rows cover join/case builders and append/fallback byte results."
		rows[i].Scope += " Hosted std/console print/println/log/warn/error accept 1–64 explicitly supplied strings, booleans and numeric scalars in any combination. Arguments evaluate once in source order before output. A stack buffer formats each number at its own width; spaces separate values and a failed write returns false. Single-string function references remain callable. Handwritten C++ comparisons cover exact integer and floating output, raw bytes, stdout/stderr routing, empty lines, evaluation order and stream failure."
		rows[i].Scope += " Zero-argument flush and flushError report the flush status of stdout and stderr respectively, including buffered write failures."
		rows[i].Scope += " The stdin functions readByte and readLine distinguish successful values, clean EOF and input failures. readLine applies an explicit byte limit, discards overlong line tails, and preserves binary and unterminated input."
		rows[i].Scope += " Binary console reads and writes transfer owning Array<uint8> data. readBytes grows its buffer in bounded blocks and preserves bytes on a short read. writeBytes and writeErrorBytes report the number of bytes accepted by the selected stream."
		rows[i].Scope += " readAllBytes and readAllText read to EOF with a default 1 MiB limit, return tooLong with an empty value on overflow, and preserve every byte on success. Both use the shared block reader and transfer ownership of the buffer directly."
		rows[i].Remaining = "Unicode text semantics/case mapping, general-purpose formatting, terminal control and broader environment I/O; additional numeric widths and generic exports, user-overridable module mapping, installed package search paths and standard-library versioning. Hosted string/vector allocation is not a bounded or freestanding text profile."
		rows[i].Implementation = []string{"frontend/cpp/source_stdlib.hpp", "frontend/cpp/source_stdlib.cpp", "frontend/cpp/source_stdlib_numeric.cpp", "frontend/cpp/source_stdlib_text.cpp", "frontend/cpp/source_stdlib_console.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_imports.cpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/standard_library_test.go", "TestCPPFrontendStandardNumericDifferential"},
			{"internal/cppfrontendtest/standard_library_test.go", "TestCPPFrontendStandardNumericNativeMemory"},
			{"internal/cppfrontendtest/standard_library_test.go", "TestCPPFrontendStandardLibraryRejectsUnknownModule"},
			{"internal/cppfrontendtest/standard_text_test.go", "TestCPPFrontendStandardText"},
			{"internal/cppfrontendtest/standard_console_test.go", "TestCPPFrontendStandardConsole"},
			{"internal/cppfrontendtest/console_values_test.go", "TestCPPFrontendConsoleValues"},
			{"internal/cppfrontendtest/console_main_test.go", "TestCPPFrontendConsoleMain"},
			{"internal/cppfrontendtest/console_input_test.go", "TestCPPFrontendConsoleInput"},
			{"internal/cppfrontendtest/console_bytes_test.go", "TestCPPFrontendConsoleBytes"},
			{"internal/cppfrontendtest/console_bytes_partial_linux_test.go", "TestCPPFrontendConsoleBytesPartialIO"},
			{"internal/cppfrontendtest/console_read_all_test.go", "TestCPPFrontendConsoleReadAll"},
			{"internal/cppfrontendtest/text_builders_test.go", "TestCPPFrontendTextBuilders"},
		}
	}
	for i := range rows {
		if rows[i].ID != "strings" {
			continue
		}
		rows[i].Scope += " The std/text source library adds fourteen explicit byte/ASCII utilities, including owning trim/strip/cut results, bounded-count splitN, join and ASCII case conversion. Empty separators split bytes; zero, negative and extreme int64 limits have documented non-JavaScript semantics. A 384-row handwritten Go matrix compares full strings, arrays and presence flags, with independent native memory checks."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_stdlib_text.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/standard_text_test.go", "TestCPPFrontendStandardText"})
	}
}
