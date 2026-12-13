package main

const cppBorrowSwitchScope = " Integer/string/bool switches admit scalar Box, flat owning-record, bounded-owner and immutable Ref values with ordered ownership checks on subject, label and case-body transfers. Cases create, move or return local owners, observe local/outer/selected/null Ref descriptors, and update unobserved outer records. Each case ends its local scope before fallthrough, permitting later mutation and capacity reuse; subject and reached labels retain ordered evaluation. Nested loops/switches, callback-local dispatch, full value-only C++/C ABI clients and zero/one/two-slot cleanup compose across nine payload families. General loop/exception ownership joins, escaping/rebound references and non-scalar/type switches remain outside this expansion."

func connectCPPSourceBorrowSwitch(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppBorrowSwitchScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/borrow_switch_test.go", "TestCPPFrontendBorrowSwitch"})
	}
}
