# Automatically managed arrays of Box owners

`Array<Box<T>>` stores the supported concrete Box payloads: fixed signed and
unsigned integers, booleans, `float32`, `float64`, owning byte strings and concrete scoped native enums. The array and its elements
are move-only owners. Ordinary source bindings and private function calls infer
transfers and borrows; users do not write `std::move`, release calls or lifetime
annotations.

```ts
type Owners = Array<Box<int64>>;

function increment(items: Owners): boolean {
  const before = arrayBoxRead(items, 0);
  if (!before.ok) { return false; }
  return arrayBoxWrite(items, 0, before.value + 2);
}

function result(): int64 {
  let items: Owners = [box(int64(40))];
  const changed = increment(items);
  const incoming: Box<int64> = box(7);
  const extended = append(items, incoming);
  const answer = arrayBoxRead(extended, 0);
  return changed && answer.ok ? answer.value : 0;
}
```

See the [runnable example](../examples/owned-arrays.kirsrc).

## Ownership and checked operations

| Source operation | Storage and ownership effect |
| --- | --- |
| `const items: Array<Box<T>> = [a, b]` | Consumes each Box operand in source order. Empty contextual literals are supported. |
| `len(items)` or `items.length` | Borrows the array; does not transfer or clone its owners. |
| `arrayBoxPush(items, incoming)` | Mutably borrows the array and consumes a matching Box, appending it without transferring the array binding. |
| `arrayBoxInsert(items, index, incoming)` | Mutably borrows the array and consumes a matching Box, inserting before a checked position in `0..length` inclusive. |
| `arrayBoxForEach(items, callback)` | Read-only borrows, visits independent payloads in order and returns `void`. |
| `arrayBoxMap(items, callback)` | Read-only borrows and returns an independent `Array<U>` of transformed payload values. |
| `arrayBoxFlatMap(items, callback)` | Read-only borrows and flattens one level of fixed/dynamic value chunks into `Array<U>`. |
| `arrayBoxReduce(items, callback, seed)` | Read-only borrows and folds payloads from the beginning into an independent accumulator. |
| `arrayBoxReduceRight(items, callback, seed)` | Read-only borrows and folds from the end, preserving original indices. |
| `arrayBoxFindIndex(items, predicate)` | Read-only borrows; returns the first matching index or `-1`. |
| `arrayBoxFindLastIndex(items, predicate)` | Read-only borrows; visits from the end and returns the last matching index or `-1`. |
| `arrayBoxSome(items, predicate)` | Returns whether any element matches, stopping at the first match. |
| `arrayBoxEvery(items, predicate)` | Returns whether all elements match, stopping at the first nonmatch. |
| `arrayBoxSort(items, compare)` | Mutably borrows the array, stably sorts its existing owners and returns the length. |
| `arrayBoxSortBy(items, key)` | Computes each total-order key once, then stably sorts the existing owners and returns the length. |
| `arrayBoxFill(items, value, start?, end?)` | Mutably borrows the array, fills a relative/clipped interval and returns the number written. |
| `arrayBoxCopyWithin(items, target, start, end?)` | Mutably borrows the array, copies payload values with overlap preservation and returns the number copied. |
| `arrayBoxReverse(items)` | Mutably borrows the array, reverses Box handles in place and returns the length. |
| `arrayBoxExtractRange(items, start, end?)` | Mutably borrows the array and moves a clipped interval into a new owning array. |
| `arrayBoxEraseRange(items, start, end?)` | Mutably borrows the array, destroys a clipped interval and returns the number removed. |
| `arrayBoxRotateAt(items, pivot)` | Mutably borrows the array and makes the clipped pivot the first position; returns the length. |
| `arrayBoxSplice(items, start, deleteCount?, …incoming)` | Mutably borrows the array, consumes inserted Boxes and returns `{ok, removed}` with the extracted owners. |
| `arrayBoxExtractIf(items, predicate)` | Mutably borrows the array and stably moves matching owners into an independent result array. |
| `arrayBoxRemoveIf(items, predicate)` | Mutably borrows the array, destroys matching owners and returns the number removed. |
| `arrayBoxTransform(items, callback)` | Mutably borrows the array, updates each existing Box payload and returns the number visited. |
| `arrayBoxRetain(items, predicate)` | Mutably borrows the array, keeps matching owners in stable order and returns the number removed. |
| `arrayBoxCountIf(items, predicate)` | Read-only borrow that counts matching payloads without changing the array. |
| `arrayBoxRead(items, index)` | Borrows the array and returns `{ok: boolean, value: T}`. An independent payload value is copied out. |
| `arrayBoxWrite(items, index, value)` | Mutably borrows the array, changes the existing payload, and returns whether the index was valid. |
| `arrayBoxReplace(items, index, incoming)` | Mutably borrows the array and consumes the incoming Box, returning whether replacement succeeded. |
| `arrayBoxPop(items)` | Mutably borrows the array, returns the last scalar payload and destroys the removed Box. |
| `arrayBoxShift(items)` | Mutably borrows the array, returns the first scalar payload and destroys the removed Box. |
| `arrayBoxRemove(items, index)` | Mutably borrows the array, returns the indexed scalar payload and destroys the removed Box. |
| `arrayBoxSwap(items, left, right)` | Mutably borrows the array and swaps two Box owners, returning whether both positions were valid. |
| `arrayBoxMove(items, from, to)` | Mutably borrows the array and moves one owner to its final index while preserving the other elements' order. |
| `arrayBoxTruncate(items, length)` | Mutably borrows the array, keeps the requested prefix, and destroys the suffix; returns whether the length was valid. |
| `arrayBoxClear(items)` | Mutably borrows the array, destroys its elements and returns the number removed. |
| `arrayBoxTransfer(target, source, index)` | Mutably borrows both arrays, appends the indexed source owner to target and removes its source slot; returns checked success. |
| `arrayBoxTransferRange(target, source, start, count)` | Appends a checked source interval to target and removes its source slots, preserving order in both arrays. |
| `arrayBoxTransferAll(target, source)` | Mutably borrows distinct arrays and appends all source owners in order, leaving source empty. |
| `arrayBoxExchange(left, right, leftIndex, rightIndex)` | Mutably borrows both arrays and swaps the indexed owners, including within the same array. |
| `arrayBoxReserve(items, capacity)` | Prepares at least the requested vector capacity without changing its length or creating Boxes; returns whether the request was in range. |
| `arrayBoxCapacity(items)` | Read-only borrow returning the current vector capacity as `int64`. |
| `append(items, box1, …)` | Consumes the array and incoming Boxes and returns the extended owner. |
| `concat(left, right, …)` | Consumes matching owning-array segments and moves their element owners into the result. |
| `toReversed(items)` | Consumes the array and reverses its handles in the existing vector buffer. |
| `slice(items, start?, end?)` | Consumes the array, moves selected owners into the result and automatically destroys excluded elements. |
| `const next = items` | Transfers the complete array; the old binding cannot subsequently be used. |

Checked access accepts fixed-width integer indices. Negative or out-of-range
indices do not trigger an indexed access: reads return `ok: false` and a zero
payload, writes return false and leave the array unchanged. Slice bounds retain
the existing relative/clipped `int64` behavior. No element reference or proxy
escapes an operation.

