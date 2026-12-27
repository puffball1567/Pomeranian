package main

const cppFloatingIntegerScope = " Explicit tryInteger<T>(float32/float64) returns {ok:boolean,value:T} for all eight fixed-width integer types: truncate toward zero, check exact exclusive range bounds before casting, and return false/zero for NaN, infinity or overflow without trapping. Aliases, synchronous callbacks, fixed arrays, relative modules and native C++/scalar C ABI publication compose; implicit and explicit floating-integral conversions truncate toward zero as in C++ and trap when the truncated value does not fit the destination."

func cppFloatingIntegerEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/floating_integer_test.go", "TestCPPFrontendFloatingIntegerDifferential"},
		{"internal/cppfrontendtest/floating_integer_integration_test.go", "TestCPPFrontendFloatingIntegerModules"},
		{"internal/cppfrontendtest/floating_integer_integration_test.go", "TestCPPFrontendFloatingIntegerLibrary"},
		{"internal/cppfrontendtest/floating_integer_validation_test.go", "TestCPPFrontendFloatingIntegerCompilerMemory"},
		{"internal/cppfrontendtest/floating_integer_validation_test.go", "TestCPPFrontendFloatingIntegerRejectsInvalidBoundary"},
	}
}

func connectCPPSourceFloatingInteger(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "floating-point" && rows[i].ID != "numeric-operations" {
			continue
		}
		rows[i].Scope += cppFloatingIntegerScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/floating_integer.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppFloatingIntegerEvidence()...)
	}
}
