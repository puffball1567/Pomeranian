package main

const cppTerminalSwitchScope = " A non-fallthrough case whose every control path returns from the function may consume or return pre-existing scalar Box, flat owning-record or bounded owners. Subject and label transfers follow ordered dispatch, continuing and fallthrough cases use the separate consuming-switch join analysis. Returning cases do not contribute moved state to the continuation, permitting mixed/no-default dispatch without weakening caller consume inference, borrowed-parameter restrictions, live Ref freezing, restoring loop backedges or try/catch boundaries. Nested returns, conditional alternatives, recursion/forwarding, bare-return consumers, callback/iteration-local transfers, nine Box/record payload families and private value-only C++/C ABI clients compose. Selected bounded slots transfer while unselected parameters release before the next allocation. General availability-weakening loop fixpoints and exceptional consumption joins and escaped/rebound views remain outside scope."

func connectCPPSourceTerminalSwitch(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppTerminalSwitchScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/terminal_switch_test.go", "TestCPPFrontendTerminalSwitch"})
	}
}