Replacement consumes `incoming` on **both success and failure**. The new Box is
prepared before the checked replacement. On success the previous element is
automatically destroyed; on failure the incoming Box is destroyed when the
operation finishes and the array retains its original elements. Callers must
not reuse the transferred Box even after a false result.

Operands are evaluated once in source order. For consuming transforms the input
array transfers before later operands. Observe any required old payload before
passing that array to a consuming operation. A payload write can read the same
array on its RHS: the scalar observation completes before mutation.

The existing `Array<T>` independent-copy policy remains unchanged for copyable
elements. Copying Box allocations is not an implicit alternative to transfer.
`arrayRead`/`arrayWrite` keep their copy-value contracts; Box payload access uses
the operations above.

## Destructive payload extraction

The three extraction operations return `{ok: boolean, value: T}`. The result
owns an independent value snapshot, so it remains valid after the array changes or leaves
scope. An empty pop/shift or an invalid remove returns `ok: false` and the zero
payload without changing the array. Remove uses the same checked integer-index
rules as read; negative indices are not relative offsets.

```ts
function takeLast(items: Array<Box<int64>>): {ok: boolean; value: int64} {
  return arrayBoxPop(items);
}

function result(): int64 {
  let pending: Array<Box<int64>> = [box(20), box(22)];
  const first = arrayBoxShift(pending);
  const last = takeLast(pending);
  return first.ok && last.ok ? first.value + last.value : 0;
}
```

A successful extraction releases exactly one Box and retains vector capacity;
a failed extraction releases none. No extraction creates or clones a Box. String snapshots may allocate character
storage; removing their original owner releases its Box and character buffer.
Pop is constant time; shift and indexed removal move the remaining handles to
preserve order and take linear time. They do not expose a pointer, reference or
Box handle. Mutable borrowing is inferred through forwarded functions and
source modules, including stable owning-record fields. Const arrays and
conflicting exclusive aliases are rejected.

## Rearrangement and bulk removal

Swap and move accept checked fixed-width integer positions and return boolean
success. Both positions must identify existing elements. Negative/out-of-range
positions return false without mutation; two identical valid positions succeed
without changing the observable value. These operations preserve the existing
Box owners and do not clone payloads, allocate storage or release a Box.

Move places the selected owner at the final destination index, shifting the
intervening owners while preserving their relative order. For example, moving
index 0 to index 2 transforms `[a, b, c, d]` into `[b, c, a, d]`; moving index 2
to index 0 produces `[c, a, b, d]`.

Truncate accepts a nonnegative length no greater than the current length. It
returns true and keeps that prefix, automatically destroying the suffix. The
current length is a valid no-op; zero empties the array. Negative or larger
lengths return false without changes. Truncate never creates replacement Boxes
or default payloads. Clear always succeeds and returns an `int64` removed count,
including zero when already empty. Both operations retain vector capacity.

```ts
function result(): int64 {
  let items: Array<Box<int64>> = [box(7), box(42), box(9)];
  const swapped = arrayBoxSwap(items, 0, 1);
  const moved = arrayBoxMove(items, 2, 1);
  const trimmed = arrayBoxTruncate(items, 1);
  const answer = arrayBoxRead(items, 0);
  const removed = arrayBoxClear(items);
  return swapped && moved && trimmed && answer.ok && removed == 1
    ? answer.value : 0;
}
```

Swap is constant time; move takes time proportional to the distance moved.
Truncate takes time proportional to the removed suffix; clear takes time
proportional to the number removed. Neither removal shrinks the vector's
capacity or adds an allocation. Mutable borrowing is inferred through calls,
module imports and stable owning-record fields. Const and conflicting aliases
retain the same rejection policy as the other mutating Box array operations.

See the [runnable example](../examples/owned-array-rearrangement.kirsrc) and
[executed verification](verification/owned-array-layout.md).

## Transfers between arrays

Transfer moves the existing Box rather than allocating another Box from its
payload. Source and target stay owned by the caller; only element owners move.
The single-element operation appends to target and preserves the order of the
source survivors. The bulk operation appends the complete source sequence and
leaves source empty with its buffer retained. An empty distinct source is a
successful bulk no-op.

Both transfers return false for identical source/target vectors, before any
mutation. Single transfer also checks its source position. Bulk transfer checks
that the combined length fits the target vector's maximum element count before
adding sizes or reserving. Exchange checks both indices before swapping; it
supports the same array and identical valid positions without cloning or
releasing payloads. Invalid indices return false with both arrays unchanged.

These guarded intrinsics admit overlapping stable receivers locally, including
two array fields of one owning record. Their alias handling does not authorize
arbitrary calls with overlapping exclusive parameters. Forwarded functions use
their inferred borrow contracts; separate array arguments and single-record
wrappers are supported. Read-only bindings, moved values, outstanding
observations, and conflicting index effects continue to be rejected.

```ts
function result(): int64 {
  let pending: Array<Box<int64>> = [box(7), box(42)];
  let ready: Array<Box<int64>> = [box(1)];
  const prepared = arrayBoxReserve(ready, 4);
  const exchanged = arrayBoxExchange(ready, pending, 0, 1);
  const moved = arrayBoxTransfer(ready, pending, 0);
  const completed = arrayBoxTransferAll(ready, pending);
  return prepared && exchanged && moved && completed && len(pending) == 0
    ? arrayBoxRead(ready, 0).value : 0;
}
```

