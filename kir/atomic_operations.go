package kir

import "fmt"

func atomicMethod(op string) string {
	switch op {
	case "atomic-load":
		return "load"
	case "atomic-is-lock-free":
		return "is_lock_free"
	case "atomic-store":
		return "store"
	case "atomic-exchange":
		return "exchange"
	case "atomic-fetch-add":
		return "fetch_add"
	case "atomic-fetch-sub":
		return "fetch_sub"
	case "atomic-fetch-and":
		return "fetch_and"
	case "atomic-fetch-or":
		return "fetch_or"
	case "atomic-fetch-xor":
		return "fetch_xor"
	case "atomic-wait":
		return "wait"
	case "atomic-notify-one":
		return "notify_one"
	case "atomic-notify-all":
		return "notify_all"
	case "atomic-compare-exchange", "atomic-compare-exchange-ref":
		return "compare_exchange_strong"
	case "atomic-compare-exchange-weak", "atomic-compare-exchange-weak-ref":
		return "compare_exchange_weak"
	}
	return ""
}

func atomicFenceFunction(op string) string {
	switch op {
	case "atomic-thread-fence":
		return "std::atomic_thread_fence"
	case "atomic-signal-fence":
		return "std::atomic_signal_fence"
	}
	return ""
}

func atomicQueryType(op string) Type {
	switch op {
	case "atomic-always-lock-free":
		return TypeBool
	case "atomic-required-alignment":
		return TypeI64
	}
	return ""
}

func atomicAccess(op string) bool {
	return atomicMethod(op) != "" || atomicFenceFunction(op) != "" || atomicHandleOperation(op)
}

func atomicOperation(op string) bool { return atomicAccess(op) || atomicQueryType(op) != "" }

func atomicPayload(t Type) bool { return isRuntimeInteger(t) || t == TypeBool }

func atomicVoidOperation(op string) bool {
	return op == "atomic-store" || atomicFenceFunction(op) != ""
}

func atomicCompareExchange(op string) bool {
	return op == "atomic-compare-exchange" || op == "atomic-compare-exchange-weak" || atomicCompareExchangeRef(op)
}

func atomicCompareExchangeRef(op string) bool {
	return op == "atomic-compare-exchange-ref" || op == "atomic-compare-exchange-weak-ref"
}

// UsesAtomics reports whether code generation needs atomic operations or traits.
func (module Module) UsesAtomics() bool {
	used := false
	for _, f := range module.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { used = used || atomicOperation(e.Op) })
	}
	return used
}

func validateAtomicOperation(e Expression) error {
	if e.Name != "" || e.Target != "" || e.Intrinsic != "" || len(e.Fields) != 0 {
		return fmt.Errorf("invalid atomic operation shape")
	}
	if atomicHandleOperation(e.Op) {
		return validateAtomicHandle(e)
	}
	if result := atomicQueryType(e.Op); result != "" {
		if e.Type != result || e.Value != "" || e.Operator != "" || len(e.Arguments) != 0 ||
			len(e.TypeArguments) != 1 || !atomicPayload(e.TypeArguments[0]) {
			return fmt.Errorf("invalid atomic trait expression")
		}
		return nil
	}
	load, store := e.Op == "atomic-load" || e.Op == "atomic-wait", e.Op == "atomic-store"
	compare, fence := atomicCompareExchange(e.Op), atomicFenceFunction(e.Op) != ""
	count := 2
	switch {
	case e.Op == "atomic-load" || e.Op == "atomic-is-lock-free" || atomicNotification(e.Op):
		count = 1
	case compare:
		count = 3
	case fence:
		count = 0
	}
	if len(e.Arguments) != count || len(e.TypeArguments) != 0 || (!compare && e.Value != "") {
		return fmt.Errorf("invalid atomic operation shape")
	}
	if fence {
		if e.Type != TypeVoid {
			return fmt.Errorf("atomic fence requires a void result")
		}
	} else if err := validateAtomicStorage(e); err != nil {
		return err
	}
	if e.Op == "atomic-is-lock-free" {
		if e.Operator != "" {
			return fmt.Errorf("atomic lock-free query takes no memory order")
		}
		return nil
	}
	if atomicNotification(e.Op) && e.Operator == "" {
		return nil
	}
	if atomicNotification(e.Op) {
		return fmt.Errorf("atomic notification takes no memory order")
	}
	switch e.Operator {
	case "relaxed", "seq_cst":
		return nil
	case "consume", "acquire":
		if !store {
			return nil
		}
	case "release":
		if !load {
			return nil
		}
	case "acq_rel":
		if !load && !store {
			return nil
		}
	}
	return fmt.Errorf("memory order %q is invalid for %s", e.Operator, e.Op)
}

