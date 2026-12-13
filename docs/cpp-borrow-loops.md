# Borrowed ownership in loops

`while`, `for` and `do/while` support scalar Box values, flat owning records,
bounded owners and immutable scalar references. Ordinary scalar/copyable loop
behavior remains available.

```ts
let counter = { value: box(0), tag: 0 }
for (let i = 0; i < 6; i++) {
  let observed = 0
  {
    const view = boxRef(counter.value)
    observed = refRead(view).value
  }
  counter.tag += observed
  counter.value = box(boxRead(counter.value) + 7)
}
```

The view freezes `counter` for its lexical scope. Updating its metadata or Box
field resumes after that inner scope ends. See the
[runnable example](../examples/borrow-loops.kirsrc), which returns 42.

## Checked head availability

Owners may be observed, mutably borrowed, or reinitialized from independent
fresh/local values. Bodies may also consume an incoming owner when every
normal/continue backedge restores its availability. Breaks contribute their
actual moved state to later uses; returns do not reach that continuation.
The [loop join contract](cpp-loop-joins.md) explains these rules, the effects
of a consuming while guard, and for-loop header staging.

Ordinary constness, aliases and live-reference freezing still apply. Caller
consumption is inferred even when a loop may run zero times. This is a checked
head invariant, not a general availability-weakening fixpoint or last-use analysis.

## Iteration-local ownership and references

A body activation may construct owners, transfer those local owners to helpers
or destinations, and create local/selected Ref views. Their normal lexical
lifetimes end when that activation exits, including break, continue and return.
A reference cannot outlive its owner, escape through a return/container/capture,
or be rebound into a later iteration. Previously stored outer references may
be observed repeatedly; all their candidate owners remain frozen throughout
that outer reference's lifetime.

```ts
for (let i = 0; i < count; i++) {
  const item = box(i)
  {
    const view = boxRef(item)
    observeScalar(refRead(view).value)
  }
  if (skip(i)) continue // Automatic cleanup still runs.
  consumeItem(item) // This iteration's local owner can be transferred.
}
```

An owner created before a nested loop counts as outer to that nested loop, even
if it is local to an enclosing loop's body. It can be borrowed or transferred/restored there, subject to the inner loop
head invariant. Callback-local loops work without
capturing outer owners or references.

`for` preserves update/condition ordering across continue; `do/while` enters its
body before the first condition test. Existing lowering and C++ RAII scopes
provide cleanup. Checked bounded locals release their slots on every body exit,
so later iterations and allocations can reuse capacity. Exhaustion remains an
ordinary absent result; it is not tested by intentionally crashing.

## Validation and limits

[Loop value validation](../kir/validate_statements.go) checks structural types.
The [loop ownership flow](../kir/loop_ownership_flow.go) checks guard effects,
backedges, break exits and body-local moves,
reads, constness and reference aliases. Scalar-only loop/copyability helpers
remain conservative for other generic and collection proofs.

No new source grammar, KIR opcode, runtime borrow flag, reference count or manual
release is introduced. General availability-weakening loop fixpoints remain pending. Switch-body transfers use the
separate [switch join analysis](cpp-switch-joins.md). See also [native owners](cpp-native-controls.md) and [task handles](cpp-tasks.md#control-flow). Existing unrelated scalar/copyable
capabilities are unchanged. Hosted owners remain rejected by strict freestanding
mode; bounded slots do not establish a total heap or execution-time bound.
See [verification](verification/borrow-loops.md).

[Borrowed switches](cpp-borrow-switch.md) end each case's local ownership and
observations before fallthrough. Consuming switch bodies use their own join
analysis; continues from a switch still participate in the enclosing loop invariant.

[Shared/weak control values](cpp-shared-controls.md) use their own copyable
handle rules; this does not make generic/capability copy proofs less strict.

[Native C++ control values](cpp-native-controls.md) use the same owner flow
while retaining their trusted binding and nonthrowing class contracts.
