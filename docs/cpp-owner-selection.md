# Conditional transfer and construction of owners

`?:` can produce a `Box<T>`, `BoundedBox<T>` or a supported owning structural
record. The guard runs once and exactly one branch executes. A variable branch
transfers its whole owner; a constructor or factory branch creates the selected
destination. No explicit move or release operation is required.

```ts
function choose(flag: boolean, left: Box<int64>, right: Box<int64>): Box<int64> {
  return flag ? left : right
}

function result(): int64 {
  const left: Box<int64> = box(40)
  const right: Box<int64> = box(41)
  const selected = choose(true, left, right)
  const answer = boxRead(selected) > 0 ? selected : box(int64(0))
  return boxRead(answer) + 2
}
```

The example returns 42. See the [runnable example](../examples/owner-selection.kirsrc).
Functions selecting whole parameters infer consuming signatures. Passing two
owners into such a function transfers both into its scope; the unreturned
parameter is released when that function exits.

## Branch state and lifetime

For selection among local variables, only the chosen source actually moves.
Every source that may have moved becomes unavailable to following code until
reinitialization. The unselected source still owns its storage until its normal
scope exit; static unavailability does not release it early.

```ts
function selectLocals(flag: boolean): int64 {
  let left = box(1)
  let right = box(2)
  const selected = flag ? left : right
  // left/right cannot be read here because either may have transferred.
  left = box(40)
  right = box(2)
  return boxRead(left) + boxRead(right)
}
```

Choosing the same source in both alternatives transfers it once. Nested
selections preserve branch-specific execution and join possible moved states.
Only the selected constructor or factory runs, including its argument effects.
The destination may be stored, returned, passed into a direct function or used
for an immediate scalar read. Const bindings allow transfer while retaining
their existing mutation/rebinding restrictions.

A mutable-borrow parameter still requires a stable variable; a selected
temporary cannot supply that argument. Source references keep their lexical
lifetime: a live `Ref` prevents transfer of its observed owner. Unordered
siblings and conflicting exclusive arguments remain rejected. A binding cannot
be replaced using itself inside its own initializer/assignment expression.

## Owning records

Supported records retain their existing direct Box fields and ordinary copyable
metadata. Selection transfers the whole record, including all owners and
strings. Record literals may use fresh constructors or existing owner variables
as fields. Only the selected literal initializes those fields.

The record builder preserves source field evaluation order and canonical native
layout. An existing owner field retains a compiler-local reference until the
record initializes its final field, so it moves directly into that destination.
Alias validation prohibits other operands from observing or modifying that
owner. Copyable fields and fresh factory values retain independent typed
snapshots. There is no default/null owner or partially initialized native record.

Partial field extraction, nested owning records and containers of owners retain
their existing restrictions. [Direct Box field replacement](cpp-owner-field-replacement.md)
may select a whole incoming owner without extracting the old field.
[Copyable metadata writes](cpp-owned-record-metadata.md) preserve whole owners.
[Stable Box field updates](cpp-mutable-owner-fields.md) may occur before a
whole-record transfer or inside a selected direct call. Copyable snapshots taken before
a later whole-record transfer remain independent values.

## Bounded storage

The same selection rules apply to checked `BoundedBox` handles, including empty
handles. Selecting a variable transfers its current handle without allocating
a slot. A constructor branch attempts allocation only when reached. Checked
pool failure remains a normal false/zero result.

An unselected local owner retains its slot until normal scope exit. A selecting
function with consuming parameters destroys the unreturned parameter by the end
of the call's full-expression, before the next caller statement. A moved result retains its selected slot until its own
scope exit. Build-time pool capacity is unchanged; it is not a total heap/stack
or execution-time guarantee. The strict freestanding source profile still
rejects these ownership signatures/storage.

## Implementation and boundaries

The [owner-selection validator](../kir/owner_selection.go) admits whole variables,
selected constructors, supported record literals, nested selections and direct
owner-returning calls, including
[native-backed factories](cpp-native-factories.md) with stable C++ inputs. The
existing frontend already emits their typed KIR.
[Consumption inference](../kir/ownership.go) and
[branch joins](../kir/lazy_ownership.go) preserve parameter contracts and
post-selection moved states. [C++ emission](../kir/conditional_expression.go)
uses typed immediate `if/else` return paths, with an explicit move only for a
whole-variable branch. [Record construction](../kir/owned_record_emit.go) avoids
an intermediate owner transfer for existing fields.

No user lifetime annotation, reference count, runtime join flag or separate
selection allocation is introduced. Selected constructors, owners and containers
retain their ordinary allocation/copy costs. Unproved reference-valued selection, generic owner specialization, owner-bearing
callbacks/containers and general owner loop backedges remain separate work.
[Temporary owner arguments](cpp-lazy-owner-temporaries.md) additionally connect
selected owners to checked calls inside copy-value lazy expressions.
Public C++/C ABI signatures still expose only their supported value forms;
owners can remain private inside those wrappers.

Native C++ whole-object results also follow the
[native selection contract](cpp-native-selection.md), retaining native call-argument
and public ownership ABI restrictions.

## Verification

Handwritten Go references compare complete returned values, embedded-NUL strings
and ordered factory traces. Tests cover nine Box payload families, same-source
and nested selections, constructors, consuming factories, owning-record swaps,
callback-local owners, separate C++/C ABI clients and capacities zero/one/two.
Static tests reject borrowed/observed/moved inputs, partial fields, malformed
shapes and forbidden result types. The previous value/owner checks and native
owning-record workloads remain in the focused regression batch.
Executed modes, timings and exclusions are recorded in
[the verification report](verification/owner-selection.md).
