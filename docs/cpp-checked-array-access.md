# Checked fixed-array access

`arrayRead` and `arrayWrite` accept fixed arrays as well as independently owned
`Array<T>` values. Fixed-array results keep their fixed storage shape.

```ts
function sample(index: int64): { ok: boolean, value: int64[2] } {
  const input: int64[2] = [20, 22]
  return arrayWrite(input, index, 99)
}
```

| Fixed input operation | Result |
| --- | --- |
| `arrayRead(values, index)` | `{ok: boolean, value: T}` |
| `arrayWrite(values, index, replacement)` | `{ok: boolean, value: T[N]}` |

An in-range read copies the selected element. A miss returns `ok: false` and
the element's recursive default value: zero/false, an empty string/container,
a null function value, or an aggregate of those defaults. An in-range write
returns an independent modified array. A failed write returns an unchanged
independent copy. Inputs are never modified through these APIs.

Negative signed indices and indices at or beyond the extent are misses. They
are not relative indices. All eight fixed-width integer families are accepted;
unsigned maximum values are checked before conversion to native indexing.
Zero-length inputs always miss and emit no element access. Invalid indices
are ordinary values, including constant invalid indices; no assertion, trap,
exception or invalid native memory access is used to report them.

The [executable example](../examples/checked-fixed.kirsrc) returns 42 after an
invalid read and write, with the original values retained.

## Evaluation and copies

Input, index and replacement evaluate exactly once, in that order. The
replacement evaluates even when a write misses or the input is empty. Results
may be discarded while retaining argument effects and automatic cleanup.

Read inputs may be borrowed internally for the duration of the operation when
they are stable value paths and later operands cannot invalidate them. Calls,
checked projections and unknown effects retain snapshots. No reference into
array storage is exposed. A separately retained write result is an independent
snapshot, so later updates to another copy cannot affect it.

For an owning `Array<T>` local with scalar elements, a standalone assignment
of the form `values = arrayWrite(values, index, replacement).value` updates the
existing C++ vector directly when `index` and `replacement` are independent
values. Literals and local scalar variables satisfy this condition. This form
checks the index, leaves the array unchanged on a miss, and avoids copying or
reallocating the vector. Separate results and effectful expressions retain the
usual snapshot behavior.

Elements may be supported scalars, strings, fixed arrays, owning arrays,
copyable records or nullable capture-free function values. Records can own
nested containers. Complete payloads, floating bits and string bytes are
preserved by copies; failed reads recursively initialize all fields.
Map elements follow the [recursive value-storage rules](cpp-nested-maps.md).
An empty fixed array does not enable resource/capability storage.

## Generic functions and literals

```ts
function lookup<T extends comparable, I extends integer>(
  input: T[3], index: I
): { ok: boolean, value: T } {
  return arrayRead(input, index)
}
```

`integer`, `signedInteger` and `unsignedInteger` index constraints are
supported. Element types require a recursive copy-value proof, independently
of the index constraint. An unbounded `T` does not establish that proof, even
for zero-length input. A fixed array of records with bounded generic fields
can be copied without making container-bearing records comparable.

An explicit result record can supply the input literal's element/shape
context:

```ts
const read: {ok: boolean, value: uint8} = arrayRead([20, 22], 1)
const write: {ok: boolean, value: uint8[2]} = arrayWrite([20, 22], 99, 7)
const empty: {ok: boolean, value: string} = arrayRead([], 0)
```

Builtin explicit type arguments are rejected; use a generic wrapper. Index
and replacement types must match their stated contracts. Existing lexical
lookup and user-declared functions keep their normal precedence.

## Freestanding use

Fixed-array access with integer/boolean leaves requires no owning vector or
hosted allocation runtime. The strict source freestanding profile requires
explicit array and record capacity options, since checked results are records.
The existing fixed-storage and target build limits still apply. Floating and
callable leaves retain the strict profile's current restrictions, including
inside empty storage. The strict profile also retains its existing rejection
of generic function declarations and foreign bindings.
Strings and owning element containers retain their existing allocation/profile
requirements; a fixed outer shape does not remove those requirements.

For the executable example, explicit storage limits can be selected with:

```sh
pomeranian -frontend <checked-frontend> -freestanding -freestanding-max-array-elements 2 -freestanding-max-record-fields 3 examples/checked-fixed.kirsrc
```

The source frontend emits checked `array-read` and `array-write` KIR operations.
The independent validator checks complete result shapes, bounded storage,
index constraints and copy proofs. Native output uses a signed/unsigned range
predicate before indexing and preserves ordinary automatic value lifetimes.
Existing direct indexing and `withElement` retain their separate contracts.

See the [executed verification report](koichiro-compiler-verification.md) for
handwritten-Go comparisons and compiler/runtime memory checks. These API
additions extend partial plan goals; they do not establish full C++ syntax
coverage or an exhaustive freestanding runtime.
