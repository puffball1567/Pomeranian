# Filtering fixed-array values into owning arrays

`filter` accepts either a fixed `T[N]` value or an owning `Array<T>` and returns
an independently owned `Array<T>`. Its length is the number of predicate
matches, determined at runtime; it is never inferred to be a fixed extent.

```ts
function result(): int64 {
  const readings: int64[4] = [10, 20, -1, 22]
  const threshold = 20
  const selected = filter(readings, (value: int64): boolean => value >= threshold)
  return reduce(selected, (sum: int64, value: int64): int64 => sum + value, 0)
}
```

This [executable example](../examples/fixed-filter.kirsrc) returns 42. No
explicit conversion to a dynamic input is needed. Fixed and owning inputs use
the same selection implementation; fixed input does not allocate an intermediate
vector just to enter the algorithm.

## Values and callbacks

The predicate has exactly `(value: T): boolean` or
`(value: T, index: int64): boolean`. Indices are the original zero-based input
positions. The input is snapshotted once, followed by the callback expression
and its immutable captures. Iteration then calls the predicate once for every
input element, from first to last. Accepted elements keep their original order.
Callback arguments and results are values; this is not an in-place mutation
or a shared-view API.

Named functions, capture-free arrows, supported scope-bound immutable captures,
nested synchronous filters and conditional callbacks are supported.
[Immutable callback aliases](cpp-callback-proofs.md) retain checked non-null
initializers through supported captures. Otherwise, nullable
function variables need an explicit non-null fallback, for example
`filter(values, optionalPredicate ?? keep)`. A bare nullable callback is rejected
even for a zero-length input. Empty inputs still evaluate the input and callback
expressions, then return an empty result without invoking the predicate.
Discarding a result does not suppress evaluation or callback calls.

Scalar, boolean, floating, string, fixed/dynamic-array, copy-record and supported
function-value elements retain automatic value lifetime. A stored function value
may itself be null: filtering function values does not invoke those elements.
That is separate from the required non-null predicate. Nested owning buffers are
copied with their values, and changing a returned array does not modify the input
or another saved result.

Generic elements require a copy-providing bound such as `comparable`, `ordered`
or a numeric constraint. Nested leaves and captures must satisfy their enclosing
function's proof. An unbounded `T`, including one hidden in a zero-length input,
does not authorize arbitrary resource copies. Owners, lifetime-bearing references
and other unsupported capabilities cannot be stored in the result.
Named generic predicates and [anonymous functions in generic declarations](cpp-generic-arrows.md)
retain their enclosing copy bounds and lexical type arguments. Concrete and
symbolic callback signatures share the existing checked immutable-capture rules.

## Storage and scope

The existing fixed-array extent, rank and composed-storage caps apply. The owning
result grows only for actual matches; it does not reserve the full input length.
A no-match result therefore needs no result buffer, while snapshots and element
copies may still allocate. Storage and discarded results are released through
automatic RAII. There is no user release operation, shared backing-buffer
identity, new KIR opcode or new public ABI.

The result requires the hosted allocation profile, including when it is empty.
Freestanding/bounded collection allocation, escaping or mutable captures, public
container ABI and general native iterator/range adaptation remain separate work.
These rules extend [fixed-array callbacks](cpp-array-algorithms.md) and retain
the existing [owning callback contract](cpp-dynamic-collections.md).

## Verification

`TestCPPFrontendFixedFilter` compares ten complete arrays for 512 input pairs
across twelve scalar/string types with handwritten Go. It checks all 16 masks
of a four-element input, empty/singleton cases, generic module re-exports,
nullable fallbacks, nested filters and independently changed results. Floating
copies preserve exact NaN payload/sign and signed-zero bits; string comparisons
retain every byte. Additional cases compare complete owning-record contents,
nested buffers, nullable function values, callback defaults and effect traces.

`TestFixedArrayFilterContract`, `TestFixedArrayFilterCopyBounds` and
`TestFixedArrayFilterTransport` independently check constructed KIR, universal
copy requirements, validation boundaries, deterministic transport and source-
ordered snapshot lowering. Actual executed native modes and compiler memory
results are recorded in [compiler verification](koichiro-compiler-verification.md).
