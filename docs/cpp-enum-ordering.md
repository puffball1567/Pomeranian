# Native enum ordering and algorithms

Scoped native C++ enums support the same six comparisons directly and through
`T extends ordered`. They also support default `toSorted` on fixed/dynamic
arrays and enum-valued keys in `toSortedBy`. No implicit integer conversion,
arithmetic, new runtime type object or manual memory operation is introduced.

```ts
import { clamp, inRange } from "std/numeric"
type Mode = CppEnum<"modes.hpp", "ordering::Mode", uint16>

function lower<T extends ordered>(left: T, right: T): T {
  return left <= right ? left : right
}

function sample(): Mode {
  const idle = enumFromValue<Mode>(uint16(0))
  const ready = enumFromValue<Mode>(uint16(42))
  const original: Array<Mode> = [ready, idle, ready]
  const ordered = toSorted(original)
  const bounded = clamp(ready, idle, ready)
  const inside = inRange(ready, idle, ready)
  return inside ? lower(arrayRead(ordered, 2).value, bounded) : idle
}
```

Comparison preserves the real enum type and its signed or unsigned underlying
order. Unnamed representable enum values participate normally. Different native
enum identities or integer values do not become implicitly interchangeable.
Native enum values satisfy `ordered` and `comparable`, but not `integer`,
`number` or `floating`. They can use generic default arguments, constraint
forwarding, private function values, copyable rest loops and the existing
normalized, inclusive `clamp`/`inRange` source implementations.

## Copies and stable keys

`toSorted` returns independent storage and does not reorder its source. Equal
plain enum values are indistinguishable; default sorting makes no new stability
promise for objects with additional identity. Use `toSortedBy` for records:

```ts
function sortRows(ready: Mode, idle: Mode): [3]int64 {
  const rows = [{ mode: ready, id: int64(0) }, { mode: idle, id: int64(1) }, { mode: ready, id: int64(2) }]
  const ordered = toSortedBy(rows, (row: { mode: Mode, id: int64 }): Mode => row.mode)
  return [ordered[0].id, ordered[1].id, ordered[2].id]
}
```

For Ready = 42 and Idle = 0, the returned IDs are 1, 0, 2: equal Ready keys
retain source order. Both fixed and dynamic key sorts compute each key once in original input order,
cache the native enum values and retain input order for equal keys. Empty input
does not invoke the key callback. Sorting a supported owning record retains the
existing independent copies of nested arrays and strings; modifying a retrieved
record does not mutate the original or another result snapshot. Dynamic
callbacks retain their proven-non-null rule, including for empty inputs.

The existing explicit signed-integer comparator form also works with enum
elements. It keeps its stable bounded merge behavior, rather than passing an
arbitrary source callback to `std::sort`.

## Type and memory boundaries

The emitted ordered C++ concept admits the ordinary scalar set plus only the
native enum identities present in the checked KIR module. It does not blanket-
accept arbitrary C++ enums. Existing native compilation guards independently
require scoped identity, exact fixed representation and built-in comparisons;
unreviewed ADL comparison overloads still reject.

Default and cached-key ordering exclude floats because NaNs do not provide the
required total order. An `ordered` symbolic parameter can be floating and does
not establish a total-order sort key by itself. Use an explicit comparator or
integer total-order key for floats. Records, containers, callbacks and resource
handles do not acquire default ordering merely by being copyable.

Enum leaves remain ordinary native values. Existing fixed arrays, vectors,
cached key/index buffers and nested values use automatic C++ RAII cleanup; no
new reference counter or allocator is added. Copying containers can allocate,
and key sorting retains its existing scratch storage. This is not bounded or
freestanding storage, recoverable allocation failure, a zero-copy promise or a
runtime speedup claim. [Enum Map keys](cpp-enum-map-keys.md) use the same native
identity and ordered key snapshots. Public native enum/container ABI remains closed.

The [example](../examples/native-enum-ordering/main.kirsrc) returns 42. The
[verification report](verification/enum-ordering.md) records the handwritten Go
model, rejection cases and memory checks.
