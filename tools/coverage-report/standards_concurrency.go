package main

// connectConcurrencySurface records the accepted mappings for the C++ memory
// model and atomic library families.
func connectConcurrencySurface(row *cppSurfaceRow) {
	switch row.ID {
	case "cpp-memory-model":
		row.Example = "const job = startTask(worker, counter, snapshot); // std::async(std::launch::async, worker, counter, snapshot)"
		row.CurrentScope = "Tasks share only Atomic<T> handles and synchronized channels; every other argument is copied before the worker starts, and joining makes every worker effect visible. Reference and pointer parameters, indirect or capturing workers, non-copied arguments or locals and nested task starts are rejected before C++ is generated, so a program that would share non-atomic storage never runs."
		row.Remaining = "Differential checks of fence synchronization, release sequences and the seq_cst total order, and forward-progress guarantees for native threads and parallel algorithms, remain open."
		row.Status = syntaxPartial
		row.Implementation = []string{"frontend/cpp/tasks.cpp", "kir/tasks.go", "kir/task_workers.go"}
		row.Evidence = []backendEvidence{{Path: "internal/cppfrontendtest/concurrency_semantics_test.go", Test: "TestCPPFrontendMemoryModelRaces"}}
	case "cpp-library-atomics":
		row.Example = `atomicStore(x, x + 1, "release"); // operand read before std::atomic_ref<T>{x}.store`
		row.CurrentScope = "Scalar atomic operations use a std::atomic_ref that exists only for the operation, on whole initialized mutable bindings with a compile-time alignment check; reference aliases and an expected binding equal to the storage are rejected. Atomic<T> wait and notification follow the C++ change-based protocol and are checked with schedule-independent ping-pong and gate protocols."
		row.Remaining = "Atomic smart pointer specializations remain open."
		row.Status = syntaxPartial
		row.Implementation = []string{"kir/atomic_operations.go", "kir/shared_atomics.go", "frontend/cpp/atomic_operations.cpp"}
		row.Evidence = []backendEvidence{
			{Path: "internal/cppfrontendtest/concurrency_semantics_test.go", Test: "TestCPPFrontendAtomicRefRequirements"},
			{Path: "internal/cppfrontendtest/concurrency_semantics_test.go", Test: "TestCPPFrontendAtomicWaitProtocols"},
		}
	}
}
