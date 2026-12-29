# Automatic Box field replacement

A direct scalar Box field can be replaced without extracting its old owner or
replacing the whole record:

```ts
type Counter = { value: Box<int64>, tag: int64 }

function install(counter: Counter, next: Box<int64>): void {
  counter.value = next
}

function result(): int64 {
  let counter: Counter = { value: box(1), tag: 7 }
  const next: Box<int64> = box(42)
  install(counter, next)
  return boxRead(counter.value) // 42; next has been transferred
}
```

The containing record is mutably borrowed. An incoming whole Box is consumed,
while the caller keeps its containing record. Borrow/consume inference follows
direct, forwarded and recursive calls; a helper that later transfers the whole
record consumes that record instead. No move/free annotation is required.
A const incoming Box may be transferred, as with ordinary whole-owner moves;
a const containing record cannot be updated through a mutable borrow.

## Preparation, installation and release

The RHS is evaluated once to prepare an independent incoming owner. Only after
that completes does C++ move assignment install it and automatically release
the old field allocation. No source-visible uninitialized/empty field, detached
old owner, reference-count operation or manual release is introduced. Borrowing
and moving an existing Box add no new Box allocation; an explicit `box(...)`
constructor retains its ordinary hosted allocation.

The RHS may be a matching whole Box variable, fresh constructor, direct
owner-returning factory or supported conditional selection. A factory may
read-borrow the old field to construct an independent replacement:

```ts
counter.value = box(boxRead(counter.value) + 1)
counter.value = clonePlus(counter.value, 2)
counter.value = enabled ? first : second
```

These examples assume appropriate declarations. A potentially selected incoming
variable becomes unavailable after the expression. Both alternatives contribute
to the moved-state join; an unselected local owner retains normal scope cleanup.
A consuming helper receives ownership of its incoming parameters, so unselected
parameters are released when that helper exits. Only the reached factory branch
runs. Metadata snapshots and other fields retain their values.

## Rejected operations

The destination must be a direct scalar Box field of an existing supported
mutable record, with the same payload type as its replacement. Payloads are
boolean and signed/unsigned 8/16/32/64-bit integers. Const, explicitly
read-borrowed or possibly moved record roots remain rejected. Incoming borrowed
or already moved Boxes cannot be consumed.

A field projection is not an independent owner: `counter.value = counter.other`,
`counter.value = counter.value` and extracting a field into a local owner remain
rejected. A called mutation or consumption of the destination record in the RHS
also remains rejected. Separate such an update into a preceding statement when
needed. Repeated exclusive aliases and use of incoming owners after transfer
are rejected by the ordinary ownership walk.

A live [field reference](cpp-record-field-references.md) prevents replacement
of any Box or metadata field of the containing record until its scope ends.

Compound Box-owner updates, payload-type changes, nested owning storage,
owner-bearing loop backedges, field reference escape and public owner ABI types
remain outside this feature. [Box payload mutation](cpp-mutable-owner-fields.md)
and [copyable metadata updates](cpp-owned-record-metadata.md) remain available.
Private owner replacement can be used behind public value-only C++/C ABI wrappers.
Hosted Box allocation remains outside the strict freestanding profile. Checked
bounded observations may supply RHS values with normal zero-capacity behavior;
this does not enable BoundedBox fields or total memory/WCET guarantees.

The [replacement validator and emitter](../kir/owned_field_replacement.go) admit
whole incoming values and stage their installation. Shared
[record-write checks](../kir/owned_record_writes.go) retain root mutability,
moved-state and RHS alias checks. The frontend already represents these typed
assignments; no source syntax or KIR opcode is added. See
[verification](verification/owner-field-replacement.md) for executed evidence.
