# Conditional read-only references

A conditional expression can choose between matching scalar `Ref<T>` values:

```ts
let first = { value: box(int64(40)) }
let second = { value: box(int64(41)) }
let observed: int64 = 0
{
  const view = chooseFirst ? boxRef(first.value) : boxRef(second.value)
  const optional: Ref<int64> = chooseFirst ? view : null
  observed = refRead(optional).value
}
first.value = box(observed + 2)
second.value = box(0)
```

`chooseFirst` is a boolean supplied by the surrounding program. See the
[runnable example](../examples/reference-selection.kirsrc). Both branches must
have the same Ref payload type. Null literals need a contextual Ref type, such
as the explicit annotation above, a direct parameter signature or an existing
typed null binding. Selection does not infer a Ref type from an untyped null
branch alone. Payloads remain boolean and signed/unsigned 8/16/32/64-bit integers.

## Lifetime rules

The compiler records the union of every possible origin. While a stored view or
its aliases live, **all candidate owners** remain readonly and cannot be moved,
replaced or mutably borrowed. A Box field's origin is its whole containing
record. This deliberately applies even when the condition is constant or the
runtime branch is known to the caller. There is no last-use lifetime shortening.
Nested selections, repeated origins, null alternatives and direct Ref parameters
compose under the same rule. A null-only selection has no owning origin.

```ts
{
  const view = true ? boxRef(first.value) : boxRef(second.value)
  // Changing or moving either first or second here is rejected.
  const copy = view
  consumeSnapshot(refRead(copy).value)
}
// Both candidate borrows end here; checked updates may resume.
```

`consumeSnapshot` is an ordinary scalar consumer. Passing a transient selection
to a direct function does not hide its candidates from alias checking. A call
that also mutates or consumes any candidate is rejected. Independent records
remain mutable. Private selection behind value-only public C++ or scalar C ABI
functions is supported, without exporting Ref descriptors.

## Evaluation and representation

The guard executes once, followed by exactly one selected value branch. Nested
guards execute only when reached. Mutating an independent trace record in a
guard remains possible; selecting a reference does not consume its owner.
Subsequent observations can use checked reads, identity/presence operations,
forwarded direct parameters, lazy scalar expressions and bounded-value results.
Expression-temporary observations end at the expression; stored observations
end at their lexical scope.

The runtime value is the existing private `const T*` descriptor. Selection adds
no allocation, reference count, runtime borrow flag or user-visible release.
The origin union exists only during compilation. There is no new KIR opcode:
the existing typed `select` now accepts Ref results, while origin analysis
conservatively joins its branches.

References still cannot be returned, rebound, captured from an outer scope,
stored in aggregates/containers, specialized through generics or transported
through public/native ABI. [Borrowed loops](cpp-borrow-loops.md) preserve stored
outer origins and end local views with each body activation. Mutable references
and general outer-owner transfer joins remain outside scope.
[Borrowed switches](cpp-borrow-switch.md) end case-local views before fallthrough
and preserve outer candidate protection across dispatch.
Hosted Box allocation and strict freestanding
restrictions are unchanged. See [field references](cpp-record-field-references.md)
and the [verification report](verification/reference-selection.md).
