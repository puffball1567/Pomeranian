# Generic records with owning fields and callbacks

A constrained generic structural record can combine independently owned arrays,
capture-free function values and ordinary scalar/string fields. Passing or
returning the record copies its value, including the array contents. Changing
a copy does not change the original; memory remains managed automatically.

```ts
function identity<T>(value: T): T { return value }

function packet<T extends comparable>(value: T, items: Array<T>): {
  items: Array<T>, run: (value: T) => T, value: T
} {
  return { items: items, run: identity<T>, value: value }
}

function result(): int64 {
  const original = packet<int64>(20, [20])
  let copy = original
  copy.items = arrayWrite(copy.items, 0, 22).value
  copy.value = 22
  return arrayRead(original.items, 0).value + copy.value
}
```

The [standalone example](../examples/generic-copy-records.kirsrc) also forwards
the record through a generic function and safely invokes its callback; it
returns 42. These are inline structural record types, not new generic record
declarations or generic type aliases.

## Copyability and comparability

Every symbolic leaf needs a numeric, integer, signed/unsigned, floating,
ordered or comparable bound. An unconstrained field can hide a resource owner
and is rejected even when current callers happen to use integers. Arrays,
fixed arrays, nested records and function parameter/result slots are checked
recursively. Resource owners, lexical references, shared/native handles, tasks,
channels, maps and other capability-bearing leaves remain excluded from this
symbolic record profile.

Copyability does not imply equality support. An owning array or function field
makes the enclosing record unavailable to `==`, `!=` and an opaque
`V extends comparable` parameter. A plain `identity<V>(value: V): V` can still
forward an already proved record without inspecting it. A record containing
only comparable fields retains its existing equality support.

## Composition and representation

Supported flows include direct generic calls, exact-field inference,
fixed arrays/nested records, trailing dependent record type defaults, explicit
and contextual scoped generic function references, record field updates,
loops, fixed-array mapping and a record accumulator in an owning-array fold.
A nullable callback can use coalescing to select a non-null fallback before
invocation. Callback signatures remain invariant and capture-free.

A dependent default such as `R = {items: Array<T>, value: T}` supplies a type
argument; it does not make an unconstrained `R` callable or comparable in the
universal body. A declared `R extends comparable` still rejects that default.
[Owning arrays can also store these records](cpp-nested-owning-arrays.md)
under an independent recursive element proof, including nested owning arrays
and capture-free function fields. This does not establish comparability.

KIR transports the existing complete record/function/array types. C++ uses the
existing structural record template families, native owning arrays and function
pointers, with no new opcode, runtime type dictionary, closure allocator or
manual lifetime operation. Public resource layouts and native export contracts
retain their separate validation. Owning copies can allocate; repeated
append-by-value folds can copy quadratically. This feature establishes no
throughput or worst-case execution-time guarantee.

## Verification

`TestGenericCopyRecordsAndTransport` checks copy/comparison boundaries, scoped
specialization, capability exclusions and deterministic KIR encode/decode/C++
emission. `TestCPPFrontendCopyRecords` compares 1,280 input pairs across twelve
integer, boolean, floating and string families with handwritten generic Go.
Each type exposes fourteen complete packet arrays, fourteen payload values,
fourteen callback results and fourteen callback-presence flags. Tests cover
nested copies, independent mutations, defaults, references, loops, folds,
null fallback, source imports and re-exports. Floating values retain exact NaN
payload/sign and signed-zero bits; owning strings retain all bytes, including
embedded NUL and non-ASCII data.

Sixteen reached/unreached rows check effect order and copy isolation. Twenty-four
compiler inputs exercise six accepted and eighteen normally rejected sources.
Actual native modes and their results are recorded in
[compiler verification](koichiro-compiler-verification.md).
