# C++ references and pointers to scalars, structs and fixed arrays

Use a local alias to read or update the same scalar through multiple names.
This example returns `42`. The read through `view` observes all three updates.

```ts
function result(): int64 {
    let value = 38;
    let edit: CppRef<int64> = value;
    const view: CppRef<int64> = value;
    let next: CppRRef<int64> = move(value);
    const p: CppPtr<int64> = addressOf(value);
    edit++;
    next += 2;
    p[0]++;
    return view;
}
```

| Declaration | C++ binding | Effect |
| --- | --- | --- |
| `let edit: CppRef<T> = x` | `T&` | Writes update `x`. |
| `const view: CppRef<T> = x` | `const T&` | Reads observe later changes to `x`. |
| `let next: CppRRef<T> = move(x)` | `T&&` | Binds to `static_cast<T&&>(x)`. The name `next` is itself an lvalue. |
| `const p: CppPtr<T> = addressOf(x)` | `T* const` or `const T* const` | The address is fixed. The mutability of `x` determines whether `p[0]` is writable. |

Binding the rvalue reference alone does not move an object or clear its value.
The declarations require no heap allocation. Returning a scalar reads its
current value by copy. The managed `Ref<T>` API remains separate.

For a derived object, see [local base views](cpp-class-inheritance.md).
Those views have their own nominal type and escape checks.

## Explicit scalar allocation

A local `CppPtr<T>` can also own a single scalar. Use the same scalar type
in the pointer declaration and the initializer. Copy the result before
deleting the object.

```ts
function result(): int64_t {
    const p: CppPtr<int64_t> = new int64_t(40);
    p[0] += 2;
    const total = p[0];
    delete p;
    return total;
}
```

The hosted C++ output uses ordinary `new T(value)` and `delete p`.
An allocation exception leaving a nonthrowing function terminates the
program. The compiler marks the allocation for Koichiro ownership checks.
A borrowed pointer from `addressOf` or a pointer parameter cannot be deleted.

Several scalars can be live at once. Each continuing path through an
`if` must leave the same set of outer pointers live. An arm can return
early after releasing every live allocation. Here both arms release
`first` and the continuation still owns `second`.

```ts
function combine(x: uint64_t, y: uint64_t): uint64_t {
    const first: CppPtr<uint64_t> = new uint64_t(x);
    const second: CppPtr<uint64_t> = new uint64_t(y);
    if (first[0] > second[0]) {
        second[0] += first[0];
        delete first;
    } else {
        second[0] ^= first[0];
        delete first;
    }
    const result = second[0];
    delete second;
    return result;
}
```

A nested block can release an outer pointer. A new allocation made
inside that block must be released before the block ends. If a subsequent
allocation throws, the generated handler deletes the still-live scalars
in reverse acquisition order before calling `std::terminate`.

Use this form inside nonthrowing functions. While an allocation is live,
use scalar operations, nested blocks, conditionals and synchronous
nonthrowing local calls. Callees can borrow pointees through reference or
pointer parameters. Release before switches and additional local aliases.
Heap allocation of arrays, escaping pointers and freestanding allocation
remain outside this profile. See the [comparison with handwritten C++](verification/scalar-lifetimes.md).

### Copying data into a fixed array

While a scalar allocation is live, a fixed array of scalar values can
receive copies, including the bytes produced by [integer encoding](cpp-byte-order.md).
Element writes and compound updates operate on the array. A read of a
temporary such as `toBytesBE(word[0])[0]` also copies the selected byte.

```ts
export c function replaceTag(x: uint64_t, y: uint64_t): uint64_t {
  const word: CppPtr<uint32_t> = new uint32_t(x as uint32_t);
  let bytes = toBytesBE(word[0]);
  bytes[0] = y as uint8_t;
  delete word;
  return fromBytesBE<uint32_t>(bytes) as uint64_t;
}
```

The array remains valid after `delete`. See the [fixed array comparisons](verification/scalar-bytes.md).

### Working with nested records and arrays

Fixed arrays and structural records can be nested while a scalar pointer
is live. Assign a whole row, replace a field, or use a compound update on
a scalar element. A row copied into a local keeps its own values.

```ts
export c function copyRow(x: uint64_t, y: uint64_t): uint64_t {
  const word: CppPtr<uint64_t> = new uint64_t(x);
  let grid = [[word[0], y], [y, x]];
  const original = grid[0];
  grid[0][1] += word[0];
  delete word;
  return grid[0][1] ^ original[1];
}
```

