# Ownership restoration across loop backedges

Loop bodies may transfer an incoming scalar Box, flat owning-record or bounded
owner, then restore its binding before the next iteration:

```ts
function result(): int64 {
  let counter = box(2)
  for (let i = 0; i < 4; i++) {
    const previous = counter
    counter = box(boxRead(previous) + 10)
    if (i % 2 == 0) { continue }
  }
  return boxRead(counter)
}
```

This [runnable example](../examples/loop-joins.kirsrc) returns 42. Transfers are
inferred; case/body-local owners release automatically on every exit. No manual
move, free, reference count or lifetime annotation is required.

## Backedges and exits

Every normal body completion and every continue is a backedge. All owners
available at loop entry must be available at each backedge. A body can consume
them temporarily, but a possible continue before restoration is rejected.
Conditional branches are checked structurally, without assuming a constant
condition makes an unsafe path unreachable.

Break exits contribute their actual moved state to the loop continuation. Thus
a consuming break is allowed when the original binding is never used afterward,
but a later read is rejected unless the binding is explicitly reinitialized.
Returning/throwing paths do not reach the loop continuation. Returning a whole
supported owner from the body is allowed, subject to ordinary borrow checks.
Callers still transfer parameters that any function path consumes.

The continuation also includes the state after a false condition. A `while`
condition may consume an owner even if the body runs zero times. The body starts
with the condition's effects and every backedge must restore availability as
it was before the condition. Merely restoring a previously moved owner inside a loop does not make it
available after a possibly skipped loop. The analysis does not prove that a
condition is initially true, infer iteration counts or narrow head availability
based on later iterations. This conservative rule also applies to the current
KIR lowering of do/while, despite its correct first-body execution at runtime.

Nested switches consume their own breaks, but their continues reach the enclosing
loop. Nested loops replace both jump collectors. A break/continue from an inner
loop cannot bypass restoration in the outer body. For-loop update/condition
staging retains source order across continue and keeps update expressions
outside the body-local ownership/reference scope.

A source for loop's staged update and exit test are structured body instructions.
Their moves, reads and early exits participate in the same ownership flow.

```ts
let current = box(first);
while (inspectAndConsume(current) > 0) {
    current = box(next());
}
current = box(finalValue);
```

Here `inspectAndConsume` takes ownership. `current` must be initialized again
before the next condition test or before a read after the loop. See the
[condition and switch subject verification](verification/control-ownership.md).

## References, allocation and boundaries

Immutable views keep all candidate roots frozen throughout their lexical
lifetimes. A body-local view must leave scope before its owner is transferred;
previously stored outer views remain frozen throughout the loop. References
cannot be rebound, escape or carry an iteration-local owner into another
activation. Constness, same-expression aliases, borrowed-parameter restrictions
and the ban on partial field moves remain enforced. Try/catch retains its
separate exceptional ownership boundary.

Bounded replacement allocates its RHS before releasing the old destination.
An old owner retained in a body-local binding occupies a slot until that body
exits, including on continue. A full pool therefore returns ordinary absence;
a later iteration can reuse the released slot. No failure path is tested by
intentionally crashing. Bounded slots alone establish neither total heap bounds
nor worst-case execution time. Strict freestanding still rejects hosted owners.

[Guard/value admission](../kir/validate_statements.go) and
[loop ownership flow](../kir/loop_ownership_flow.go) use structural KIR types and
control paths, independent of source names or particular programs. Initially
available owners form a checked head invariant rather than an availability-
weakening fixpoint. Local scopes are discarded at their exits; only outer
bindings contribute to joins. Native C++ moves, lexical scopes and RAII implement
execution. There is no runtime join table or additional ownership counter.

General loop fixpoints that weaken incoming availability, path-correlated
iteration proofs, escaped/rebound references
and exceptional outer-owner joins remain outside this extension. See the
[verification report](verification/loop-joins.md) and
[switch joins](cpp-switch-joins.md).

[Shared/weak control values](cpp-shared-controls.md) use their own copyable
handle rules; this does not make generic/capability copy proofs less strict.

[Native C++ control values](cpp-native-controls.md) use the same owner flow
while retaining their trusted binding and nonthrowing class contracts.
