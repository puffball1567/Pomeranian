# Concrete owners in closed generic calls

A generic function can combine a concrete resource parameter with generic
copy values, including stateful argument expressions at a concrete call site:

```ts
function read<T>(owner: Box<int64>, value: T): T {
  boxRead(owner)
  return value
}

function answer(): int64 { return 42 }

function result(): int64 {
  const owner: Box<int64> = box(1)
  return read<int64>(owner, answer())
}
```

The [complete example](../examples/generic-owners.kirsrc) returns 42. The resource
parameter remains `Box<int64>` for every instantiation; `T` describes the
independent returned value. Type arguments may be explicit, inferred or filled
from existing defaults. No new syntax or ownership annotation is required.

## Type and lifetime proof

Each type argument must be closed and recursively copyable under the existing
generic function-value proof. Supported concrete shapes include primitive
numeric/boolean values, strings, fixed/dynamic arrays, copyable records, Maps
and supported callable signatures. Resource owners, references, tasks, shared/
weak handles and channels cannot become generic type arguments, including when
hidden in a supported aggregate or callable shape.

Every owner argument must still match its parameter's **concrete declared
type**. The parameter cannot be a type variable or an owning layout with
symbolic fields. Stable variables support readonly/mutable borrowing or
consumption. Direct scalar Box fields support borrowing from their stable
whole-record root; partial consumption remains rejected. Concrete owner results
may be returned using the existing inferred transfer rules.

[Closed generic owning instance calls](cpp-generic-owner-methods.md) have an
additional checked receiver-snapshot contract. It permits argument observations
before the final receiver borrow and supports fresh receivers and concrete
fresh owner arguments. Ordinary free generic calls keep the alias restrictions
described below.

Operand staging retains eligible owners through native C++ references and
snapshots independent values. The ordinary call emitter applies type
substitution and the checked final consume move. This adds no generic owner
wrapper, allocation or reference count. Value snapshots and by-value collection
parameters can still have ordinary copy costs; this is not a blanket zero-cost
claim for generic containers.

Constness, live-reference exclusions, whole-record exclusive roots and caller
moved-state checks remain enforced. Stateful value expressions cannot borrow
the same owner while a sibling argument mutates or consumes it. Checked bounded
snapshots retain their [release convention](cpp-bounded-snapshots.md), including
zero-capacity behavior and release before later calls.

## Composition and boundaries

Generic helpers may read/update/consume concrete Box, flat owning-record,
native and bounded owners. Source tests cover concrete owner returns,
readonly/mutable field calls, pure forwarding through a generic helper,
default/inferred arguments, capture-free function values and callback-local
owners. Copyable record/array/Map results retain caller isolation. Public C++
and scalar C ABI wrappers keep resource representations private.

**Symbolic stateful owner calls** still need a separate context-aware proof:
inside a generic body, `T` is not a closed concrete argument for mixed-call
staging. Pure forwarding with existing arguments retains its prior direct-call
behavior. [Generic bounded-observation factories](cpp-owner-factories.md) accept closed
copyable type arguments with stable eligible resource arguments. Symbolic
stateful calls inside generic bodies retain their restriction.

[Independent temporary owner arguments](cpp-owner-temporaries.md) use the
concrete staging proof. [Temporary record field borrows](cpp-temporary-fields.md)
retain their whole owner. Resource generic
specializations, indirect owner signatures, named-record partial moves and broader public
ownership ABI remain unsupported. Native bindings keep their explicit trust
boundary. Hosted owners and bounded pool options retain their existing profiles;
this feature establishes neither a total-heap bound nor a freestanding allocator.

[Instantiation eligibility](../kir/generic_owner_arguments.go) reuses the
[recursive concrete copy proof](../kir/generic_function_value.go).
[Stable owner staging](../kir/stable_owner_arguments.go) and ordinary ownership
validation supply the existing references and transfers. See the
[verification report](verification/generic-owners.md) for finite Go comparisons,
allocation/move observations and memory-tool results.
