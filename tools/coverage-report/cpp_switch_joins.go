package main

const cppSwitchJoinsScope = " Switch case bodies may consume and reinitialize scalar Box, flat owning-record and bounded owners. Availability after dispatch joins every normal and explicit/conditional break exit; any possibly consumed owner stays unavailable unless all reaching paths reinitialize it. Returning, throwing and loop-continue paths do not reach that continuation. Fallthrough body entry joins direct dispatch with its predecessor state, while each label sees the effects of the subject and all prior misses. A missing default retains the no-match path. Nested loop/switch breaks are isolated, case locals end before the next case, and caller consume inference/live-view/partial-move/restoring loop backedges and try boundaries remain enforced. Prior moves followed by exhaustive reinitialization, dynamic labels, callbacks, iteration-local transfers, private C++/C ABI clients and zero/one/two-slot reuse compose across nine Box/record payload families. General availability-weakening loop fixpoints and exceptional ownership joins and escaped/rebound views remain outside scope."

func switchDispatchEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/switch_dispatch_test.go", "TestCPPFrontendSwitchDispatchOwnership"},
		{"internal/cppfrontendtest/switch_dispatch_test.go", "TestCPPFrontendSwitchDispatchNative"},
		{"internal/cppfrontendtest/switch_dispatch_test.go", "TestCPPFrontendSwitchDispatchRejections"},
	}
}

func connectCPPSourceSwitchJoins(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "switches", "automatic-ownership", "cpp-foreign-objects":
			rows[i].Scope += " Reached runtime labels can consume scalar Box, owning record and native class values. Earlier matches skip later moves. Default and no-match paths inherit all failed comparisons. Fallthrough bypasses labels. Handwritten C++ checks evaluation order and native release counts."
			rows[i].Evidence = append(rows[i].Evidence, switchDispatchEvidence()...)
		}
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppSwitchJoinsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/switch_joins_test.go", "TestCPPFrontendSwitchJoins"})
	}
}
