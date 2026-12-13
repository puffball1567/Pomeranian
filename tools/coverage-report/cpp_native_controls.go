package main

const cppNativeControlScope = " Catalog-described inline move-only native C++ owners compose with while/for/do and integer/string/bool switches. Constructors, exact const/mutable methods, borrowed guards, incoming-owner transfers/restoration, returning selected owners, consuming breaks and callback-local native owners use ordinary ownership flow. Native resources are destroyed at lexical case/body exits, including fallthrough and continue; dynamic labels observe prior comparisons and may consume native owners. Handwritten Go resource models check values, exact construction/release counts, live-resource traces and zero surviving resources through separate C++/scalar C ABI clients. Bindings retain explicit trusted nonthrowing/nonescaping contracts and native trait/signature assertions; this does not claim generally verified foreign contracts. Temporary/native-field/symbolic-generic/indirect native-owner argument sequencing, aggregate/capture/generic/public native storage, copyable/nonmovable classes, arbitrary native borrows/results and freestanding native allocation remain unsupported. No manual free, runtime join table or reference counting is added."

func connectCPPSourceNativeControls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppNativeControlScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/native_objects.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/for_lower.cpp", "frontend/cpp/do_lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/native_controls_test.go", "TestCPPFrontendNativeControls"})
	}
}