A whole-value copy requires every leaf to be a fixed-width integer,
floating-point value, boolean or native enum. When updating one field,
only the destination and the expressions used in the write need to qualify.
See [nested value comparisons](verification/scalar-fields.md).

### Borrowing existing storage

A scalar allocation may coexist with an existing `Box` or `Array`. The
following example updates the payload of a box and the adjacent scalar
field. The enclosing record retains both fields after `delete word`.

```ts
export c function updateCounter(x: uint64_t, y: uint64_t): uint64_t {
  let item = {count: box(x), mask: y};
  const word: CppPtr<uint64_t> = new uint64_t(y);
  boxWrite(item.count, boxRead(item.count) ^ word[0]);
  item.mask = word[0] + x;
  delete word;
  return boxRead(item.count) + item.mask;
}
```

Use an existing variable or a path of named fields as the receiver.
For scalar elements, the following operations can run while the pointer
is live.

| Receiver | Operations | Result |
| --- | --- | --- |
| `Box<T>` | `boxRead(owner)`, `boxWrite(owner, value)` | Copy or replace the payload in place |
| `Array<T>` | `len(items)`, `items.read(i)`, `items.at(i)` | Length or a checked copy with `ok` and `value` |
| `Array<T>` | `items.readOr(i, fallback)`, `items.atOr(i, fallback)` | Element or the eagerly evaluated fallback |
| `Array<Box<T>>` | `len(items)`, `items.capacity()`, `items.read(i)`, `items.at(i)`, `items.write(i, value)` | Size, capacity, checked payload copy or a boolean indicating a successful update |

`at` and `atOr` count negative indices from the end. `read`, `readOr` and
`write` treat negative indices as out of range. For an ordinary dynamic
array, use read-only index and fallback expressions that allow the compiler
to borrow the receiver. Evaluate effectful expressions before allocation
when they would force a vector copy.

See [borrowing checks](verification/scalar-borrows.md) for examples of
receiver selection and argument evaluation order.

### Moving existing owners

Create boxes and arrays before the raw allocation. A declaration or assignment
can transfer an existing named `Box<T>`, `Array<Box<T>>`, or record with
these direct owner fields and plain scalar, fixed array or record fields.
The box payload must be a scalar. A direct owning field can also receive
a whole matching owner, as in `page.count = incoming`.

```ts
export c function moveBox(x: uint64_t, y: uint64_t): uint64_t {
  let owner = box(x);
  const word: CppPtr<uint64_t> = new uint64_t(y);
  let next = owner;
  boxWrite(next, boxRead(next) + word[0]);
  delete word;
  return boxRead(next);
}
```

The declaration transfers storage to `next`. Reading `owner` afterwards
is an error. The raw pointer remains independent and still needs its own
`delete`. Moving a single field out of a record is unsupported.

A mutable `Array<Box<T>>` can also use these methods while a scalar pointer
is live.

| Operations | Effect |
| --- | --- |
| `empty()`, `swap(other)` | Query emptiness or exchange whole buffers |
| `transfer(src, i)`, `transferRange(src, start, count)`, `transferAll(src)` | Append owners from another named array |
| `exchange(other, i, j)` | Exchange two owners across arrays |
| `fill(value, start, end)`, `copyWithin(target, start, end)` | Update payloads without moving boxes |
| `erase(start, end)`, `rotateAt(pivot)`, `reverse()` | Remove or reorder an existing range |
| `reserve(n)` | Request space for at least `n` elements |
| `push(owner)`, `insert(i, owner)`, `replace(i, owner)` | Consume an existing named box even when the operation returns `false` |
| `swap(i, j)`, `move(i, j)` | Reorder existing owners |
| `pop()`, `shift()`, `removeAt(i)` | Remove a box and return a checked payload copy |
| `truncate(n)`, `clear()` | Release removed owners |

For two-array operations both receivers must be named variables or named
field paths. The compiler still checks each index and payload expression.
See [direct vector operations and range examples](verification/scalar-ranges.md).

