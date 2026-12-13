package main

const cppBorrowLoopScope = " While/for/do loops admit scalar Box, flat owning-record, bounded-owner and immutable Ref values with stable guard ownership. Outer owners may be observed or mutably borrowed; body consume/reinitialize transfers use the separately checked restoring-backedge analysis. Each body activation may create/move local owners and create local/selected Ref views; ordinary lexical freezing and alias checks still apply. Guard/post ordering, nested borrows, callback-local loops, automatic cleanup on early exits, capacity-zero/one/two slot reuse and value-only public C++/C ABI clients compose across nine payload families. General availability-weakening backedge fixpoints and escaped/rebound references remain outside this expansion; switch-body transfers have a separate checked join analysis."

func connectCPPSourceBorrowLoops(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppBorrowLoopScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/for_lower.cpp", "frontend/cpp/do_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/borrow_loops_test.go", "TestCPPFrontendBorrowLoops"})
	}
}
