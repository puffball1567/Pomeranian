package kir

import (
	"fmt"
	"strings"
)

// TaskType is an automatically managed, copyable handle to one copied data result.
// Copies observe the same task; releasing the final async handle waits for it.
func TaskType(result Type) Type { return Type("task:" + string(result)) }
func taskElement(t Type) (Type, bool) {
	s, ok := strings.CutPrefix(string(t), "task:")
	e := Type(s)
	return e, ok && taskData(e)
}
func taskScalar(t Type) bool { return managedScalarPayload(t) }
func isTask(t Type) bool     { _, ok := taskElement(t); return ok }

// RequiresNativeThreads includes compiler-generated hosted synchronization and native locks.
func (m Module) RequiresNativeThreads() bool {
	return m.UsesNativeMutexes() || moduleUsesType(m, isTask) || moduleUsesType(m, synchronizedCapability)
}

func validateTaskExpression(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("task operation contains unrelated metadata")
	}
	if e.Op == "task-nil" {
		if !isTask(e.Type) || len(e.Arguments) != 0 {
			return fmt.Errorf("task null requires a copied-data Task type and no arguments")
		}
		return nil
	}
	if e.Op == "task-start" {
		if len(e.Arguments) != 2 || !isTask(e.Type) {
			return fmt.Errorf("task-start requires a function and copied data argument")
		}
		f, a := e.Arguments[0], e.Arguments[1]
		p, result, ok := FunctionInfo(f.Type)
		if !ok || f.Op != "function-ref" || len(p) != 1 || !taskWorkerValue(p[0]) || !taskData(result) || a.Type != p[0] || e.Type != TaskType(result) {
			return fmt.Errorf("task-start requires a direct data function reference and matching copied argument/result")
		}
		return nil
	}
	if len(e.Arguments) != 1 || !isTask(e.Arguments[0].Type) {
		return fmt.Errorf("task observation requires one Task handle")
	}
	want := TypeBool
	if e.Op == "task-join" {
		element, _ := taskElement(e.Arguments[0].Type)
		want = RecordType([]RecordField{{"ok", TypeBool}, {"value", element}})
	}
	if e.Type != want {
		return fmt.Errorf("task observation result type mismatch")
	}
	return nil
}

func emitCPPTask(e Expression, args []string) string {
	switch e.Op {
	case "task-nil":
		return cppType(e.Type) + "{}"
	case "task-start":
		parameters, result, _ := FunctionInfo(e.Arguments[0].Type)
		// IR integer widths do not necessarily match a C++ literal's inferred
		// type. Select both template arguments from the checked signature.
		start := "kir_start_task<" + cppType(result) + ", " + cppType(parameters[0]) + ">"
		if synchronizedCapability(parameters[0]) {
			// Copy the synchronized capability before transferring that private
			// copy to async storage. The source caller keeps its own handle.
			return "([&]() noexcept { auto kir_task_argument = " + args[1] + "; return " + start + "(" + args[0] + ", std::move(kir_task_argument)); }())"
		}
		return start + "(" + args[0] + ", " + args[1] + ")"
	case "task-has":
		return "(" + args[0] + ").valid()"
	default:
		return "kir_join_task<" + cppType(e.Type) + ">(" + args[0] + ")"
	}
}

const cppTaskPrelude = `
#include <future>
#include <new>
#include <system_error>
#include <utility>
// Task arguments are copied data or a private copy of a shared handle.
template<class R, class A> static std::shared_future<R> kir_start_task(R (*worker)(A) noexcept, A value) noexcept {
  if (!worker) return {};
  try { return std::async(std::launch::async, worker, std::move(value)).share(); }
  catch (const std::bad_alloc&) { return {}; }
  catch (const std::system_error&) { return {}; }
}
// @borrows(task)
template<class Result, class T> static Result kir_join_task(const std::shared_future<T>& task) noexcept {
  if (!task.valid()) return {false, T{}};
  try { return {true, task.get()}; }
  catch (const std::future_error&) { return {false, T{}}; }
}

`