func validateAtomicStorage(e Expression) error {
	storage := e.Arguments[0]
	payload, shared := sharedAtomicElement(storage.Type)
	if !shared {
		payload = storage.Type
	}
	if storage.Op != "variable" || !atomicPayload(payload) {
		return fmt.Errorf("atomic storage requires a fixed-width integer or boolean variable")
	}
	if !shared && (e.Op == "atomic-wait" || atomicNotification(e.Op)) {
		return fmt.Errorf("atomic wait and notification require an Atomic handle")
	}
	switch e.Op {
	case "atomic-fetch-add", "atomic-fetch-sub", "atomic-fetch-and", "atomic-fetch-or", "atomic-fetch-xor":
		if !isRuntimeInteger(payload) {
			return fmt.Errorf("atomic fetch operations require integer storage")
		}
	}
	result := payload
	if e.Op == "atomic-is-lock-free" {
		result = TypeBool
	}
	if e.Op == "atomic-store" {
		result = TypeVoid
	}
	if atomicCompareExchange(e.Op) {
		result = RecordType([]RecordField{{"exchanged", TypeBool}, {"observed", payload}})
		// The compare-exchange opcode stores its failure order in Value.
		if e.Value != "relaxed" && e.Value != "consume" && e.Value != "acquire" && e.Value != "seq_cst" {
			return fmt.Errorf("invalid atomic compare-exchange failure order %q", e.Value)
		}
	}
	if atomicCompareExchangeRef(e.Op) {
		expected := e.Arguments[1]
		if shared || expected.Op != "variable" || expected.Name == storage.Name {
			return fmt.Errorf("atomic compare-exchange reference requires distinct mutable scalar storage and expected bindings")
		}
		result = TypeBool
	}
	if shared {
		result = sharedAtomicResult(e.Op, payload)
		// std::atomic<T>::is_lock_free returns bool. An empty handle traps
		// before the query. The {ok, value} record is the checked adapter.
		if e.Op == "atomic-is-lock-free" && e.Type == TypeBool {
			result = TypeBool
		}
	}
	if e.Type != result {
		return fmt.Errorf("atomic result does not match the storage type")
	}
	for _, operand := range e.Arguments[1:] {
		if operand.Type != payload {
			return fmt.Errorf("atomic operand does not match the storage type")
		}
	}
	return nil
}

func validateAtomicContracts(function Function, functions map[string]Function) error {
	var storage []string
	walkStatementExpressions(function.Body, func(e Expression) {
		if atomicMethod(e.Op) != "" && !isSharedAtomic(e.Arguments[0].Type) {
			storage = append(storage, e.Arguments[0].Name)
		}
		if atomicCompareExchangeRef(e.Op) {
			storage = append(storage, e.Arguments[1].Name)
		}
	})
	if len(storage) == 0 {
		return nil
	}
	writes := cppFunctionContractProof(function, functions).writes
	for _, name := range storage {
		if writes[name] {
			return fmt.Errorf("atomic storage %s cannot participate in checked integer assignment or parameter invariants", name)
		}
	}
	return nil
}

func emitCPPAtomic(e Expression, args []string) string {
	if atomicHandleOperation(e.Op) {
		return emitCPPAtomicHandle(e, args)
	}
	switch e.Op {
	case "atomic-always-lock-free":
		return "std::atomic_ref<" + cppType(e.TypeArguments[0]) + ">::is_always_lock_free"
	case "atomic-required-alignment":
		return "static_cast<std::int64_t>(std::atomic_ref<" + cppType(e.TypeArguments[0]) + ">::required_alignment)"
	}
	order := "std::memory_order_" + e.Operator
	if fence := atomicFenceFunction(e.Op); fence != "" {
		return fence + "(" + order + ")"
	}
	if element, ok := sharedAtomicElement(e.Arguments[0].Type); ok {
		return emitCPPSharedAtomic(e, args, element, order)
	}
	if e.Op == "atomic-is-lock-free" {
		return "kir_atomic_is_lock_free(kir_atomic_reference(" + args[0] + "))"
	}
	call := "kir_atomic_reference(" + args[0] + ")." + atomicMethod(e.Op)
	if e.Op == "atomic-load" {
		return call + "(" + order + ")"
	}
	// Evaluate the operand before constructing the atomic_ref. An ordinary
	// access to the same scalar is valid only outside the reference's lifetime.
	storageType := cppType(e.Arguments[0].Type)
	if atomicCompareExchangeRef(e.Op) {
		return "([&]() { const " + storageType + " kir_atomic_desired = " + args[2] +
			"; return " + call + "(" + args[1] + ", kir_atomic_desired, " + order +
			", std::memory_order_" + e.Value + "); }())"
	}
	if atomicCompareExchange(e.Op) {
		return "([&]() -> " + cppType(e.Type) + " { " + storageType + " kir_atomic_expected = " + args[1] +
			"; const " + storageType + " kir_atomic_desired = " + args[2] + "; const bool kir_atomic_exchanged = " + call +
			"(kir_atomic_expected, kir_atomic_desired, " + order + ", std::memory_order_" + e.Value +
			"); return {kir_atomic_exchanged, kir_atomic_expected}; }())"
	}
	return "([&]() { const " + storageType + " kir_atomic_value = " + args[1] +
		"; return " + call + "(kir_atomic_value, " + order + "); }())"
}

const cppAtomicPrelude = `
#include <atomic>
template<class T> static inline std::atomic_ref<T> kir_atomic_reference(T& storage) noexcept {
  static_assert(alignof(T) >= std::atomic_ref<T>::required_alignment);
  return std::atomic_ref<T>{storage};
}
template<class A> static inline bool kir_atomic_is_lock_free(const A& object) noexcept {
  if constexpr (A::is_always_lock_free) return true;
  else return object.is_lock_free();
}
`
