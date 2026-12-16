# Native C++ structs

A `struct` type declares a plain C++ aggregate with the same member names,
types and order. This preserves the target compiler's layout, including any
padding between members.

```ts
type Packet = struct {
  tag: uint8;
  timestamp: uint64;
  ready: boolean;
};

function result(): uint64 {
  let packet: Packet = { tag: 1, timestamp: 41 };
  packet.timestamp = packet.timestamp + uint64(1);
  return packet.timestamp;
}
```

A plain struct can be passed or returned by value through a direct source
function. A write to a value parameter changes that function's copy.

```ts
function withTimestamp(packet: Packet, value: uint64): Packet {
  packet.timestamp = value;
  return packet;
}

function timestamp(): uint64 {
  const original: Packet = { tag: 1 };
  return withTimestamp(original, uint64(42)).timestamp;
}
```

| Pomeranian | C++20 equivalent |
| --- | --- |
| `type Packet = struct { tag: uint8; timestamp: uint64; ready: boolean; };` | `struct Packet { std::uint8_t tag; std::uint64_t timestamp; bool ready; };` |
| `let p: Packet = {};` | `Packet p{};` |
| `let p: Packet = { tag: 1, timestamp: 41 };` | `Packet p{.tag = 1, .timestamp = 41};` |
| `const copy: Packet = p;` | `const Packet copy = p;` |
| `function withTimestamp(packet: Packet, value: uint64): Packet` | `Packet withTimestamp(Packet packet, std::uint64_t value)` |
| `p.timestamp = 42;` | `p.timestamp = 42;` |
| `offsetOf<Packet>(timestamp)` | `offsetof(Packet, timestamp)` |
| `type Block = struct { words: uint64[3]; };` | `struct Block { std::uint64_t words[3]; };` |
| `type Tile = struct { cells: uint16[2][3]; };` | `struct Tile { std::uint16_t cells[2][3]; };` |
| `type Path = struct { points: Point[3]; };` | `struct Path { Point points[3]; };` |

