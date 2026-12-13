package main

const cppLoopJoinsScope = " While/for/do bodies may consume and restore incoming scalar Box, flat owning-record and bounded owners. Every normal/continue backedge must preserve initially available owners; consuming return paths do not reach the continuation, while break states join the condition-false state. Switch continues target their enclosing loop; nested loops replace both jump collectors. Lowered for guard/update stages use ordinary structured ownership flow. Scoped/outer Ref freezing, constness, borrowed parameters, partial moves, caller consume inference and try/catch restrictions remain enforced. Repeated transfers, for-post/continue ordering, do-first execution, early returns/whole-owner returns, consuming breaks with scalar snapshots, callback-local loops, nine Box/record payload families, private C++/C ABI clients and zero/one/two-slot reuse compose. General availability-weakening fixpoints, path-correlated iteration proofs, escaped/rebound views and exceptional owner joins remain outside scope."

func loopGuardOwnershipEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/loop_guard_ownership_test.go", "TestCPPFrontendLoopGuardOwnershipDifferential"},
		{"internal/cppfrontendtest/loop_guard_ownership_test.go", "TestCPPFrontendLoopGuardOwnershipRejections"},
	}
}

func connectCPPSourceLoopJoins(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppLoopJoinsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/for_lower.cpp", "frontend/cpp/do_lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/loop_joins_test.go", "TestCPPFrontendLoopJoins"})
		switch rows[i].ID {
		case "while-loops", "automatic-ownership":
			rows[i].Scope += " While conditions can consume a checked owner. Body and condition-false paths start with the condition's effects, and every backedge restores owners available before the condition. The handwritten C++ comparison includes scalar Box and owning records, short-circuit guards, and exits through break, continue and return."
		case "switches":
			rows[i].Scope += " The switch subject can consume an owner. Case labels, direct entry and no-match exits see its moved state; fallthrough and normal exits preserve their separate restoration facts."
		default:
			continue
		}
		rows[i].Evidence = append(rows[i].Evidence, loopGuardOwnershipEvidence()...)
	}
}
