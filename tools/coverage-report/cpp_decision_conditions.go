package main

func decisionConditionEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/decision_conditions_test.go", "TestCPPFrontendDecisionConditionsDifferential"},
		{"internal/cppfrontendtest/decision_conditions_test.go", "TestCPPFrontendDecisionConditionsRejections"},
	}
}

func forDecisionEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/for_decision_test.go", "TestCPPFrontendForDecisionDifferential"},
		{"internal/cppfrontendtest/for_decision_test.go", "TestCPPFrontendForDecisionRejections"},
	}
}

func connectCPPSourceDecisionConditions(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals":
			rows[i].Scope += " A decision declaration can follow an optional if initializer. It is evaluated once and uses boolean or scalar numeric conditions, including floating signed zero and NaNs."
		case "switches":
			rows[i].Scope += " A switch decision declaration can follow an optional initializer and keeps its original type and mutable binding visible through case fallthrough."
		case "while-loops":
			rows[i].Scope += " A while decision declaration creates a fresh boolean or numeric binding for every test. Handwritten C++ comparisons cover evaluation counts and cleanup on nested continue, break, return and condition-false exits."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/scope_lower.cpp")
		case "for-loops", "loop-jumps":
			rows[i].Scope += " A for decision declaration creates a fresh boolean or numeric binding for each test and keeps it live through the update. Fallthrough and continues targeting that loop run the update after leaving the body scope. Breaks targeting the loop and returns skip the update."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/for_lower.cpp", "frontend/cpp/labeled_loops.cpp")
			rows[i].Evidence = append(rows[i].Evidence, forDecisionEvidence()...)
			continue
		default:
			continue
		}
		rows[i].Evidence = append(rows[i].Evidence, decisionConditionEvidence()...)
	}
}

func numericConditionEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/numeric_conditions_test.go", "TestCPPFrontendNumericConditionsDifferential"},
		{"internal/cppfrontendtest/numeric_conditions_test.go", "TestCPPFrontendNumericConditionsRejections"},
	}
}

func connectCPPSourceNumericConditions(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "while-loops", "for-loops", "loop-jumps":
			rows[i].Scope += " Ordinary if, while, do/while and for tests accept concrete integer and floating-point expressions. One comparison with typed zero preserves evaluation count, signed zeros, NaNs and ownership effects."
			rows[i].Evidence = append(rows[i].Evidence, numericConditionEvidence()...)
		}
	}
}
