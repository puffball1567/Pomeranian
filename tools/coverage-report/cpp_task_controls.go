package main

func taskControlEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/task_controls_test.go", "TestCPPFrontendTaskControlsDifferential"},
		{"internal/cppfrontendtest/task_controls_test.go", "TestCPPFrontendTaskControlsRejections"},
	}
}

func connectCPPSourceTaskControls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "switches", "while-loops", "for-loops", "loop-jumps":
			rows[i].Scope += " Hosted Task handles may be copied, joined and replaced in loops and switches. Control tests use taskHas or a copied taskJoin result. Worker-graph checks include nested case labels and unreachable branches."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tasks.cpp")
		case "tasks-concurrency":
			// The task row already lists its frontend and shared-state rules.
		default:
			continue
		}
		rows[i].Evidence = append(rows[i].Evidence, taskControlEvidence()...)
	}
}
