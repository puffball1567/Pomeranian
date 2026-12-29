# Owning fields in instance method calls

A method can borrow a direct owning field while another argument observes its
receiver. The field stays in its original record; passing it does not copy or
transfer its resource.

```ts
class Counter {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Copy(source: Box<int64>, add: int64): int64 {
    boxWrite(this.owner, boxRead(source) + add);
    return this.Read();
  }
}
function result(): int64 {
  let counter = new Counter(box(int64(20)));
  const source = { owner: box(int64(22)) };
  return counter.Copy(source.owner, counter.Read());
}
```

This returns `42`. The method body determines readonly or mutable borrowing of
the field. A mutable borrow requires a mutable enclosing record. The receiver's
NoConsume contract and ordinary readonly checks remain in force.

## Evaluation and aliases

The compiler retains the stable whole-record root by reference. Independent
value and fresh-owner arguments finish in source order; it then selects the
field from that root for the final invocation. If a later value argument
replaces the field, the method borrows the replacement. The old payload is
released by the normal owning assignment. No reference to that old payload is
retained across replacement.

Before the final call, validation rechecks the root for intervening consumption
and checks all receiver/argument aliases together. Readonly duplicate fields,
including a readonly receiver's own field, are allowed. Any exclusive use
conflicts with another use of the same whole-record root, even if the two
arguments name different fields. Existing live views also prevent conflicting
mutation. Effects remain visible to an enclosing expression's alias checks.

Named and fresh receivers, default adapters, closed generic copy-value
arguments, and mixed named bounded/native arguments compose with this profile.
Returning a separately constructed owner retains ordinary automatic cleanup.

## Current boundary

This profile covers direct `Box<T>` and owning-array fields of a stable named
owning record. It does not move a field out of that record. A consuming field
parameter, a nested projected root, a raw reference argument and
symbolic generic ownership require their separate rules and may reject.
Independent temporary roots use the [temporary field profile](cpp-temporary-field-methods.md),
which also supports consuming their selected field. Native ownership continues
to require its explicit import contract.

Emission uses local references and the existing owner types. It adds no heap
control block, reference count or resource clone. Explicit field replacement,
value copies and owner construction retain their usual costs.

See the [CLI example](../examples/field-owner-methods.kirsrc),
[named owner arguments](cpp-named-owner-methods.md), and
[verification report](verification/field-owner-methods.md).