A private function can update its caller's storage with a `CppRef<Packet>`
or `CppPtr<Packet>` parameter. The read-only forms are `CppRef<const Packet>`
and `CppPtr<const Packet>`. See [struct aliases and field arguments](cpp-local-aliases.md#native-structs-and-nested-fields).

Native structs can contain other native structs by value. Use the same field
syntax to initialize or replace an entire member or to access its fields.

```ts
type Frame = struct { version: uint8; packet: Packet; };

function timestampOffset(): int64 {
  let frame: Frame = { version: 1, packet: { tag: 2 } };
  frame.packet.timestamp = uint64(42);
  return offsetOf<Frame>(packet.timestamp);
}
```

The corresponding C++ declares `Packet packet;` in `Frame`. The offset
includes padding in both containing and nested structs.

Use `T[N]` in a native struct declaration for a C++ array member of `N`
scalar or native struct elements. The dimensions of `T[R][C]` follow C++ declaration order,
with `R` rows of `C` elements. Supply a nested literal to initialize multiple
dimensions. Empty or short initializers value-initialize the remaining
elements within each dimension.

```ts
type Block = struct { samples: uint64[3]; };
type Tile = struct { cells: uint16[2][3]; };

function sample(index: int64): uint64 {
  let block: Block = { samples: [12] };
  block.samples[2] = uint64(27);
  return block.samples[index];
}

function firstRowSecondCell(): uint16 {
  let tile: Tile = { cells: [[12], [7, 8]] };
  tile.cells[0][1] = uint16(27);
  return tile.cells[0][1];
}
```

For arrays of native structs, each element can be copied, replaced or
updated through a path to one of its members.

```ts
type Point = struct { x: uint16; y: uint16; };
type Path = struct { points: Point[3]; };

function updatePoint(index: int64): uint16 {
  let path: Path = { points: [{ x: 3, y: 5 }] };
  const saved = path.points[0];
  path.points[index] = saved;
  path.points[index].x = uint16(12);
  return path.points[index].x;
}
```

Array members support element reads and plain assignments, including through
nested structs. The compiler rejects out-of-range literal indices and checks
runtime indices before accessing storage. A native element store evaluates
the right-hand side before evaluating any indices, as in C++20. Each dimension
is checked before evaluation advances to the next subscript. Copying the
containing struct copies each element. Array member initialization uses an
array literal. Element access uses the complete index path.

`.length` returns the extent of the current dimension as `int64`.

```ts
type Tile = struct { cells: uint16[2][3]; };

function rowWidth(tile: Tile, row: int64): int64 {
  return tile.cells[row].length;
}

function result(): int64 {
  const tile: Tile = {};
  return tile.cells.length * 10 + rowWidth(tile, 1);
}
```

The example returns `23`. The receiver and each supplied index are evaluated
once, and runtime indices are checked before the length is returned.
After all dimensions are indexed, an element that declares its own
`length` field exposes that field through ordinary member access.

## Standalone fixed array values

Declare a standalone array of native structs with `Point[2]`. It emits
`std::array<Point, 2>`. Inside a native struct, the same field spelling
declares a C++ array member with inline storage.

```ts
type Point = struct { x: uint16; y: uint16 };
type Pair = Point[2];

function withX(points: Pair, index: int64, x: uint16): Pair {
  points[index].x = x;
  return points;
}

function result(): uint16 {
  const original: Pair = [{ x: 1 }, { x: 2 }];
  const changed = withX(original, 1, uint16(42));
  return changed[1].x;
}
```

Standalone values support whole copies, indexed replacements, nested member
updates and `.length`. Their literals supply one initializer per element,
and `Point[0]` uses `[]`. Rank is limited to eight and expanded storage
to 4096 units. Calls pass and return the array by value. Type aliases can
be shared across source modules using `export type` and `import type`.
Each subscript is evaluated and checked before the next one. An element
or member assignment evaluates its right-hand expression before the
destination subscripts.
[Standalone array verification](verification/native-struct-array-values.md)

The freestanding profile supports standalone arrays of integer and boolean
native structs when both the array and record caps are configured. Its
checked subscript uses the buffer and size from the same `std::array` and
emits an object without an exception-runtime dependency on the tested target.
[Freestanding array verification](verification/freestanding-native-struct-arrays.md)

## Numeric member updates

Numeric fields and fully indexed array elements also support compound
assignments and statement forms of `++` and `--`.

```ts
type Reading = struct { samples: uint16[3]; };

function bump(index: int64): uint64 {
  let reading: Reading = { samples: [10, 20] };
  reading.samples[index] += 5;
  reading.samples[index]++;
  return reading.samples[index] as uint64;
}

function result(): uint64 { return bump(1); }
```

Fixed-width integers support `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`,
`^=`, `<<=` and `>>=`. Floating-point members support the four arithmetic
assignments in the hosted profile. Compound assignments follow Pomeranian's
fixed-width numeric rules, including wrapping arithmetic and checked shift
counts. The right-hand expression runs first, and the member's index
expressions run once each in path order.

Named initializer fields follow the declaration order. Omitted members
are value-initialized recursively. The compiler checks initializer types and local
mutability, then Koichiro verifies the emitted C++ before native compilation.
`sizeOf`, `alignOf` and `offsetOf` query the generated native type directly.
[C++20 aggregate initialization](https://timsong-cpp.github.io/cppwp/n4861/dcl.init.aggr)

An `offsetOf` path can select a native array row, an element or a member
inside a struct element. Each index must be an in-bounds compile-time integer.
Module constants and constant expressions are allowed.

```ts
const Slot: int64 = 1;
type Point = struct { x: uint16; y: uint16; };
type Frame = struct { tag: uint8; points: Point[2][3]; };

function pointOffset(): int64 {
  staticAssert(offsetOf<Frame>(points[Slot]) == offsetOf<Frame>(points) + 3 * sizeOf<Point>());
  return offsetOf<Frame>(points[Slot][2].y);
}
```

The target C++ compiler calculates the byte offset, including padding in the
containing struct and its elements. An offset query can also start at a
standalone fixed array, or index a fixed array field in a value record.

```ts
type Grid = Point[2][3]

function lastPointOffset(): int64 {
  return offsetOf<Grid>([1][2].y)
}
```

Indices must be in-bounds constants. A path can stop at a row or continue into
an element's fields. For standalone fixed arrays, the compiler verifies that
contiguous elements fill the native array before using their size as the
stride. See the [fixed array offset verification](verification/fixed-array-offsets.md).

The freestanding profile also supports bounded integer and boolean native
structs as values and in layout queries. [Freestanding profile](cpp-freestanding-source.md#native-struct-value-verification)

The current hosted profile covers initialized aggregates of fixed-width
integers, floating-point values, booleans, scoped C++ enums, nested native
structs and fixed array members. A member may have up to eight nonempty
array dimensions and use up to 4096 storage units. Each scalar or empty
struct uses one unit, and each nonempty struct uses the sum of its members.
Source modules can use `export type` and `import type` to share the same struct
declaration, including in direct function signatures. Independently declared
types remain distinct even when their names and member layouts match.
See [scoped enum aggregate members](cpp-native-enums.md#native-aggregate-members)
for initialization and assignment examples.

## Explicit alignment

`alignas` can specify the alignment of a native struct or one of its fields.
The argument is a compile-time integer expression such as a module constant.

```ts
const CacheLine: int64 = 64
type Packet = struct alignas(CacheLine) {
  tag: uint8
  words: uint16[2] alignas(16)
}
```

The target C++ compiler applies the alignment to the aggregate and the
whole `words` member. `alignOf<Packet>()`, `sizeOf<Packet>()` and
`offsetOf<Packet>(words)` expose the resulting layout, including padding.
Alignment arguments use a positive power of two accepted by the target,
or zero for the default alignment. The build rejects requests that weaken
the alignment required by a member or the aggregate. Type imports preserve
the alignment and nominal identity.
[Alignment verification](verification/native-struct-alignment.md)

Use `alignas(alignOf<T>())` to take the alignment from a numeric or boolean
scalar, a scoped C++ enum, a native struct, a native union, or a nonempty
fixed array of scalar or native struct elements. The C++
compiler resolves the type's alignment for the target. This form also works
when the referenced type is declared later or brought in by a type import.

```ts
type CacheLine = struct alignas(64) { first: uint8 }

type Packet = struct alignas(alignOf<CacheLine>()) {
  tag: uint8
  words: uint16[2] alignas(alignOf<uint64>())
}
```

The `alignOf<T>()` query appears directly inside `alignas(...)`.
See the [type-based alignment verification](verification/native-struct-type-alignment.md).

Multiple clauses on the same struct or field use the strongest nonzero
request. Numeric and type-based clauses can be mixed in any order. A zero
clause has no effect. The target rejects an invalid clause and rejects a
declaration whose strongest request is weaker than its required alignment.

```ts
type Boundary = struct alignas(32) { tag: uint8 }

type Packet = struct alignas(4) alignas(alignOf<Boundary>()) {
  tag: uint8
  words: uint32[2] alignas(1) alignas(alignOf<uint64>())
}
```

See the [multiple alignment verification](verification/native-struct-multiple-alignments.md).

Union and nontrivial members, uninitialized storage, bitfields,
reference returns, indirect and generic calls, and
external C or C++ ABI signatures remain outside this profile. Each struct
declaration may define up to 64 members. Its canonical KIR type descriptor
can occupy up to 64 KiB, including nested type descriptions.

## Reinterpreting fixed integer layouts

`bitCast<T>(value)` reinterprets a fixed-width integer, fixed array, or
native struct as another supported type of the same size. The aggregate
form requires fixed-width integer fields or elements. It supports nested
structs, multidimensional arrays and arrays of native structs.

```ts
type Key = struct {
  position: int16[2]
  id: uint32
}

function roundTrip(key: Key): Key {
  const bytes = bitCast<uint8[8]>(key)
  return bitCast<Key>(bytes)
}

function asWords(matrix: uint16[2][3]): uint32[3] {
  return bitCast<uint32[3]>(matrix)
}
```

The build checks the native size and object representation on the target.
Padding introduced by field layout or `alignas` causes a build diagnostic.
The result preserves native byte order. Use an explicit byte order when
encoding integer fields for a file or network protocol. The aggregate form
operates on function values. Module constant evaluation supports the scalar
form. See the [aggregate bitCast verification](verification/aggregate-bit-cast.md).

## Verification

Generated C++ matched handwritten C++20 at `-O0` and `-O2` on Linux x86_64.
The comparison covers declaration order and padding, empty and partial
initializers, independent local copies, fixed-width boundary inputs and named
layout queries. ASan and UBSan passed at both optimization levels. Valgrind
reported zero errors and zero bytes in use at exit. Standalone LeakSanitizer
was blocked by ptrace restrictions in the verification environment.

Eight negative cases check invalid initializers, invalid member access and
assignment, incompatible named types and unsupported member types.
[Native struct tests](../internal/cppfrontendtest/native_struct_layout_test.go)

The verification checker was Kenbi 0.3.2 at
`3242919cbd74f5610d3ea1ecfc2cc7ffbbea4b1b`, built from that revision.
Checker SHA-256
`0fd581fc7d62cc2346ab88077d02c8b37020b67a6d1df4b082a250b684868bbd`.
The single full-frontend invocation reached its ten-minute deadline. Checks
in batches of at most 25 translation units covered all 245 units and reported
zero Red findings with ownership, bounds and initialization enabled. The
native comparison and rejection cases ran through the public compiler.

## By-value verification

The public `pomec emit`, `pomec check` and `pomec run` commands accepted
the [module fixture](../internal/cppfrontendtest/testdata/native_struct_signatures/main.pome).
The generated program and an independent
[handwritten C++ program](../internal/cppfrontendtest/testdata/native_struct_signatures/reference.cpp)
both printed `239` at `-O0` and `-O2` on Linux x86_64. The fixture checks
copy isolation when a callee mutates a parameter, initialized and empty
aggregate returns, member access through a temporary, and type identity
through a re-export and renamed import. The inputs cover an unsigned
arithmetic boundary.

| Check | Result |
| --- | --- |
| Frontend Koichiro | All 245 translation units and 841 reported function-name entries checked in batches of at most 25 units. Zero Red findings or unsafe vouches. Ownership, bounds and initialization were enabled at file scope. |
| Generated and handwritten C++ | Koichiro passed before compilation. The public command's static positive control passed. |
| ASan and UBSan | Both programs passed at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Both programs reported zero errors and zero bytes in use at exit at both optimization levels. |
| Standalone LeakSanitizer | The environment's ptrace restrictions prevented the check from completing. |
| Static rejections | Rejected distinct same-layout types in arguments and returns, and native struct signatures in C and public C++ exports. Build-gate regression checks also rejected Red, malformed or incomplete reports, and unsafe vouches. |

Kenbi **0.3.2** was built from revision
`603956a0a72ccd662d983b2fba41495101b2a48e` with Nim 2.2.10. The checker
SHA-256 was `371fb06145a72fce59e3599545ec6899cd9416ed7996672e51312704cb37bd73`.
Koichiro reported Ubuntu Clang 14.0.0-1ubuntu1.1. Changes since the preceding
verified revision affect Koichiro CI only.

The [integration tests](../internal/cppfrontendtest/native_struct_signatures_test.go)
reuse both fixtures. To run the source fixture through an installed compiler:

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_struct_signatures/main.pome
```

## Nested member verification

On Linux x86_64, `pomec emit`, `pomec check` and `pomec run` accepted a
three-level aggregate shared by source modules. The generated and handwritten
C++ programs both printed `437` at `-O0` and `-O2`. The comparison exercises
empty and partial initialization, independent by-value copies, replacement of
a whole member, writes through a named path, reads from a returned temporary,
and size, alignment and nested offset queries.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_struct_members/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_struct_members/reference.cpp)

| Check | Result |
| --- | --- |
| Frontend Koichiro | All 245 translation units and 842 reported function entries passed in batches of at most 25 units. Ownership, bounds and initialization were active at file scope, with zero Red findings or unsafe vouches. |
| Generated and handwritten C++ | Koichiro passed before compilation for both programs. The public compiler's static positive control passed. |
| ASan and UBSan | Both programs passed with no diagnostics at `-O0` and `-O2`. |
| Valgrind Memcheck | Both programs reported zero errors and zero bytes in use at exit at both optimization levels. |
| Standalone LeakSanitizer | The environment's ptrace restrictions prevented the check from completing. |
| Static rejections | Eight cases covered const writes, distinct member types, invalid member and offset paths, recursive storage, managed members, and the encoded type size limit. |
| Regressions | The previous by-value struct fixture printed `239` and the native union example printed `42` through the public CLI. Focused KIR and surface correspondence tests passed. |

Kenbi **0.3.2** was freshly built from revision
`603956a0a72ccd662d983b2fba41495101b2a48e` with Nim 2.2.10.
The checker SHA-256 was
`a17a6100e475c3eb86c47b94fbb0c1a82608ef8a4b6cc1f3f9983cc680b07954`.
Koichiro reported Ubuntu Clang 14.0.0-1ubuntu1.1.

The integration tests reuse both source fixtures.
[Native struct member tests](../internal/cppfrontendtest/native_struct_members_test.go)

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_struct_members/main.pome
```

## Fixed array member verification

The generated and handwritten C++20 programs matched all ten output lines at
`-O0` and `-O2` on Linux x86_64. The comparison checks expression evaluation
order, partial and empty initialization, copy independence, constant and
runtime indices, and member access on a returned struct. The programs both
reported a 64-byte frame with 8-byte alignment. The word array, flag array
and trailing scalar were at byte offsets 16, 40 and 52.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_struct_arrays/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_struct_arrays/reference.cpp)

| Check | Result |
| --- | --- |
| Frontend Koichiro | All 245 translation units and 846 reported function entries passed in batches of at most 25 units. Ownership, bounds and initialization were active at file scope, with zero Red findings or unsafe vouches. |
| Generated and handwritten C++ | Koichiro passed before native compilation. The public `pomec emit`, `pomec check` and `pomec run` commands accepted the fixture. |
| Optimized access | In a scalar C ABI probe reading an internal three-element native array at a runtime index, the Clang `-O2` assembly used a range comparison and a direct indexed load with no remainder arithmetic. |
| ASan and UBSan | Both programs passed with no diagnostics at `-O0` and `-O2`. |
| Valgrind Memcheck | Both programs reported zero errors and zero bytes in use at exit at both optimization levels. |
| Standalone LeakSanitizer | The environment's ptrace restrictions prevented the check from completing. |
| Static rejections | Twelve cases covered array shape and element types, initializer and index restrictions, writes through a const binding, direct whole-member assignment and using a member as a standalone array. Invalid cases were rejected before native execution. |
| Regressions | The earlier nested and by-value struct fixtures and the native union example passed through the public CLI. Focused KIR and surface correspondence checks passed. |

Kenbi **0.3.2** was freshly built from revision
`603956a0a72ccd662d983b2fba41495101b2a48e` with Nim 2.2.10.
The checker SHA-256 was
`517f061daaa14f86e519305953996ff5517b4af559296fbbbffc601913412a45`.
Koichiro reported Ubuntu Clang 14.0.0-1ubuntu1.1.

The integration tests reuse both source fixtures.
[Native struct array tests](../internal/cppfrontendtest/native_struct_arrays_test.go)

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_struct_arrays/main.pome
```

## Postfix and multidimensional array verification

The generated and handwritten C++20 programs matched all 12 output lines at
`-O0` and `-O2` on Linux x86_64. The comparison covers two- and
three-dimensional members, partial and empty rows, copies, subscript
evaluation order, access through a returned struct, and native layout.
Both programs reported a 28-byte aggregate with 4-byte alignment and member
offsets of 2, 14 and 24 bytes.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_struct_matrices/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_struct_matrices/reference.cpp)

| Check | Result |
| --- | --- |
| Frontend Koichiro | All 245 translation units and 850 reported function entries passed in batches of up to 25 units. Ownership, bounds and initialization were enabled at file scope. |
| Generated and handwritten C++ | Both translation units passed Koichiro before compilation, with zero Red findings and zero unsafe vouches. The public compiler accepted the fixture through `pomec emit`, `pomec check` and `pomec run`. |
| ASan and UBSan | Both programs passed at `-O0` and `-O2`. |
| Valgrind Memcheck | Both programs reported zero errors and zero bytes in use at exit at both levels. |
| Standalone LeakSanitizer | The environment's ptrace restrictions prevented the check from completing. |
| Static rejections | Seven cases exercised inner and outer bounds, incomplete access paths, invalid row initializers and excessive rank. Rejected cases ran through the compiler only. |
| Source spelling | Before and after the migration, 72 existing source files produced identical KIR. The set included 15 fixtures with C++ binding catalogs. The dedicated compatibility fixture also produced identical KIR with postfix and prefix array types in aliases and generic signatures. |
| Regressions | The existing one-dimensional native arrays, nested structures, by-value structures and native union fixtures passed through the public compiler. |

Kenbi **0.3.2** was freshly built from revision
`603956a0a72ccd662d983b2fba41495101b2a48e` with Nim 2.2.10.
The checker SHA-256 was
`8b11fe89bfcda5cdc3e02333a18fd8e8f2cef440ce264a926843ed1154d7fd44`.
Koichiro reported Ubuntu Clang 14.0.0-1ubuntu1.1.

## Native struct array elements verification

The generated and handwritten C++20 programs matched all 14 output lines at
`-O0` and `-O2` on Linux x86_64. The programs both reported a 184-byte frame
with 8-byte alignment and member offsets of 8, 80 and 176 bytes. The
comparison checks partial initialization, whole-element assignment, copy
independence, dynamic writes through two array members in one path, and
evaluation order when loading from a returned struct.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_struct_elements/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_struct_elements/reference.cpp)

| Check | Result |
| --- | --- |
| Frontend Koichiro | The repository gate passed in batches of up to 25 translation units, covering all 245 units and 851 reported function-name entries. Ownership, bounds and initialization ran at file scope with zero Red findings and zero unsafe vouches. |
| Generated and handwritten C++ | Both passed Koichiro before native compilation. The generated translation unit reported six of six verified memory functions. The public `pomec emit`, `pomec check` and `pomec run` commands accepted the fixture. |
| ASan and UBSan | Both programs passed at `-O0` and `-O2`. The two modified frontend translation units also passed when instrumented and linked into the frontend used to compile the fixture. |
| Valgrind Memcheck | Both programs reported zero errors and zero bytes in use at exit at both levels. The frontend reported the same while compiling the fixture. |
| Standalone LeakSanitizer | Both programs passed at both levels when rerun outside the sandbox's ptrace restrictions. The in-sandbox integration subprocesses skipped LeakSanitizer. |
| Static rejections | Eight cases cover immutable receivers, literal bounds, partial array writes, mismatched element types, standalone arrays, row escapes and the expanded storage limit. |
| Regressions | Thirteen native struct and union test groups passed with the frontend gate run in batches and the checked frontend build reused. KIR and the public compiler commands passed their focused checks. |

The verification used Kenbi **0.3.2** built with Nim 2.2.10 from committed
revision `603956a0a72ccd662d983b2fba41495101b2a48e`. The binary SHA-256 was
`20e625f8da924379a67af3dff2d23115b6dfff18bd1206cb9f689e36934c26a9`.
Koichiro reported Ubuntu Clang 14.0.0-1ubuntu1.1. The Koichiro working tree had
uncommitted reference-counting changes to `src/analyze_counts.nim`. The
verification used a build from the committed snapshot.
[Integration tests](../internal/cppfrontendtest/native_struct_elements_test.go)

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_struct_elements/main.pome
```

## Indexed offset verification

On Linux x86_64, Clang 14.0.0 and GCC 11.4.0 produced the same five readings
from generated and handwritten C++20 at `-O0` and `-O2`. The readings were
`8`, `56`, `32`, `102` and `102` bytes. They cover the first array element,
a whole row, a padded member of a struct element, and two equivalent index
expressions through a nested struct. Both implementations check two layout
identities at compile time.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_indexed_offsets/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_indexed_offsets/reference.cpp)

| Check | Result |
| --- | --- |
| Frontend Koichiro | All 245 translation units and 851 reported function-name entries passed with ownership, bounds and initialization enabled at file scope. Zero Red findings and zero unsafe vouches. |
| Generated and handwritten C++ | Both passed Koichiro before compiling. The generated translation unit reported six of six verified memory functions. The public `pomec emit`, `pomec check` and `pomec run` commands accepted the fixture. |
| ASan and UBSan | Both programs passed at both optimization levels. The frontend produced identical KIR when the modified frontend translation units were instrumented. |
| Valgrind Memcheck | Both programs and the frontend reported zero errors and zero bytes in use at exit. |
| Standalone LeakSanitizer | Both programs passed at both levels when rerun outside the sandbox's ptrace restrictions. |
| Static rejections | Ten source cases cover invalid dimensions, non-array members, bad indices and missing member paths. KIR validation also rejects malformed, noncanonical and out-of-bounds paths, and subscripts on managed arrays. |
| Regressions | All 17 selected layout, native struct and native union test groups passed with the full frontend Koichiro gate and a verified frontend build. Focused KIR and CLI tests passed. |

Kenbi **0.3.2** was built with Nim 2.2.10 from committed revision
`603956a0a72ccd662d983b2fba41495101b2a48e`. The binary SHA-256 was
`cab260e0a174b44ecc0994e864756f161c02ca9849cee682793dd08242fceff9`.
Koichiro reported Ubuntu Clang 14.0.0-1ubuntu1.1. The checkout had uncommitted
reference-counting changes and a related regression fixture. The verification
used the committed source snapshot.
[Indexed offset tests](../internal/cppfrontendtest/native_indexed_offsets_test.go)

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_indexed_offsets/main.pome
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeIndexedOffset(s|Rejections)$' -count=1 -timeout=20m
```

## Compound member assignment verification

The Linux x86_64 hosted fixture compares twelve lines of output with
handwritten C++20. The first five lines record evaluation order for a
two-dimensional struct path and a scalar array member. The remaining lines
check integer and floating-point updates, mixed-width shift counts, signed
right shift, unsigned wraparound and the final value `68`.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_struct_updates/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_struct_updates/reference.cpp)

| Check | Result |
| --- | --- |
| Hosted parity | Clang 14.0.0 and GCC 11.4.0 matched at `-O0` and `-O2`. `pomec emit`, `pomec check` and `pomec run` accepted the fixture. |
| Freestanding parity | The updated freestanding fixture returned `58` with both compilers at `-O0` and `-O2`. The emitted ELF objects passed with zero undefined symbols and zero writable static bytes. |
| Koichiro | All 245 frontend translation units and 851 reported function-name entries passed ownership, bounds and initialization checks in batches. The hosted generated translation unit reported six of six verified memory functions. The compiled comparisons passed with zero Red findings and zero unsafe vouches. |
| ASan, UBSan and Valgrind | The hosted and freestanding comparisons passed at both optimization levels. Valgrind reported zero errors and zero bytes in use at exit. The two changed C++ frontend translation units also passed with instrumentation, and the ordinary frontend passed Valgrind. |
| Standalone LSan | Both hosted programs and the freestanding comparison passed at both levels after rerunning outside the sandbox's ptrace restrictions. |
| Static rejections | Seven source cases cover immutable receivers, partial paths, constant bounds, unsupported operands and negative shift counts. KIR tests additionally reject forged operators and operator metadata on reads. |
| Regressions | All twelve selected frontend test groups passed with the Koichiro gate run in batches and the verified frontend build reused. Focused KIR, source compiler and native build tests passed. |

The verification used Kenbi **0.3.3** built from clean committed revision
`f9e919fd42f8512a11570e0d02c0f48d97c6220a` with Nim 2.2.10 and reported
Ubuntu Clang 14.0.0-1ubuntu1.1. The checker SHA-256 was
`de4098edcf1bcee9a4abbbd86ef70a2e052c4ce17d290d26fa124511abd7f7c0`.
The release adds detection of reference counts retained on borrowed
parameters and left unreleased. Its static regression reported the four
expected `COUNT_LEAK` findings. The public command matrix passed its ten
Red rejection cases. Emit, build and check also rejected missing reports
and unsafe vouches, and the counted native-import suite passed its positive
comparison and nine rejection cases.
[Integration tests](../internal/cppfrontendtest/native_struct_updates_test.go)

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_struct_updates/main.pome
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStruct(Update(s|Rejections))$' -count=1 -timeout=20m
```

## Native array length verification

On Linux x86_64, Clang 14.0.0 and GCC 11.4.0 matched all eleven output lines
with handwritten C++20 at `-O0` and `-O2`. The comparison covers whole-array
lengths, a dynamically selected row, an array nested in a struct element,
a field named `length` and receiver/index evaluation order. The fixture
returns `234`.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/native_struct_array_length/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/native_struct_array_length/reference.cpp)

| Check | Result |
| --- | --- |
| Native commands | `pomec emit`, `pomec check` and `pomec run` passed with the official Koichiro release. The generated hosted translation unit reported six of six verified memory functions. |
| Frontend and regressions | All 245 frontend translation units and 853 reported function-name entries passed the batched gate after the change. Nine selected frontend test groups and the focused KIR and driver tests passed. |
| Freestanding | The checked integer/boolean struct fixture returned `58` with both compilers at `-O0` and `-O2`. Its ELF objects had zero undefined symbols and zero bytes of writable static storage. |
| ASan, UBSan and Valgrind | The hosted and freestanding comparisons passed at both levels. The two edited C++ frontend translation units also passed with ASan/UBSan instrumentation. Valgrind reported zero errors and zero bytes in use at exit while running the comparisons and compiling the fixture. |
| Standalone LeakSanitizer | Both hosted programs and the freestanding comparison passed at both levels after rerunning outside the sandbox's ptrace restrictions. |
| Rejections | Source tests reject bounds errors, scalar property access and assignment to array lengths. KIR tests reject an exhausted dimension, an out-of-bounds row and an invalid result type. |

The checker binary and release revision are recorded in the
[Kenbi v0.3.3 verification](verification/kenbi-v0.3.3.md).
[Integration tests](../internal/cppfrontendtest/native_struct_array_length_test.go)

```sh
pomec run -koichiro /path/to/koichiro internal/cppfrontendtest/testdata/native_struct_array_length/main.pome
```