Capacity is implementation-dependent. Reserve requests at least that capacity;
a request below the current length/capacity is a successful no-op. Negative or
above-maximum requests return false before allocation. A successful reserve leaves
the length unchanged. See [growth failures](#in-place-growth-and-range-transfer)
for the behavior when a valid request cannot be satisfied.

Preparing enough target capacity makes transfer/exchange allocate and release
nothing. Without enough capacity, transfer can grow only the vector buffer;
Box allocations and their payload identities are retained. Single transfer
moves source survivors and may move target handles during growth. Bulk transfer
is linear in the moved sequence (plus target movement if growing); exchange is
constant time. Reserve may move handles to a new buffer; capacity is constant
time. No operation returns an element view. Temporary receivers remain alive
through the operation; their remaining owners are released when the operation completes.

See the [runnable example](../examples/owned-array-transfer.kirsrc) and
[executed verification](verification/owned-array-transfer.md).

## In-place growth and range transfer

Push appends an incoming Box without transferring the array binding. Insert
accepts a nonnegative fixed-width integer position through the current length,
including insertion at the end or at zero in an empty array. An invalid position
returns false and leaves the array unchanged. Both operations consume the
incoming Box on success **and failure**, as replacement does. On failure the
incoming Box is automatically released; it cannot be reused after a false
result. No existing payload is cloned or replaced by insertion.

Range transfer accepts fixed-width integer `start` and `count`, independently
signed or unsigned. They must be nonnegative, `start <= source.length`, and
`count <= source.length - start`. The target must have room for that count.
These checks use subtraction before forming an endpoint or combined length,
so extreme integers fail without overflow or partial mutation. This is a strict
checked interval, rather than the relative/clipped bounds of consuming `slice`.

The selected owners append in order; source survivors retain their relative
order. A zero count at any valid source boundary, including its end, succeeds
without reserving storage. Distinct empty arrays therefore accept `(0, 0)`.
Identical source and target arrays return false, including zero-count requests,
using the same local alias contract as other transfers. Both buffers are
retained; neither array binding is consumed and no element view escapes.

```ts
let pending: Array<Box<int64>> = [box(7), box(42), box(9)];
let ready: Array<Box<int64>> = [];
arrayBoxReserve(ready, 4);
arrayBoxPush(ready, box(1));
arrayBoxInsert(ready, 0, box(2));
arrayBoxTransferRange(ready, pending, 1, 1);
// ready contains [2, 1, 42]; pending contains [7, 9].
```

With sufficient capacity, push/insert/range transfer need no extra allocation
or release of existing Boxes. Constructing the incoming Box has its ordinary
allocation cost. Growth allocates only vector storage and moves existing handles;
invalid insert releases exactly its incoming Box. Insert shifts the suffix;
range transfer moves the interval and shifts source survivors. Push has the
usual amortized constant-time vector growth profile.

With C++ exceptions enabled, `reserve`, `push`, `insert`, `transfer`,
`transferAll` and `transferRange` return `false` if vector growth throws
`std::bad_alloc`. Both arrays keep their elements and capacities on a failed
transfer. For push and insert, the separately supplied Box is consumed even
on failure. Callers can continue to an explicit `delete`. Creating boxes
and evaluating arguments retain their existing allocation policies. Builds
with exceptions disabled still validate positions and lengths, but cannot
recover from allocator failure this way. See the
[bounded allocator test](verification/scalar-ranges.md#allocation-failure).

See the [runnable example](../examples/owned-array-insertion.kirsrc) and
[verification report](verification/owned-array-insertion.md).

## Synchronous payload callbacks

Transform, retain and count accept ordinary nonthrowing callbacks with
`(value: T)` or `(value: T, index: int64)` parameters. Transform returns a
replacement `T`; retain/count predicates return boolean. Each callback runs
once per original element, from first to last, with the original zero-based
index. Empty arrays invoke it zero times and return zero. Transform reports
the number updated; retain reports the number removed; count reports matches.
Callbacks receive independent payload values, not Box handles or references.
String values use the existing byte-string semantics, including embedded NUL
and arbitrary bytes. Their snapshots and callback work may allocate character
buffers; the collection algorithm itself does not grow its vector.

```ts
let values: Array<Box<int64>> = [box(40), box(7), box(9)];
const offset = 2;
arrayBoxTransform(values, (value: int64): int64 => value + offset);
const matches = arrayBoxCountIf(values, (value: int64): boolean => value == 42);
arrayBoxRetain(values, (value: int64): boolean => value == 42);
// values now contains [42], and matches is 1.
```

Named functions, generic callback inference, overload selection, typed const
arrows with lexical captures and copyable method receivers use the existing
synchronous callback pipeline. Lexical arrow captures require initialized const bindings, following the existing
closure policy. Captures are independent copies evaluated once before iteration. Owners, shared handles, tasks, channels and references are
not valid callback environments. In particular, a callback cannot capture the
array being traversed and mutate it reentrantly. Compute a needed scalar
observation before creating the callback instead. A possibly null function
requires a proven non-null fallback such as `candidate ?? keep`. Throwing
function values retain the existing rejection policy.

Transform mutates existing payloads rather than allocating replacement Boxes.
Retain compacts surviving owners in place and destroys exactly the rejected
owners by the end of the operation. It never reallocates the vector, changes
capacity or clones a Box. Count leaves elements, length and capacity
unchanged and works with const arrays. Transform/retain require mutable
bindings; borrowing is inferred through helper functions, records and source
modules. Temporary receivers stay alive throughout the call. All three
operations are linear in the original length, plus callback work. Copying a
heap-owning callback capture can have that value's normal copy-allocation cost;
for numeric/boolean payloads, scalar captures and the collection operations
themselves allocate no storage. String payload snapshots retain their normal
character-buffer copy costs.

The receiver, callback and capture environment are staged once in source order.
These operations retain ordinary exclusive-expression checks: put multiple
mutations of one array in separate statements. No callback, capture or element
view is stored in the array or escapes the invocation.

See the [runnable example](../examples/owned-array-callbacks.kirsrc) and
[verification report](verification/owned-array-callbacks.md).

## Standard algorithm names

The standard algorithm names also accept `Array<Box<T>>`. The compiler resolves
the input type before selecting the existing ownership-checked operation:

| Standard spelling | Explicit spelling | Callback/result contract |
| --- | --- | --- |
| `map` | `arrayBoxMap` | `(T[, int64]) => U`; independent copyable `Array<U>` |
| `flatMap` | `arrayBoxFlatMap` | `(T[, int64]) => [N]U` or `Array<U>`; one-level flatten |
| `reduce` / `reduceRight` | `arrayBoxReduce` / `arrayBoxReduceRight` | `(A, T[, int64]) => A`; mandatory independent seed |
| `findIndex` / `findLastIndex` | `arrayBoxFindIndex` / `arrayBoxFindLastIndex` | `(T[, int64]) => boolean`; index or `-1` |
| `some` / `every` | `arrayBoxSome` / `arrayBoxEvery` | `(T[, int64]) => boolean`; short-circuit boolean result |
| `countIf` | `arrayBoxCountIf` | `(T[, int64]) => boolean`; matching count |
| `find` / `findLast` | `arrayBoxFind` / `arrayBoxFindLast` | `(T[, int64]) => boolean`; `{ok: boolean, value: T}` |
| `findOr` / `findLastOr` | `arrayBoxFindOr` / `arrayBoxFindLastOr` | Same predicate; mandatory typed fallback; returns `T` |
| `forEach` | `arrayBoxForEach` | `(T[, int64]) => void`; ordered payload visitor |

Callbacks observe payload values `T`, not `Box<T>` handles. All these forms
borrow the owner array read-only; const arrays and forwarding through owning
records are accepted. The existing fixed/dynamic copyable-array contracts stay
in effect for their input types. A source function or local callable with the
same name retains ordinary name resolution; this dispatch applies to builtins.

```ts
const owners: Array<Box<int64>> = [box(4), box(2)];
const values = map(owners, (value: int64): int64 => value);
const decimal = reduce(owners,
  (acc: int64, value: int64): int64 => acc * 10 + value, 0); // 42
const first = findIndex(owners, (value: int64): boolean => value == 2); // 1
```

Input and callback/receiver expressions retain source evaluation order and run
once. Input factories, temporary record fields, captured callbacks, method
receivers and generic/overloaded callbacks use the same checks as the explicit
forms. Three independent KIR comparisons cover the standard map/fold/query
workloads and require byte-identical canonical modules.

`filter` and `toSorted` do not acquire an implicit Box-cloning contract. Use
`arrayBoxRetain`/`arrayBoxSort` for explicit mutation, or first map payloads into
ordinary copyable values when an independent filtered/sorted result is needed.

Input and callback preparation use separate full-expressions. A temporary borrow
used to construct an independent input or copyable capture ends before the next
stage. Stable input storage remains read-only borrowed throughout the operation.
Fold captures are prepared before the eager seed; moved-state checking follows
that order. Outer expressions still see each operand's strongest owner use.
Ordinary value-array staging requires recursively copyable types, including
callback signatures and generic constraints, so it cannot hide a borrowed `Ref`.

## Read-only value searches

`find`/`findLast` (or `arrayBoxFind`/`arrayBoxFindLast`) return an independent
`{ok: boolean, value: T}`. On absence, `ok` is false and `value` is the payload's
zero value. A successful zero/false/empty-string result is distinguished by `ok`.
`findOr`/`findLastOr` (or the corresponding `arrayBox...` names) return `T` and
require a fallback of that payload type. The fallback is an eager argument:
it is evaluated once after predicate captures and before any predicate calls,
even on empty input or a successful search.

Forward searches stop at the first matching original index; reverse searches
stop at the last. Both pass independent payload values to predicates, preserve
all stored Boxes and capacity, and return a copy of the selected payload. No
owner or element reference escapes. Empty input does not invoke the predicate.
Predicates must be proven non-null even on empty input. A callback can use an
existing non-null fallback such as `predicate ?? AlwaysFalse`.

```ts
const owners: Array<Box<string>> = [box("first"), box("last")];
const selected = findLast(owners, (value: string): boolean => value != "");
const fallback = findOr(owners, (value: string): boolean => false, "missing");
// selected.ok == true, selected.value == "last", fallback == "missing".
```

Searches use O(1) algorithm workspace. Integer payload searches with integer or
callable captures allocate/release nothing. Each candidate is copied into its
predicate frame; only a matching payload is copied again for the independent
result, avoiding a second retained string copy for every failed candidate.
String results/candidates/fallbacks, owning capture copies and callback bodies
retain their ordinary allocation costs. Runtime staging and ownership checks
follow the same capture-before-fallback rule as ordinary value-array searches.

See the [example](../examples/owned-array-find.kirsrc) and
[executed verification](verification/owned-array-find.md).

## Payload equality searches and relative access

| Source form | Explicit spelling | Result |
| --- | --- | --- |
| `indexOf(items, value[, start])` / `items.indexOf(value[, start])` | `arrayBoxIndexOf` | First matching original index, or `-1` |
| `lastIndexOf(items, value[, start])` / `items.lastIndexOf(value[, start])` | `arrayBoxLastIndexOf` | Last matching original index, or `-1` |
| `includes(items, value[, start])` / `items.includes(value[, start])` | `arrayBoxIncludes` | Whether a matching value exists from the normalized start |
| `items.at(index)` | `arrayBoxAt` | Independent `{ok: boolean, value: T}` payload copy |
| `items.read(index)` | `arrayBoxRead` | Existing checked non-relative payload read |

The first three compare payload values `T`, not Box identities, and use the
existing value equality contract: NaNs do not compare equal and signed zeroes do.
This is a static language API, not JavaScript `SameValueZero` compatibility.
Without a start, forward searches begin at zero and reverse searches at the
final element. An explicit start must be `int64`. Negative starts count from the
end; excessively negative starts clamp to zero for forward search and select no
positions for reverse search. Excessively positive starts select no forward
positions and clamp to the final reverse position. Empty arrays always miss.

`at` accepts any concrete fixed-width integer index. A negative signed index
counts from the end (`-1` is the last element); unsigned indices remain absolute.
Outside positions, including signed minima and `uint64` maximum, return
`{ok: false, value: zero}` without indexing the array. `read` retains its existing
absolute-index policy: negative positions are absent. Neither API transfers or
exposes a stored Box, and changing a returned string does not change the input.

```ts
const items: Array<Box<int64>> = [box(4), box(2), box(4)];
const first = items.indexOf(4);       // 0
const last = items.lastIndexOf(4);    // 2
const tail = items.at(-1);           // {ok: true, value: 4}
const absent = items.read(-1);       // {ok: false, value: 0}
```

Input, needle and optional position expressions are evaluated once in that
order. Stable input storage remains read-only borrowed while later operands are
prepared; independent temporary factory borrows end between those stages.
User-declared functions and visible extension methods retain ordinary lookup.
These operations preserve all Boxes, values, positions and capacity and use
O(1) workspace. Integer searches/accesses add no allocations/releases. Value searches compare
stored strings in place; needle preparation, returned string copies and user
factories retain ordinary costs.

See the [example](../examples/owned-array-value-access.kirsrc) and
[executed verification](verification/owned-array-value-access.md).

## Borrowed range mutations

`Array<Box<T>>` supports the following methods and explicit builtin spellings.
`T` is a supported scalar or string payload; the receiver must be mutable.

| Method | Explicit form | Result (`int64`) |
| --- | --- | --- |
| `xs.fill(value[, start[, end]])` | `arrayBoxFill(xs, value[, start[, end]])` | Number of selected positions written |
| `xs.copyWithin(target, start[, end])` | `arrayBoxCopyWithin(xs, target, start[, end])` | Number of selected positions copied |
| `xs.reverse()` | `arrayBoxReverse(xs)` | Array length |

Positions are `int64`. Negative positions count from the end; positions are
clipped to `[0, length]`, including both signed extremes. Ranges exclude the end.
Fill defaults to the complete array. Copy defaults its end to the array length
and clips its count to the destination space. Empty/reversed ranges do nothing.
Self-copy returns the selected count without copying payloads. Both overlap
directions preserve the original source values. These APIs return counts rather
than arrays and cannot be chained as array-returning JavaScript methods.

The receiver is mutably borrowed and remains usable afterwards. Input, value
and positions are evaluated once from left to right before mutation. Fill can
use a completed scalar snapshot such as `xs.fill(xs.read(0).value)`. An operand
cannot mutate or consume the held input; readonly and moved receivers reject.
Owning-record fields, independent temporary receivers and module-forwarded
helper calls retain these rules.

Fill and copy update existing Box payloads, preserving each positional Box
identity. Reverse rearranges Box handles. All operations retain length and
capacity and require O(1) algorithm workspace. Integer and boolean mutations
allocate no storage; string fill/copy may allocate ordinary character buffers.
String self-copy and reversal allocate nothing. Copying a string creates an
independent value; no shared payload alias or reference counter is introduced.
Cleanup remains automatic under the owner-storage policy.

[Executed range verification](verification/owned-array-ranges.md) records the
handwritten Go differential, identity/allocation checks and memory tools.

## Owner-preserving segment operations

`items.extract(start, end)` moves the selected owners into a new array
and leaves the other owners in `items`. Use `items.slice(start, end)`
when the entire input can be consumed. Both construct the result from a
C++ move range. See the [source example](../examples/scalar-intervals/kernels.pome)
and [verification results](verification/scalar-intervals.md).

| Method | Explicit form | Result |
| --- | --- | --- |
| `xs.extract(start[, end])` | `arrayBoxExtractRange(xs, start[, end])` | `Array<Box<T>>` owning the selected elements |
| `xs.erase(start[, end])` | `arrayBoxEraseRange(xs, start[, end])` | `int64` number of removed elements |
| `xs.rotateAt(pivot)` | `arrayBoxRotateAt(xs, pivot)` | `int64` original length |

The input is mutably borrowed and remains usable. Each `int64` position is
relative to the current length: negative values count from the end and both
signed extremes clip safely into `[0, length]`. Intervals exclude the end,
default to the current length and are empty when the end precedes the start.
For rotation the pivot is a position, not a modulo shift count: `[pivot, end)`
precedes `[0, pivot)`. Pivot zero/length and empty inputs are no-ops.

Extraction moves the original owners into a new independent vector, removes
those positions from the input and keeps the other elements in order. No Box
or string payload is cloned. A nonempty result requires one vector buffer;
an empty result allocates nothing. Dropping either array releases only its own
remaining elements. Erasure automatically destroys selected Boxes and payloads
without a result allocation. Rotation uses native handle moves without
allocation or destruction. All three preserve the input vector capacity.

Arguments are prepared once from left to right before mutation. Completed
scalar observations are allowed; changing or consuming the retained receiver
while preparing a position is rejected. Readonly/moved receivers and outstanding
references retain their ordinary checks. Owning-record fields/temporaries,
module-forwarded helpers, loop-local extracted results and whole-array
self-rebinding use the same automatic lifetime policy. Rebinding the entire
array replaces its buffer normally and can change capacity.

Extraction needs O(selected length) result storage and O(length) handle work;
erasure and rotation use O(1) algorithm workspace with O(length) work. This is
hosted storage with ordinary allocation-failure behavior, not a bounded heap.

See the [example](../examples/owned-array-segments.kirsrc) and
[executed segment verification](verification/owned-array-segments.md).

## Checked owner splicing

`xs.splice(start[, deleteCount[, ...incoming]])` and
`arrayBoxSplice(xs, start[, deleteCount[, ...incoming]])` return
`{ok: boolean, removed: Array<Box<T>>}` for a mutable `Array<Box<T>>`.
Incoming arguments must be matching `Box<T>` owners. The receiver is borrowed;
each incoming Box is consumed on both success and container-limit failure.

`start` is `int64`, relative to the current length when negative and clipped
into `[0, length]`. An explicit `int64` count is clamped to zero when negative
and to the available tail when too large; omitting it removes the whole tail.
Both signed extremes are valid. All incoming arguments require an explicit
count, so `xs.splice(position, 0, box(value))` inserts without removing anything.

On success, `ok` is true and `removed` owns the original selected Boxes in order.
Inserted owners appear at the clipped start; all surviving owners retain order
and identity. No Box or string payload is cloned. The result and input are
independent owners and clean themselves up automatically. A mutable result
supports `result.removed.extract(0)`; a temporary result can also transfer its
field through `xs.splice(...).removed`.

The receiver, start, count and insertions are prepared exactly once from left
to right. Incoming owners move before later arguments run. A completed scalar
snapshot of the receiver is permitted, while receiver mutation/consumption
during preparation, duplicate incoming owners and reads after their transfer
are rejected. Ordinary readonly, outstanding-view and call-alias rules remain.

A nonempty removed range allocates one result vector buffer. If final size fits
the input capacity, no input buffer is allocated; otherwise it grows once.
Insertion-only operations with spare capacity and empty no-ops allocate nothing.
The algorithm removes a range, appends prepared owners and rotates once, giving
O(length + incoming count) handle work instead of shifting the tail separately
for each inserted owner. Result storage is O(removed count); rotation uses O(1)
workspace.

The final length is checked by subtraction before addition. Container-size
failure returns `ok: false` and an empty removed array, preserving input
contents/capacity while automatically releasing prepared insertions. This check
is not a recoverable heap-exhaustion allocator: actual allocation failure keeps
the existing hosted profile. Bounded storage remains a separate implementation.

See the [example](../examples/owned-array-splice.kirsrc) and
[executed splice verification](verification/owned-array-splice.md).

## Predicate-directed owner transfer and removal

`xs.extractIf(predicate)` / `arrayBoxExtractIf(xs, predicate)` return a new
`Array<Box<T>>` owning all selected original Boxes. `xs.removeIf(predicate)` /
`arrayBoxRemoveIf(xs, predicate)` destroy selected Boxes and return an `int64`
count. Both mutably borrow the input and retain its capacity. Selected output
and surviving input each keep their original relative order and Box identities.
No Box is cloned, and scope cleanup remains automatic.

The callback has `(value: T) => boolean` or
`(value: T, index: int64) => boolean` form. It runs exactly once per original
position, in ascending order; indices refer to the input before compaction.
Payloads are independent values, so string snapshots may allocate. Copyable initialized-`const`
lexical captures and bound value-method receivers follow the existing callback
rules; they are prepared before any element moves. Raw owner/view captures and
possibly-null callbacks without a proven fallback are rejected.

Input, callable and recorded capture expressions are prepared once in source
order. Completed scalar snapshots of the input are allowed. Mutation or
consumption of the held receiver while preparing a capture, readonly/moved
inputs, live views and captures reading an owner after its transfer are rejected.
Independent factory borrows finish between preparation stages. Extracted output
can be passed directly to another function or selected with the ordinary owner
flow rules. Whole-array rebinding retains normal replacement costs/capacity.

These operations use one pass and O(length) work. `removeIf` adds no algorithm
storage. `extractIf` allocates its result buffer only on the first match,
reserving the number of remaining candidates as an upper bound. Thus it makes
at most one result-buffer allocation, with capacity that may exceed the number
selected; no matches allocate no result buffer. This tradeoff avoids a second
predicate pass and repeated buffer growth. String snapshots, value captures,
user factories and predicates retain their ordinary costs. The hosted profile
does not promise bounded heap or recoverable exhaustion.

See the [example](../examples/owned-array-predicates.kirsrc) and
[executed predicate verification](verification/owned-array-predicates.md).

## Borrowed payload comparisons

| Source form | Explicit spelling | Contract |
| --- | --- | --- |
| `sameValues(left, right)` / `left.sameValues(right)` | `arrayBoxEqual` | Equal lengths and equal payloads at every position |
| `startsWith(items, prefix)` / `items.startsWith(prefix)` | `arrayBoxStartsWith` | Prefix payloads match the beginning of `items` |
| `endsWith(items, suffix)` / `items.endsWith(suffix)` | `arrayBoxEndsWith` | Suffix payloads match the end of `items` |

Both arguments must be matching `Array<Box<T>>` types. Comparisons borrow both
arrays read-only, including const bindings, owning-record fields and temporary
results. They compare payloads rather than Box identity. Two independently
allocated arrays can therefore contain the same values. Empty arrays compare
equal, and an empty prefix/suffix matches any input. A candidate longer than its
input cannot be a prefix or suffix. Array forms accept exactly two operands;
string start-position overloads retain their existing separate contract.

```ts
const items: Array<Box<string>> = [box("first"), box("last")];
const copy: Array<Box<string>> = [box("first"), box("last")];
const equal = items.sameValues(copy);       // true; distinct Boxes
const prefix = items.startsWith([box("first")]);
const suffix = endsWith(items, [box("last")]);
```

Equality follows existing payload equality. Signed zeroes compare equal; NaNs
do not. An array containing a NaN consequently fails `sameValues` even when
compared with itself. The compiler does not replace value comparison with an
identity shortcut. No element reference or owner escapes, no input is moved,
and lengths, capacities, values and Box identities remain unchanged.

Arguments are prepared once from left to right. The first input remains
borrowed while the second is prepared. Factories for independent temporary
arrays can finish their transient borrows between stages; mutation of held
input and use after consume still reject.

Internal boolean observers compare storage in place without returning its
reference. This also removes per-candidate string snapshots from owner-array
`indexOf`, `lastIndexOf` and `includes`. Array comparisons add no allocation or
release, including for heap-owning strings. Search needle preparation retains
its ordinary value cost, independent of the number of candidates inspected.
Indexing and value-returning `at`/`read` still return independent copies. Literal
right arrays, user factories and other argument construction retain their
ordinary allocation costs.

These comparisons need O(1) algorithm workspace and inspect at most the right
array's length, stopping at the first mismatch. String equality retains its
ordinary character-comparison cost. Argument construction and user factories
remain outside these workspace and allocation counts.

See the [example](../examples/owned-array-comparison.kirsrc) and
[executed verification](verification/owned-array-comparison.md).

## Read-only payload visitors

`forEach`/`arrayBoxForEach` invoke a proven non-null, nonthrowing void callback
once for every element, in increasing original-index order. Empty arrays invoke
no callback. The result is `void`: it can be discarded as a call statement, but
cannot initialize a value or appear as an operand. Independent initialized-const
captures, including copyable callable/scalar environments, follow the existing
synchronous callback policy; mutable/escaping or owner-bearing environments are
not added. Application and native callbacks may perform their ordinary effects.

Visitors preserve every Box, stored payload, position and vector capacity, and
allocate no algorithm workspace. Integer visitors with integer/callable captures
allocate/release nothing. Owning string payload snapshots, capture copies and
callback bodies retain their ordinary costs. No element reference escapes.

See the [runnable example](../examples/owned-array-algorithms.kirsrc) and
[verification report](verification/owned-array-algorithms.md).

## Independent value mapping

`arrayBoxMap(items, callback)` accepts `(value: T[, index: int64]) => U` and
returns `Array<U>`. `U` must be an independent copyable value: a scalar, string,
record, fixed/dynamic array, map, or a recursively copyable combination. Owner
handles, borrowed references, shared handles, tasks and unconstrained generic
parameters cannot be hidden in the output or capture environment.

`arrayBoxFlatMap` accepts `(value: T[, index: int64]) => [N]U` or `=> Array<U>`
and returns `Array<U>`. It flattens exactly one level: fixed chunks of fixed
arrays produce a dynamic array of those fixed arrays, not a recursive flatten.
Chunks may be empty; the callback still runs once for every original element.
Both operations preserve input order and supply original zero-based indices.

The owner array is borrowed read-only, including const bindings, helper calls
and owning-record fields. Box identities, stored payloads, ordering and vector
capacity remain unchanged. Callbacks see independent payload snapshots; outputs
remain valid after the source owners leave scope. Ordinary output mutation has
no effect on those owners. Returned arrays can use the ordinary value-array
algorithms and copy semantics.

```ts
const owners: Array<Box<int64>> = [box(4), box(2)];
const values = arrayBoxMap(owners, (value: int64): int64 => value * 10);
const pairs = arrayBoxFlatMap(owners,
  (value: int64): int64[2] => [value, value + 1]);
const positive = arrayBoxFlatMap(owners,
  (value: int64): Array<int64> => value > 0 ? [value] : []);
```

Receiver, callback and independent captures are staged once in source order.
The existing non-null/nonthrowing and initialized-const capture rules apply;
saved immutable callbacks retain their non-null proof. Capturing callbacks are
supplied directly to the builtin rather than transported as escaping closure
objects through ordinary function parameters. Empty inputs return an empty
array without invoking the callback or allocating a result buffer.

Map reserves the final element buffer once. FlatMap with fixed nonzero chunk
length reserves the product after checking multiplication against `max_size`;
fixed-empty chunks need no output buffer. Private chunk elements are moved into
the result and each chunk is released before the next callback. Dynamic chunks
are evaluated in one pass and use ordinary vector growth, without a second
callback pass to count output elements. Packed boolean chunks are supported.

There is no Box allocation or release from these algorithms. Independent string
payload snapshots, captures, output values and callback bodies retain their
normal costs. Scalar map/fixed-chunk probes require only one final output-buffer
allocation; long-string output probes require only that buffer and the final
string buffers, with no intermediate string duplication. The output and any
dynamic callback chunks use hosted storage; this is not a bounded-memory or
allocation-failure recovery profile.

See the [runnable example](../examples/owned-array-map.kirsrc) and
[verification report](verification/owned-array-map.md).

## Seeded owner folds

`arrayBoxReduce(items, callback, seed)` and `arrayBoxReduceRight` accept
`(accumulator: A, value: T[, index: int64]) => A`. The initial value is required
and determines the exact result type. `A` can be a scalar, string, fixed or
dynamic copyable array, map, or copyable record, including nested combinations.
Owner-bearing values, references, shared handles, tasks and unconstrained
generic parameters cannot serve as accumulators or captured environments.

Both operations borrow the owner array read-only, including through const
bindings, helper calls and owning-record fields. Each callback receives an
independent payload and accumulator value. The generated C++ moves these
private values into the callback frame; no element owner or reference escapes.
Returned state becomes the next accumulator. Existing non-null/nonthrowing
callback and initialized independent const-capture rules apply. Saved immutable
function pointers retain their non-null proof, including const aliases; nullable
or mutable bindings still require an explicit proven fallback. Capturing
callbacks are supplied directly to the builtin, rather than transported through
ordinary function parameters as escaping closure objects.

Forward reduction visits indices `0..n-1`; reverse reduction visits `n-1..0`.
An indexed callback always receives the original zero-based index. Empty arrays
return the independently materialized seed and invoke no callback. A singleton
invokes the callback once. Receiver and callback expressions are evaluated
first, followed by capture/receiver snapshots, then the eager seed, exactly
once even for empty input. A variable seed retains its own value.

```ts
const items: Array<Box<int64>> = [box(4), box(2)];
const decimal = (acc: int64, value: int64): int64 => acc * 10 + value;
const left = arrayBoxReduce(items, decimal, 0);       // 42
const right = arrayBoxReduceRight(items, decimal, 0); // 24

type Summary = { count: int64; total: int64 };
const summary = arrayBoxReduce(items,
  (acc: Summary, value: int64): Summary =>
    ({ count: acc.count + 1, total: acc.total + value }),
  { count: 0, total: 0 });
```

Folds preserve Box identities, payloads, element order and array capacity.
They use O(1) algorithm workspace and invoke the callback exactly n times.
Reverse traversal checks a nonzero cursor before decrementing. Scalar payloads,
accumulators and captures add no allocation/release. String snapshots, container
or capture copies and callback bodies retain their ordinary costs; this is not
a bounded-memory promise for heap-owning accumulator types.

See the [runnable example](../examples/owned-array-fold.kirsrc) and
[verification report](verification/owned-array-fold.md).

## Short-circuit owner queries

`arrayBoxFindIndex`, `arrayBoxFindLastIndex`, `arrayBoxSome` and `arrayBoxEvery`
accept `(value: T[, index: int64]) => boolean`. They borrow the owner array
read-only, so const arrays and read-only forwarded parameters are accepted.
Predicates receive independent payload values and original zero-based indices,
never Box handles or aliases into vector storage. Existing initialized-const,
independent copyable capture and non-null/nonthrowing callback rules apply.
Capturing predicates are supplied directly to the query builtin; ordinary
function parameters remain function pointers, not general closure environments.
A helper can construct its own synchronous predicate from independent values.

`arrayBoxFindIndex` scans from the beginning and stops at the first match.
`arrayBoxFindLastIndex` scans from the end and stops at the first match in that
direction; indices retain their original meaning. Both return `int64` and use
`-1` when nothing matches. `arrayBoxSome` scans forward until a match;
`arrayBoxEvery` scans forward until a nonmatch. Empty arrays return `-1`,
`-1`, `false` and `true` respectively, without invoking the predicate.
Receiver, callback and capture expressions are still staged once in source
order, including for empty input.

```ts
const items: Array<Box<int64>> = [box(42), box(7), box(42)];
const first = arrayBoxFindIndex(items, (value: int64): boolean => value == 42); // 0
const last = arrayBoxFindLastIndex(items, (value: int64): boolean => value == 42); // 2
const any = arrayBoxSome(items, (value: int64, index: int64): boolean => index > 0 && value == 42);
const positive = arrayBoxEvery(items, (value: int64): boolean => value > 0);
```

Queries preserve every owner, element order, payload and vector capacity.
They use O(1) algorithm workspace and visit at most n elements, stopping
immediately once their result is determined. Scalar queries with scalar
captures allocate/release nothing. Owning string snapshots, capture copies
and callback bodies retain their ordinary costs; an early match avoids later
payload snapshots as well as later predicate calls. Reverse traversal tests
for a nonzero cursor before decrementing, including on empty arrays.

See the [runnable example](../examples/owned-array-queries.kirsrc) and
[verification report](verification/owned-array-queries.md).

## Stable owner sorting

`arrayBoxSort(items, compare)` requires `(left: T, right: T) => signed integer`.
A negative result chooses left before right; zero preserves the input order.
`arrayBoxSortBy(items, key)` accepts `(value: T[, index: int64]) => K`, where
`K` is a fixed-width integer, boolean, string or guarded native enum. Keys are
computed exactly once per original element, in original index order. Float
keys are rejected because of NaNs; an explicit comparator or an integer
representation supplies the intended ordering.

Both operations mutate the borrowed array and return its length, preserving
Box identity, element count and vector capacity. Equal keys retain their
previous order. Empty arrays return zero without invoking callbacks. Singleton
comparison sort invokes no comparator; singleton key sort invokes its key once.
Callback/capture preparation retains normal once-evaluated staging even for
empty input. The existing non-null, nonthrowing and independent-capture rules
apply, including inferred mutable borrowing through helper functions/records.

```ts
let values: Array<Box<int64>> = [box(43), box(42), box(7)];
arrayBoxSort(values, (a: int64, b: int64): int64 => a < b ? -1 : (a > b ? 1 : 0));
arrayBoxSortBy(values, (value: int64): boolean => value != 42);
// values now contains [42, 7, 43], with every original Box retained.
```

Sorting merges bounded runs of indices, then applies the inverse permutation
by swapping existing owner handles. It uses two temporary index buffers, plus
a key buffer for nontrivial key sorting. It never creates a replacement owner
vector. Index arithmetic is bounded by remaining run lengths before addition;
comparison/key callbacks do not supply indices. Each comparison consumes an
index, so contradictory/stateful comparator results cannot prevent progress or
violate a native sorting algorithm's strict-order precondition. A meaningful
ordering still requires a consistent comparator. Its comparison count/order is
not a language guarantee; the key callback's once-per-element order is.

Time is O(n log n) comparisons plus callback work and O(n) permutation;
workspace is O(n). Key extraction itself invokes n callbacks. No Box is cloned
or destroyed by sorting. String payload snapshots, key/capture copies and
callback bodies retain their ordinary allocation costs. Integer singleton/empty
cases need no sorting workspace; heap-owning values can still allocate while
preparing captures or reading a singleton key. This remains a hosted operation,
without a bounded-memory or allocation-failure-recovery guarantee.

See the [runnable example](../examples/owned-array-sort.kirsrc) and
[verification report](verification/owned-array-sort.md).

## Functions, control flow and modules

Private functions infer read-only borrowing, mutable borrowing or consumption
from their bodies and calls, including forwarded functions. Direct record fields
can hold these arrays and participate in checked borrowing. Temporary record
fields retain the containing record through a call. Whole owning records can
transfer; named-record partial moves retain their existing rules.

Matching arrays can be selected lazily. Loop backedges must restore a consumed
outer array before the next iteration, so this pattern is valid:

```ts
let items: Array<Box<int64>> = [];
for (let i = 0; i < 42; i++) {
  items = append(items, box(i));
}
```

Concrete Box-bearing aliases can be exported, re-exported and imported between
source modules:

```ts
export type Item = Box<int64>;
export type Owners = Array<Item>;
```

Type publication creates no object and does not expose a C/C++ public ABI.
Ordinary use sites still undergo ownership and lifetime checks.

## Native storage and verification

The C++ representation is a `std::vector` of the existing private
`std::unique_ptr`-based Box values. Whole-vector movement and reversal allocate
no additional Box or vector storage. Numeric/boolean payload reads and writes allocate no storage. String value
reads/writes can allocate character buffers while retaining their Box owner.
Growth, concatenation and slicing may allocate vector buffers, while each new
Box retains its normal allocation cost. No reference counter is introduced.
Scope exit automatically releases the vector buffer and all remaining owners.

This is hosted storage, not a bounded allocator or recoverable allocation-failure
profile. Named-record partial moves, general nested move-only containers,
aggregate/nested Box payloads, escaping element views and callbacks receiving Box
handles or element references remain separate implementation work. The retained Go target rejects
these arrays. These limits describe connected implementations rather than a
permanent language prohibition on native ownership mechanisms.

[Extraction verification](verification/owned-array-extraction.md) covers destructive
operations and capacity reuse. [Executed verification](verification/owned-arrays.md) records Koichiro gates,
handwritten Go comparisons, sanitizer/Valgrind results and allocation probes.

For string-specific ownership, lexical references and allocation behavior, see
[owned strings](cpp-string-owners.md) and [executed verification](verification/string-owners.md).

## Explicit owner copies and value snapshots

```ts
const original: Array<Box<int64>> = [box(20), box(22)];
let copy = original.clone();
const tail = original.cloneRange(int64(-1));
const values = original.toValues();
const changed = arrayBoxWrite(copy, 0, 99); // original still holds 20, 22
```

| Method | Explicit builtin | Result |
| --- | --- | --- |
| `items.clone()` | `arrayBoxClone(items)` | A fresh `Array<Box<T>>`, with new owners containing copied payloads |
| `items.cloneRange(start[, end])` | `arrayBoxCloneRange(items, start[, end])` | Fresh owners for the clipped half-open range |
| `items.toValues()` | `arrayBoxToValues(items)` | An independent `Array<T>` of copied payloads |

All three read-only borrow their receiver, including `const` arrays, and retain
its owner identities, length and capacity. They never transfer original Boxes.
`cloneRange` requires `int64` positions: negative positions count from the end,
bounds are clipped to `[0, length]`, omitted end means length, and reversed or
empty ranges produce an empty array. Receiver and endpoints are evaluated once,
in source order; endpoint preparation cannot mutate or consume a held receiver.
Independent receiver factories finish before endpoint factories.

Copying is explicit and costs O(selected length) work. Nonempty results reserve
one vector buffer; Box copies additionally allocate one owner per payload.
Owning strings copy character storage where required. Empty results allocate no
buffer or Boxes. Results use ordinary automatic cleanup and can outlive or be
changed independently of their source. The hosted-memory requirement remains.

See the [example](../examples/owned-array-clones.kirsrc) and
[verification report](verification/owned-array-clones.md).

## Reading with a default

```ts
const items: Array<Box<int64_t>> = [box(13), box(17)];
const last = items.atOr(-1, 0);      // 17
const missing = items.readOr(-1, 0); // 0
```

Both methods borrow the array and return a value of type `T`. An empty array
or an out-of-range index returns the supplied default. Only `atOr` counts
negative indices from the end. A stored `false`, zero or empty string is
a hit. A returned string has independent storage.

The receiver, index and default are evaluated once in that order, including
on a hit. Use an explicit branch on `.read(i).ok` or `.at(i).ok` to compute
an expensive default only on a miss. Mutating the borrowed array while
evaluating an argument is rejected. See the
[runnable example](../examples/scalar-ranges/fallback.pome) and
[verification results](verification/scalar-owner-access.md).

## Direct vector operations

For `Array<Box<T>>`, these methods map directly to members of the underlying
C++ vector. In particular, swapping two arrays does not traverse the elements.

| Pomeranian | C++20 | Result |
| --- | --- | --- |
| `items.empty()` | `items.empty()` | Boolean, also available on a read-only array |
| `items.swap(other)` | `items.swap(other)` | `void`. Exchanges the two buffers, including their lengths and capacities |

```ts
let ready: Array<Box<uint64_t>> = [];
let pending: Array<Box<uint64_t>> = [box(x), box(y)];
ready.swap(pending);
const drained = pending.empty();
const swapped = ready.swap(0, 1);
```

Both arrays must be mutable and have the same element type for the
one-argument swap. The two-index overload exchanges individual elements
within one array and reports whether the indices were valid. See the
[isolated machine code and ownership checks](verification/scalar-ranges.md).

## Basic mutating methods

Owner arrays accept these method forms of the existing prefixed builtins:

| Method | Explicit builtin | Result / effect |
| --- | --- | --- |
| `items.write(index, value)` | `arrayBoxWrite(items, index, value)` | Checked `boolean`; changes the payload of an existing Box |
| `items.replace(index, owner)` | `arrayBoxReplace(items, index, owner)` | Checked `boolean`; consumes a matching replacement Box |
| `items.push(owner)` | `arrayBoxPush(items, owner)` | `boolean`; consumes one Box and appends it |
| `items.insert(index, owner)` | `arrayBoxInsert(items, index, owner)` | Checked `boolean`; consumes a Box and inserts before an index in `0..length` |
| `items.pop()` | `arrayBoxPop(items)` | `{ok, value}`; removes the last Box and returns its independent payload |
| `items.shift()` | `arrayBoxShift(items)` | `{ok, value}`; removes the first Box and returns its independent payload |
| `items.removeAt(index)` | `arrayBoxRemove(items, index)` | Checked `{ok, value}`; removes one Box and returns its independent payload |
| `items.reserve(count)` | `arrayBoxReserve(items, count)` | `boolean`; prepares capacity without changing length |
| `items.capacity()` | `arrayBoxCapacity(items)` | `int64`; read-only capacity query |
| `items.swap(first, second)` | `arrayBoxSwap(items, first, second)` | Checked `boolean`; swaps original owner handles |
| `items.move(from, to)` | `arrayBoxMove(items, from, to)` | Checked `boolean`; moves an original owner to the destination index, shifting intervening handles |
| `items.clear()` | `arrayBoxClear(items)` | `int64`; destroys all element owners and returns the removed count |
| `dest.transfer(src, i)` | `arrayBoxTransfer(dest, src, i)` | Append the owner from position `i` and remove its original slot |
| `dest.transferRange(src, start, count)` | `arrayBoxTransferRange(dest, src, start, count)` | Append a contiguous group in source order |
| `dest.transferAll(src)` | `arrayBoxTransferAll(dest, src)` | Append all owners and empty the source |
| `left.exchange(right, i, j)` | `arrayBoxExchange(left, right, i, j)` | Exchange one owner in each array |
| `items.truncate(count)` | `arrayBoxTruncate(items, count)` | Checked `boolean`; destroys the tail only when count is in `0..length` |

The four two-array methods return a boolean. They are Pomeranian operations
built from C++ vector primitives. Transfers reject identical source and
destination arrays, while indexed exchange permits them. A transfer keeps
the destination prefix, unlike swapping whole buffers.

These methods produce the same KIR as the explicit builtins. All receivers are
mutably borrowed except the read-only `capacity` query. Mutating a `const` array
is rejected. Indexes accept the supported fixed-width integer types; checked
positions are nonnegative, rather than negative offsets. Failed reads/removals
return `ok: false` and a default payload, leaving the array intact. Incoming
Boxes are consumed and automatically destroyed even when insertion/replacement
fails. Removing a Box returns its payload value, not the Box owner itself.

Core mutators prepare their receiver and operands once in source order, then
perform the mutation. Independent factories may use the same context in separate
stages. A receiver factory that consumes a value invalidates later reads of
that value. A stable receiver can be read for an independent scalar snapshot,
including `items.write(0, items.read(0).value + 1)`, while it cannot be mutated
or consumed during argument preparation. Live views of its storage prevent
mutation. Aliasing restrictions of enclosing calls still apply.

Visible declared extension methods retain their usual precedence and diagnostics.
Ordinary copyable arrays retain their existing operation contracts; in
particular their extraction result has `{ok, value, rest}`. These owner-array
methods are not a claim of JavaScript Array compatibility. Integer writes and
handle reordering do not clone owners. Prepared insertion uses retained capacity;
strings and returned payload values retain their ordinary copy costs.

See the [example](../examples/owned-array-methods.kirsrc) and
[verification report](verification/owned-array-methods.md).

Incoming `box(...)` expressions in `push` and `insert` receive the destination
payload type as context, just as replacement and owner-array literals do. For
example, `bytes.push(box(20))` works for `Array<Box<uint8>>`; `box(256)` is
rejected there. Explicitly mismatched typed payloads are not reinterpreted.

When multiple extractions or other mutations use the same receiver, prepare
each result in its own statement before combining their payloads. This retains
unambiguous evaluation order in the emitted C++:

```ts
const last = items.pop();
const first = items.shift();
const total = last.value + first.value;
```