Release the pointer before copying an ordinary vector, constructing a fresh
box, creating local aliases, or making throwing or foreign C++ calls.
See [growth failure behavior](cpp-owned-arrays.md#in-place-growth-and-range-transfer)
and the [handwritten C++ comparisons](verification/scalar-moves.md).

### Iterating over a scalar allocation

The condition, body and update of a `while` or `for` loop can read and
modify scalar values through pointers allocated before the loop. Those
allocations must stay live on every `break`, `continue` and ordinary path
to the next iteration. Release them after the loop on the normal path,
including when the loop runs zero times.

```ts
export c function loopPost(x: uint64_t, y: uint64_t): uint64_t {
  const cursor: CppPtr<uint64_t> = new uint64_t(0);
  let sum = x;
  for (; cursor[0] < (y & 7); cursor[0] += 1) {
    if (cursor[0] == 2) { continue; }
    sum += cursor[0];
  }
  const result = sum ^ cursor[0];
  delete cursor;
  return result;
}
```

An allocation inside the body belongs to that iteration. Delete it before
leaving its block, including on paths through `break` or `continue`. An
inner loop can borrow it until control returns to the outer iteration.
Returning from the function while any owner is live is rejected. See the
[loop examples and comparison with C++](verification/scalar-loops.md).

### Returning from a loop

An early return can release scalars allocated outside the loop. Copy any
value needed by the caller before deleting its storage.

```ts
export c function findStep(x: uint64_t, y: uint64_t): uint64_t {
  const value: CppPtr<uint64_t> = new uint64_t(x);
  let n = y & 7;
  while (n != 0) {
    value[0] += n;
    if (n == (x & 3)) {
      const found = value[0] ^ y;
      delete value;
      return found;
    }
    n -= 1;
  }
  const result = value[0];
  delete value;
  return result;
}
```

Replacing `return found` with `break` would reach the read after the loop
with a deleted pointer. KIR rejects that path. An inner loop may also
release owners from several enclosing scopes before returning. The current
profile excludes `switch` and `try` between releasing an entry owner and
returning. See [early return verification](verification/scalar-loop-exits.md).

## Private function parameters

A direct call can borrow scalar storage for its duration. The following
function returns `42` even though `view` is read-only. Both arguments
designate the same variable and the write happens before the read.

```ts
function Observe(p: CppPtr<int64_t>, view: CppRef<const int64_t>): int64_t {
    p[0] += 2;
    return view;
}

function result(): int64_t {
    let value = 40;
    return Observe(addressOf(value), value);
}
```

| Parameter | Native parameter | Accepted argument |
| --- | --- | --- |
| `CppRef<T>` | `T&` | Writable scalar, native struct, fixed array, row, field, element, reference or `p[0]` |
| `CppRef<const T>` | `const T&` | The same forms, including read-only storage, or a temporary value |
| `CppRRef<T>` | `T&&` | `move(x)` for writable storage or a temporary value |
| `CppRRef<const T>` | `const T&&` | `move(x)` for writable or read-only storage, or a temporary value |
| `CppPtr<T>` | `T* const` | `addressOf(x)` or a pointer to writable storage |
| `CppPtr<const T>` | `const T* const` | The same forms, including pointers to read-only storage |

Signatures accept concrete scalars, native structs and fixed arrays of those types. An alias
requires an exact match. A direct call can pass an existing pointer along
to another function or pass its pointee by reference. With a nested alias
call, earlier value arguments retain their snapshots. For example, in
`Sum(x, Increment(x))`, the first value argument is read before the increment.

## Rvalue reference parameters

Use `move` to bind existing storage to an rvalue reference. The cast selects
the C++ value category. The function body determines what happens to the
object. Here the first call updates `value` in place. The second updates
a temporary. The function returns `42`.

```ts
function Bump(slot: CppRRef<int64_t>): int64_t {
    slot++;
    return slot;
}

function result(): int64_t {
    let value = 40;
    Bump(move(value));
    return Bump(value + 0);
}
```

Inside the function, `slot` is a named lvalue. It can be passed directly
to `CppRef<T>`. Passing it to another `CppRRef<T>` requires `move(slot)`.
A const parameter permits reads only. The same rules apply to a fixed
element such as `move(cells[1].count)` and to `move(ptr[0])`.

`CppRRef<T>` and `CppRef<const T>` parameters accept temporary literals,
arithmetic expressions, conversions, native struct and fixed array initializers, and direct
value-returning calls of the matching type. The temporary lasts through
the call. A later argument can update the source of a computed value
without changing that value. A reference to existing storage observes the
update.

## Members of returned structs as arguments

A direct call can borrow part of a returned native struct without a
separate local declaration. The factory runs once. Its result remains
alive until the receiving call finishes.

```ts
type Frame = struct { grid: int64_t[2][3]; };

function makeFrame(): Frame {
    return {grid: [[1, 2, 3], [4, 40, 6]]};
}

function update(row: CArrayRRef<int64_t[3]>): int64_t {
    row[1] += 2;
    return row[1];
}

function result(): int64_t {
    let i = 1;
    return update(makeFrame().grid[i]);
}
```

This returns 42. The update applies to the selected row of the temporary.
The same parameter accepts an existing row with `move(frame.grid[i])`.
In a call such as `mix(makeFrame().grid[i], next(i))`, selection happens
before `next` can change `i`.

| Argument from a returned native struct | Accepted reference parameters |
| --- | --- |
| Scalar, nested struct or fully indexed element of type `T` | `CppRef<const T>`, `CppRRef<T>`, `CppRRef<const T>` |
| Inline array or row with remaining shape `T[N]` | `CArrayRef<const T[N]>`, `CArrayRRef<T[N]>`, `CArrayRRef<const T[N]>` |

The element type and every remaining dimension must match. Mutable lvalue
references and pointers require existing storage. A standalone array
returned by value uses `std::array`. To borrow an element of that result,
bind the array to a local first.

## Local lifetime extension

A read-only `CppRef<T>` or a mutable or read-only `CppRRef<T>` can bind
a temporary of the exact type. The object lives until the reference's
enclosing block ends. A named source still requires `move(source)` for
an rvalue reference. Bind a temporary directly, without `move`.

```ts
type Cell = struct { count: int64_t; };

function Make(x: int64_t): Cell {
    return {count: x};
}

function result(): int64_t {
    let x = 37;
    const saved: CppRef<int64_t> = x + 3;
    x++;
    let count: CppRRef<int64_t> = Make(saved).count;
    count += 2;
    return count;
}
```

Here `saved` keeps the computed value 40 even after `x` changes. The
reference to `count` keeps the entire returned `Cell` alive. The program
returns 42. Supported temporary sources include literals, arithmetic,
explicit conversions, native struct and fixed array initializers and
functions returning a value.

For a function returning a native struct with a field
`grid: int64_t[2][3]`, the declaration
`let row: CArrayRRef<int64_t[3]> = makeFrame().grid[i]` keeps the
complete struct alive. The compiler evaluates the function and index
once and checks the selected row.

A function returning a standalone fixed array uses `std::array`.
Calling its subscript operator on a temporary does not extend the
array's lifetime. Bind the entire array first.

```ts
const row: CppRef<int64_t[3]> = makeRow();
const first: CppRef<int64_t> = row[0];
```

A mutable `CppRef<T>` and `addressOf` require existing storage.
Pointers into a lifetime-extended object may be formed through its
named binding and cannot escape that scope.

## Native structs and nested fields

Use a private helper to update a struct or one of its fields in place.
This example returns `42`. The two arguments refer to the same `count`
field through different paths.

```ts
type Cell = struct { count: int64_t; };

function Update(cell: CppRef<Cell>, observed: CppPtr<const int64_t>): int64_t {
    cell.count += 2;
    return observed[0];
}

function result(): int64_t {
    let cell: Cell = { count: 40 };
    return Update(cell, addressOf(cell.count));
}
```

To keep a field reference within the current scope, use
`let count: CppRef<int64_t> = packet.item.count`. A pointer to the same
field uses `const p: CppPtr<int64_t> = addressOf(packet.item.count)`.
A later write through `count` is visible through `p[0]`.

For a pointer to a struct, write `p[0].cell.count++`. A fixed array inside
the pointee keeps its own bounds, as in `p[0].levels[1] += 4`. A direct call
can borrow a nested field with `Bump(p[0].cell.count, 1)`. A read-only root
makes every field on the path read-only. By-value parameters still receive
independent copies. Returning a struct by value also creates a snapshot.
Changing the original after the call leaves the returned value unchanged.

## Whole fixed arrays and rows

A parameter of type `CppRef<int64_t[3]>` binds to a
`std::array<std::int64_t, 3>&`. All dimensions are part of the type.
Selecting a row preserves the original storage. This example returns
`42` after updating the second row.

```ts
function Increment(row: CppRef<int64_t[3]>): void {
    row[1] += 2;
}

function result(): int64_t {
    let grid: int64_t[2][3] = [[0, 0, 0], [1, 40, 3]];
    const ptr: CppPtr<int64_t[3]> = addressOf(grid[1]);
    Increment(grid[1]);
    return ptr[0][1];
}
```

In `ptr[0][1]` the first index dereferences the pointer to one array.
The second selects an element of that array. Returning a fixed array
by value creates an independent copy. Use `CppRef<const int64_t[3]>`
for a read-only view or `CppRRef<int64_t[3]>` with `move(grid[1])`
for an rvalue reference.

Assigning a new value to the entire fixed array preserves references to
its rows. Hosted builds emit a checked Koichiro `@invalidates()` contract
for simple fixed-storage helpers. A helper that calls another function may
still require additional evidence before Koichiro accepts a live reference
across that call.

## Inline C arrays and rows

Native struct fields use C arrays. A field declared as `int64_t[2][3]`
contains two rows of three integers. Use `CArrayRef` to bind a reference
to the field or a row and `CArrayPtr` to take its address.

```ts
type Frame = struct { grid: int64_t[2][3]; };

function Increment(row: CArrayRef<int64_t[3]>): void {
    row[1]++;
}

function result(): int64_t {
    let frame: Frame = { grid: [[1, 2, 3], [4, 41, 6]] };
    let grid: CArrayRef<int64_t[2][3]> = frame.grid;
    const ptr: CArrayPtr<int64_t[3]> = addressOf(grid[1]);
    Increment(ptr[0]);
    return frame.grid[1][1];
}
```

| Pomeranian parameter | C++20 parameter |
| --- | --- |
| `row: CArrayRef<int64_t[3]>` | `std::int64_t (&row)[3]` |
| `row: CArrayRef<const int64_t[3]>` | `const std::int64_t (&row)[3]` |
| `row: CArrayRRef<int64_t[3]>` | `std::int64_t (&&row)[3]` |
| `row: CArrayRRef<const int64_t[3]>` | `const std::int64_t (&&row)[3]` |
| `p: CArrayPtr<int64_t[2][3]>` | `std::int64_t (*const p)[2][3]` |
| `p: CArrayPtr<const int64_t[3]>` | `const std::int64_t (*const p)[3]` |

A local `const` reference is read-only. A local pointer keeps its address
and inherits the mutability of its target. The first `[0]` dereferences
one array. Subsequent indices select rows and elements. Ordinary element
access and `grid[i].length` accept runtime indices, which are evaluated
once and checked against the corresponding extent. A row reference
keeps its selected address even when the index changes. Fully indexed elements can use
`CppRef<T>` and `CppPtr<T>` as usual.

Use `move(frame.grid[i])` to pass an existing row to a `CArrayRRef`
parameter or to initialize a local rvalue reference. Inside the function
the named reference is an lvalue. Passing it on to another rvalue reference
requires `move(row)`. This changes the value category without copying the
row or transferring ownership of its enclosing struct.

C arrays cannot be assigned, returned or passed by value on their own.
The containing struct can still be copied. An inline array cannot bind to
`CppRef<T[N]>` or `CppPtr<T[N]>`, which require a `std::array` object.
There is no implicit decay to a pointer to the first element. Each
dimension must be nonempty and fit the native struct storage limits.

## Fixed array elements

A field or element can be borrowed directly. This function returns `42`.
The pointer and the reference select the same element.

```ts
function result(): int64_t {
    let values: int64_t[2][2] = [[0, 3], [40, 7]];
    let slot: CppRef<int64_t> = values[1][0];
    const ptr: CppPtr<int64_t> = addressOf(values[1][0]);
    slot += 2;
    return ptr[0];
}
```

## Runtime selection of fixed storage

```ts
function Flip(index: CppRef<int64_t>): int64_t {
    index = 1 - index;
    return index;
}

function Adjust(slot: CppRef<int64_t>, delta: int64_t): int64_t {
    slot += delta + 3;
    return slot;
}

function result(): int64_t {
    let values: int64_t[2] = [38, 7];
    let i = 0;
    return Adjust(values[i], Flip(i));
}
```

The first argument binds `values[0]`. The second changes `i` to one.
`Adjust` adds four to the original element and returns 42. When writing
the equivalent C++ by hand, bind the reference in a separate statement
to specify the same evaluation order.

Paths such as `frames[i].cells[j][k].count` can also be passed directly.
The compiler rejects out-of-range literals. It evaluates each runtime
index once and checks it against the current dimension before advancing
to the next subscript. A read-only root makes the entire path read-only.
A pointer to one object still permits only `ptr[0]`.

The receiver can change the input to a subscript. For example, if
`Advance` increments `cursor` through a reference, the second selection
below uses its updated value.

```ts
let cursor = bits % 3;
const first: CppRef<int64_t> = Make(x).samples[bits % 3];
const second: CppRef<int64_t> = Advance(cursor, x).samples[cursor % 3];
```

The C++ emitter can compute `bits % 3` early when `bits` is a private
unsigned value. It keeps the bounds check at the selection. The
[comparison program](../internal/cppfrontendtest/testdata/temporary_index_order/main.pome)
also reads from a third object to check that the new cursor persists.

## Current limits

- Storage bindings require an initialized scalar, native struct or fixed
  array of exactly the same type. A path can select a chain of named
  fields and fixed array elements. Empty arrays have no element to borrow.
  Aliases follow lexical scope.
  Owners and conversions that discard constness are rejected.
- A pointer to one object permits reads, assignments and updates through
  the literal index `[0]`. The address cannot be copied, captured, returned
  or rebound. Null pointers, offsets, array traversal and array allocation
  are outside this subset.
- Alias parameters require private, named, nonthrowing functions with fixed
  arguments and a scalar, native struct, fixed array or void result. Public and foreign signatures,
  deferred calls to these functions, callbacks, reference
  returns, lifetime extension through conditional expressions and overloads by value category
  remain outside this profile.
- Functions with aliases cannot also declare or call parameter-invariant
  contracts, use scalar atomic storage or update a compare-exchange expected
  value by reference. Those analyses currently track individual names.

The compiler requires Koichiro for these declarations and adds file-wide
`@refcheck` alongside ownership, bounds and initialization checks. The
[KIR representation](kir.md#c-local-aliases) retains the binding kind.

## Verification

See [index scheduling verification](verification/temporary-index-order.md) for evaluation order and Clang comparisons.
See [checked array field verification](verification/native-array-fields.md) for scalar and row selections,
reference contracts and optimized member updates. See [temporary argument verification](verification/temporary-arguments.md) for
borrowing members during calls and [temporary lifetime verification](verification/reference-temporaries.md) for
local reference initializers and native member lifetimes. See [indexed alias verification](verification/indexed-aliases.md) for
runtime indices and C array rvalue references. See [inline C array verification](verification/c-array-references.md) for
C array references, pointers and row lengths. See [fixed array reference verification](verification/fixed-array-references.md)
for whole objects and row projections. See [rvalue parameter verification](verification/rref-parameters.md) for
call-scoped temporaries and forwarding. See [array alias verification](verification/array-aliases.md) for fixed
array elements and [struct alias verification](verification/struct-aliases.md) for nested
fields, mutation and optimized C++ comparisons. See the [scalar parameter verification record](verification/alias-parameters.md) for
direct calls, argument evaluation order and read-only forwarding.

The [reference](../internal/cppfrontendtest/testdata/local_references) and
[pointer](../internal/cppfrontendtest/testdata/local_pointers) fixtures each
include an independent C++20 implementation. Each fixture matched all 768
input pairs (64 signed inputs and 12 bit patterns) under Clang 14 and GCC
11.4 on Linux x86_64. The generated programs passed UBSan, ASan with UBSan,
LSan and Valgrind Memcheck. The frontend also passed Memcheck when producing
KIR for both fixtures. The source tests rejected 24 invalid programs and
checked that a missing checker blocks C++ output.

| Checked input | Reported function-name entries | Memory functions | Verified | Red |
| --- | ---: | ---: | ---: | ---: |
| Frontend, 247 translation units | 881 | 99 | 27 | 0 |
| Generated reference fixture | 36 | 0 | 0 | 0 |
| Generated pointer fixture | 22 | 0 | 0 | 0 |

The frontend check covered ownership, bounds and initialization. Both
generated fixtures also enabled reference checks. Neither scalar fixture
contributed to the memory-function metric. Zero Red findings do not establish
complete lifetime coverage. The CLI checks passed and `pomec run` printed
`40` for the reference fixture and `42` for the pointer fixture.

Koichiro 0.4.3, commit `cde468df5460f4be1e9fcc75e49eac550a94c596`,
was built from a clean source archive with Nim 2.2.10 in release mode and
Ubuntu Clang 14.0.0. The checker SHA-256 was
`a895dd0461c21353b2110a779131e6b604fcd2c199c97d3c865e77f570e7a6fb`.
Relative to the [earlier 0.4.2 build](verification/control-ownership.md#checker-and-toolchain),
the checker tracks more moved-from class states and supports
`@valid_after_move`. These scalar fixtures require no such annotation.
The [0.4.3 release](verification/koichiro-v0.4.3.md) shares that source tree
and has the same [class reassignment issue](verification/koichiro-class-loop.md).

Run the targeted tests with Go 1.26.10 and Valgrind 3.18.1 available.

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendLocal(References|Pointers|Alias.*)$' -count=1 -v -timeout=25m
```
