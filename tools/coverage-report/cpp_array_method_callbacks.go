package main

func connectCPPSourceArrayMethodCallbacks(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "arrays", "slices", "methods", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " Array algorithms accept immediate source class/extension method references with one independently copyable receiver snapshot. Generic deduction combines receiver, element/index and reduction-seed evidence; ordinary method overloads use the shared exact operand selector with an environment prefix. Fields/getters retain precedence, source extension visibility/shadow rules remain active, and receiver evaluation precedes an eager seed even for empty inputs. A 1,024-input twelve-family Go matrix, owning/value mutation checks, receiver-dependent effects, concrete C++/C clients and normal rejection graphs retain native/static gates. Capability receivers, unsupported rest/generic overload combinations and escaping bound environments remain excluded. This adds no escaping closure object, runtime dispatcher, backend schema or manual memory operation."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_method_callbacks.cpp", "frontend/cpp/array_method_callbacks.hpp", "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/array_callback_overloads.cpp", "frontend/cpp/array_callback_overloads.hpp", "frontend/cpp/check.cpp", "frontend/cpp/method_overloads.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_test.go", "TestCPPFrontendArrayMethodCallbacksTransport"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_test.go", "TestCPPFrontendArrayMethodCallbacks"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_integration_test.go", "TestCPPFrontendArrayMethodCallbacksShapes"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_integration_test.go", "TestCPPFrontendArrayMethodCallbacksEffects"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_integration_test.go", "TestCPPFrontendArrayMethodCallbacksCLI"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_library_test.go", "TestCPPFrontendArrayMethodCallbacksLibrary"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_validation_test.go", "TestCPPFrontendArrayMethodCallbacksRejections"},
			backendEvidence{"internal/cppfrontendtest/array_method_callbacks_validation_test.go", "TestCPPFrontendArrayMethodCallbacksCompilerMemory"})
	}
}
