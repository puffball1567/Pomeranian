package kir

import (
	"fmt"
	"strings"
)

// SharedAtomicType is a copyable, automatically managed reference to one atomic scalar.
func SharedAtomicType(element Type) Type { return Type("atomic:" + string(element)) }

func sharedAtomicElement(t Type) (Type, bool) {
	element, ok := strings.CutPrefix(string(t), "atomic:")
	return Type(element), ok && atomicPayload(Type(element))
}

func isSharedAtomic(t Type) bool { _, ok := sharedAtomicElement(t); return ok }

func atomicHandleOperation(op string) bool {
	return op == "atomic-new" || op == "atomic-nil" || op == "atomic-has"
}

func atomicNotification(op string) bool {
	return op == "atomic-notify-one" || op == "atomic-notify-all"
}

func validateAtomicHandle(e Expression) error {
	if e.Operator != "" || e.Value != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("Atomic handle operation contains unrelated metadata")
	}
	switch e.Op {
	case "atomic-new":
		t, ok := sharedAtomicElement(e.Type)
		if !ok || len(e.Arguments) != 1 || e.Arguments[0].Type != t {
			return fmt.Errorf("Atomic construction requires one matching payload")
		}
	case "atomic-nil":
		if !isSharedAtomic(e.Type) || len(e.Arguments) != 0 {
			return fmt.Errorf("empty Atomic requires a handle type and no operands")
		}
	case "atomic-has":
		if len(e.Arguments) != 1 || !isSharedAtomic(e.Arguments[0].Type) || e.Arguments[0].Op != "variable" || e.Type != TypeBool {
			return fmt.Errorf("atomic-has requires an Atomic variable and a boolean result")
		}
	}
	return nil
}

func sharedAtomicResult(op string, payload Type) Type {
	switch {
	case op == "atomic-is-lock-free":
		return RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeBool}})
	case op == "atomic-store" || op == "atomic-wait" || atomicNotification(op):
		return TypeBool
	case atomicCompareExchange(op):
		return RecordType([]RecordField{{"exchanged", TypeBool}, {"observed", payload}, {"ok", TypeBool}})
	default:
		return RecordType([]RecordField{{"ok", TypeBool}, {"value", payload}})
	}
}

func emitCPPAtomicHandle(e Expression, args []string) string {
	switch e.Op {
	case "atomic-new":
		element, _ := sharedAtomicElement(e.Type)
		return "kir_make_atomic<" + cppType(element) + ">(" + args[0] + ")"
	case "atomic-nil":
		return cppType(e.Type) + "{}"
	default:
		return "static_cast<bool>(" + args[0] + ")"
	}
}

func emitCPPSharedAtomic(e Expression, args []string, element Type, order string) string {
	// The checked storage binding stays alive for the whole operation. Stage
	// value operands in source order, including for an empty handle.
	var code strings.Builder
	code.WriteString("([&]() -> " + cppType(e.Type) + " { ")
	t := cppType(element)
	if atomicCompareExchange(e.Op) {
		code.WriteString(t + " kir_atomic_expected = " + args[1] + "; const " + t + " kir_atomic_value = " + args[2] + "; ")
	} else if len(args) == 2 {
		code.WriteString("const " + t + " kir_atomic_value = " + args[1] + "; ")
	}
	if e.Op == "atomic-is-lock-free" && e.Type == TypeBool {
		code.WriteString("if (!" + args[0] + ") kir_trap(); return kir_atomic_is_lock_free(*" + args[0] + "); }())")
		return code.String()
	}
	code.WriteString("if (!" + args[0] + ") return {}; ")
	call := args[0] + "->" + atomicMethod(e.Op)
	switch {
	case e.Op == "atomic-is-lock-free":
		code.WriteString("return {true, kir_atomic_is_lock_free(*" + args[0] + ")}; ")
	case atomicCompareExchange(e.Op):
		code.WriteString("const bool kir_atomic_exchanged = " + call + "(kir_atomic_expected, kir_atomic_value, " + order +
			", std::memory_order_" + e.Value + "); return {kir_atomic_exchanged, kir_atomic_expected, true}; ")
	case atomicNotification(e.Op):
		code.WriteString(call + "(); return true; ")
	case e.Op == "atomic-store" || e.Op == "atomic-wait":
		code.WriteString(call + "(kir_atomic_value, " + order + "); return true; ")
	case e.Op == "atomic-load":
		code.WriteString("return {true, " + call + "(" + order + ")}; ")
	default:
		code.WriteString("return {true, " + call + "(kir_atomic_value, " + order + ")}; ")
	}
	code.WriteString("}())")
	return code.String()
}

const cppSharedAtomicPrelude = `
#include <atomic>
#include <memory>
#include <new>
template<class T> static std::shared_ptr<std::atomic<T>> kir_make_atomic(T value) noexcept {
  try { return std::make_shared<std::atomic<T>>(value); }
  catch (const std::bad_alloc&) { return {}; }
}
`
