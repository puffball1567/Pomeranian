package kir

import "fmt"

func validLocalDestructor(local, s Statement, functions map[string]Function) bool {
	if s.Op != "defer" || local.Op != "declare" || local.Value == nil || local.Value.Op != "call" ||
		s.Value == nil || s.Value.Op != "call" || len(s.Value.Arguments) != 1 || len(s.Value.TypeArguments) != 0 {
		return false
	}
	arg := s.Value.Arguments[0]
	fn, exists := functions[s.Value.Target]
	if !exists || fn.ForeignCPP != nil || len(fn.Parameters) != 1 || fn.Parameters[0].Type != local.Type ||
		arg.Op != "variable" || arg.Name != local.Name || arg.Type != local.Type {
		return false
	}
	fields, ok := RecordInfo(local.Type)
	for _, field := range fields {
		if !nativeAggregateScalar(field.Type) {
			return false
		}
	}
	return ok
}

func moduleUsesDeferredCalls(m Module) bool {
	var uses func([]Statement) bool
	uses = func(body []Statement) bool {
		for _, s := range body {
			if s.Op == "defer" {
				return true
			}
			for _, nested := range statementBodies(s) {
				if uses(nested) {
					return true
				}
			}
		}
		return false
	}
	for _, f := range m.Functions {
		if uses(f.Body) {
			return true
		}
	}
	return false
}

func validateDeferredCall(f Function, s Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic) error {
	if s.Name != "" || s.Type != "" || s.Value == nil || s.Condition != nil || len(s.Then) != 0 || len(s.Else) != 0 {
		return fmt.Errorf("defer requires one direct void call without unrelated fields")
	}
	e := *s.Value
	callee, ok := functions[e.Target]
	if e.Op != "call" || e.Type != TypeVoid || !ok || callee.Result != TypeVoid || callee.Throws {
		return fmt.Errorf("defer requires a nonthrowing direct void call")
	}
	if callee.hasCPPAliasParameters() {
		return fmt.Errorf("defer cannot snapshot native alias parameters")
	}
	if callee.hasParameterInvariants() {
		return fmt.Errorf("defer cannot preserve @invariant on %s", callee.Name)
	}
	// Validate arity, constraints and ownership-specialization rules before
	// indexing type arguments or inspecting the concrete capture signature.
	if err := validateExpression(f, e, scope, functions, intrinsics); err != nil {
		return err
	}
	substitutions := make(map[string]Type, len(e.TypeArguments))
	for i, p := range callee.TypeParameters {
		substitutions[p.Name] = e.TypeArguments[i]
	}
	for _, p := range callee.Parameters {
		// A generic callee may read-borrow T, but it borrows the guard's own
		// independent concrete snapshot only for the duration of invocation.
		if !functionDeferredSnapshotType(f, substituteType(p.Type, substitutions), 0) || (p.Ownership != OwnershipValue && p.Ownership != OwnershipBorrow) {
			return fmt.Errorf("defer requires independent copyable value snapshots without capabilities")
		}
	}
	return nil
}

// The guard owns independent value snapshots. It cannot be copied, moved, cancelled
// or released; the one lexical destructor is its only invocation site.
const cppDeferredCallPrelude = `
#include <utility>
template<class F> class kir_defer_guard final {
  static_assert(noexcept(std::declval<const F&>()()), "deferred cleanup must be noexcept");
  F action;
public:
  explicit kir_defer_guard(F value) noexcept : action(std::move(value)) {}
  kir_defer_guard(const kir_defer_guard&) = delete;
  kir_defer_guard& operator=(const kir_defer_guard&) = delete;
  kir_defer_guard(kir_defer_guard&&) = delete;
  kir_defer_guard& operator=(kir_defer_guard&&) = delete;
  ~kir_defer_guard() noexcept { action(); }
};
`
