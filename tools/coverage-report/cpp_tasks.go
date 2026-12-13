package main

const cppTaskScope = "Hosted copied-data-result Task<T> start/join through std::launch::async and automatically shared future state. One copied scalar/fixed-array/record or synchronized Channel<T> argument is copied to a closed, transitively checked worker graph; results are checked copied snapshots. Channel transfer moves a private copy into async storage without consuming the caller's handle. Handle copies, repeated joins, empty handles, rebound value parameters, returned aliases, conditional copies, source function imports and private tasks behind scalar C++/C APIs compose. Hosted task copies, rebinding, null handles and repeated joins work across switch labels, bodies, fallthrough and loop backedges. Last-state destruction waits automatically; allocation/thread-start failure yields an empty handle. Handwritten Go goroutines/channels and synchronized result publication provide independent behavioral evidence, with Koichiro before compilation and native memory/race checks."
const cppTaskRemaining = "Unrestricted shared mutable state, arbitrary/borrowed payloads, owner/container task storage, captures and general indirect workers, native/generic/nested-task worker graphs, and task-valued callbacks/public ABI. Thread pools, cancellation, timeouts, priorities, bounded resources/real-time guarantees, cross-target evidence and a source exception policy remain pending. Each start uses native async launch, not lightweight goroutine scheduling; race-detector availability is reported per executed mode."

func cppTaskSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/task_data_test.go", "TestCPPFrontendTaskData"},
		{"internal/cppfrontendtest/numeric_workers_test.go", "TestCPPFrontendNumericWorkers"},
		{"internal/cppfrontendtest/floating_concurrency_test.go", "TestCPPFrontendFloatingConcurrency"},
		{"internal/cppfrontendtest/channels_test.go", "TestCPPFrontendChannelsDifferential"},
		{"internal/cppfrontendtest/channels_boundary_test.go", "TestCPPFrontendChannelsWorkerBoundary"},
		{"internal/cppfrontendtest/tasks_test.go", "TestCPPFrontendTasksDifferential"},
		{"internal/cppfrontendtest/tasks_test.go", "TestCPPFrontendTasksScalarWidths"},
		{"internal/cppfrontendtest/tasks_integration_test.go", "TestCPPFrontendTasksModules"},
		{"internal/cppfrontendtest/tasks_integration_test.go", "TestCPPFrontendTasksLibrary"},
		{"internal/cppfrontendtest/tasks_lifetime_test.go", "TestCPPFrontendTasksAutomaticJoin"},
		{"internal/cppfrontendtest/tasks_lifetime_test.go", "TestCPPFrontendTasksAllocationFailure"},
		{"internal/cppfrontendtest/tasks_validation_test.go", "TestCPPFrontendTasksRejections"},
		{"internal/cppfrontendtest/tasks_validation_test.go", "TestCPPFrontendTasksCompilerMemory"},
		{"internal/cppfrontendtest/tasks_boundary_test.go", "TestCPPFrontendTasksNativeWorkerBoundary"},
	}
}

func connectCPPBackendTasks(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "tasks-concurrency" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
		rows[i].Scope, rows[i].Remaining = cppTaskScope, "Retained Kinmokusei bridge task conversion; "+cppTaskRemaining
		rows[i].Implementation = []string{"kir/tasks.go", "kir/control_values.go", "kir/task_data.go", "kir/task_workers.go", "kir/task_worker_numeric.go", "kir/task_worker_values.go", "kir/validate_expression.go", "kir/validate.go", "kir/emit_cpp.go", "kir/emit_cpp_expression.go", "kir/ownership.go", "kir/foreign_effects.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/tasks_test.go", "TestTasksValidationAndEmission"}, {"kir/tasks_test.go", "TestTasksRejections"}, {"kir/task_controls_test.go", "TestTaskControlFlow"}, {"kir/task_controls_test.go", "TestTaskControlAdmission"}}, cppTaskSourceEvidence()...)
	}
}

func connectCPPSourceTasks(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "tasks-concurrency" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope, rows[i].Remaining = cppTaskScope, cppTaskRemaining
		rows[i].Implementation = []string{"frontend/cpp/tasks.cpp", "frontend/cpp/tasks.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/function_types.cpp", "frontend/cpp/records.cpp", "frontend/cpp/capture_environments.cpp"}
		rows[i].Evidence = cppTaskSourceEvidence()
	}
}
