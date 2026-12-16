# Collection properties and checked relative access

Arrays, byte strings and Maps expose direct read-only length properties.
Arrays and strings also support checked relative access. These operations keep
automatic ownership and do not expose references into container storage.
For saved key/value/indexed-entry arrays, see
[owning sequence snapshots](cpp-sequence-snapshots.md).

| Receiver | Member | Contract |
| --- | --- | --- |
| Fixed array or `Array<T>` | `.length` | An `int64` element count. |
| `string` | `.length` | An `int64` byte count. |
| `Map<K,V>` | `.size` | An `int64` count of distinct keys. |
| Fixed array or `Array<T>` | `.at(index)` | `{ok, value: T}`; negative signed indices count from the end. |
| `string` | `.at(index)` | `{ok, value: uint8}` with the same relative-index rule. |
| `string` | `.read(index)` | `{ok, value: uint8}`; negative indices are missing. |
| Fixed array, `Array<T>`, or `string` | `.atOr(index, fallback)` | The element or byte, with negative indices relative to the end. A miss returns the fallback. |
| Fixed array, `Array<T>`, or `string` | `.readOr(index, fallback)` | The element or byte, with negative indices treated as missing. A miss returns the fallback. |
| Fixed array, `Array<T>`, or `string` | `.with(index, replacement)` | Checked copy with one element or byte replaced. Negative indices are relative to the end. |
| `string` | `.write(index, byte)` | Checked copy with one byte replaced. Negative indices are missing. |

```ts
function result(): int64 {
  const values: Array<int64> = [40, 2]
  const last = values.at(-1)
  const first = values.at(0)
  const missing = values.at(-3)
  assert(values.length == 2 && !missing.ok)
  return first.ok && last.ok ? first.value + last.value : 0
}
```

The [runnable example](../examples/sequence-access.kirsrc) also checks Map size
and NUL/non-ASCII byte access. Literal selectors such as `values["length"]`,
`table["size"]` and `text["at"](index)` use the same checking as dot syntax.

## Indices and missing values

Indices accept the existing signed and unsigned 8/16/32/64-bit integer types.
For `.at`, a negative signed index is interpreted relative to the sequence
length: `-1` selects the last element, and `-length` selects the first. An empty
sequence has no valid position. Unsigned indices remain nonnegative and are not
reinterpreted as signed values.

Out-of-range access returns `ok: false` with the element type's ordinary zero
value. A valid NUL byte therefore returns `{ok: true, value: 0}`, distinguishable
from a miss. Nullable function elements return null on a miss, retaining their
existing optional-call behavior. String positions count bytes, including within
UTF-8 sequences; neither operation introduces Unicode-character indexing.

Normalization handles signed minima without negating them, and checks unsigned
maxima before any narrowing to a native position. Missing values are ordinary
results and do not deliberately trap or crash. Existing array `.read(index)`
remains nonnegative-only, matching string `.read`; `.at` adds relative access.
These checked records differ from JavaScript's `undefined` results.

Use `values.atOr(-1, fallback)` to read the last value or return a
typed fallback from an empty array. Both fallback methods evaluate the
receiver, index and fallback once in source order, even on a hit. A found
zero, empty string or null callable remains a found value. String fallbacks
have type `uint8`, and ordinary array fallbacks have the exact copyable element type.
For [arrays of Boxes](cpp-owned-arrays.md#reading-with-a-default), the fallback
and the result both have the payload type `T`.
See [the fallback verification](verification/collection-fallback.md).

## Checked replacement

```ts
const values: Array<int64> = [10, 20, 30]
const changed = values.with(-1, 42)      // {ok: true, value: [10, 20, 42]}
const missed = values.with(-4, 42)       // {ok: false, value: [10, 20, 30]}
const byteEdit = "ABC".write(1, 255)     // value contains bytes 41 FF 43
```

Both methods return `{ok: boolean, value: S}`, where `S` is the exact
receiver type. They preserve the length and return an independent value.
A miss, including any index into an empty sequence, returns an unchanged
copy and `ok: false`. The replacement uses the copyable array element type
or `uint8` for a byte string. String updates may produce invalid UTF-8.
Use the explicit UTF-8 APIs for scalar-aware text operations.

The receiver, index, and replacement evaluate once, in source order.
The replacement also evaluates on a miss or when the operation's result is
discarded. Array `.write` retains its existing checked nonnegative contract.
See [executed replacement verification](verification/sequence-write.md).

Assignments such as `values = values.with(index, item).value` can reuse the
destination's storage when the other operands cannot observe the old
receiver. This also applies to checked `.write` on owned array or string
storage. Operands with calls or reads of that receiver keep a snapshot.
See [checked assignment verification](verification/checked-self-edits.md).

## Lookup, copies and evaluation

Builtin length properties are read-only, accept no type arguments and are not
functions. Assigning or incrementing them is rejected. Ordinary record/class
fields and class getters named `length` or `size` retain their existing behavior.
The property lowering recognizes only builtin collection types. Declared
extensions named `length` or `size` do not turn a property snapshot into a bound
function value; their explicit method calls remain available.
Declared method extensions retain priority over builtin `.at`/`.read` calls, following
[the existing collection lookup rules](cpp-collection-methods.md#lookup-and-evaluation).

Receivers run exactly once. Fixed-array length still evaluates its receiver
before returning the known extent. Index operands run after the receiver.
Later calls/unknown effects require a receiver snapshot; proven read-only
operands can reuse stable storage. Checked reads return independent copies of
supported copyable values, including nested arrays/records and function values.
Resource-bearing payloads keep their existing restrictions.

The frontend lowers properties to the existing length operations and access
methods to two independently validated KIR operations. C++ helper emission is
conditional on use. There is no runtime property table or manual lifetime API.
Saved builtin method references, optional builtin calls and explicit method type
arguments remain rejected.

## Freestanding scope

Numeric/boolean fixed-array `.length` and `.at` can use the existing
freestanding profile. Array storage requires the array-element opt-in, and the
checked result requires the record-field opt-in. Their existing capacity limits
still apply. Fixed-array `.atOr` and `.readOr` with integer or boolean elements
also use this profile. Their scalar results only require the array budget.
Fixed-array `.with` with the same element types uses both the array budget and
the record budget for its `ok/value` result.
Strings, owning arrays, Maps and other hosted payloads remain
outside that profile. The native tests use a hosted output harness around the
validated fixed-array computation; this is not evidence of a bootable bare-metal
artifact or a total-stack/WCET bound. A separately compiled numeric core object
is also audited for undefined symbols and writable static storage.

See [the checked editing methods](cpp-checked-value-methods.md),
[the progress checklist](cpp-source-progress.md) and
[executed verification](koichiro-compiler-verification.md).
