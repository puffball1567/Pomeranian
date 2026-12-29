# Importing C libraries

`import c` calls C functions from a registered header. Clang reads the
signatures and Koichiro reads the ownership annotations. The compiler
generates the adapter, so a project does not need a handwritten bridge.

```ts
import c { Counter, hasCounter, counter_create, counter_step, counter_destroy } from "counter";

function result(): int64 {
  let counter = counter_create(int32(40));
  if (!hasCounter(counter)) { return -1; }
  const value = int64(counter_step(counter, int32(2)));
  counter_destroy(counter);
  return value;
}
```

The handle owns the counter like a `std::unique_ptr` whose deleter is the C
release function. Calling `counter_destroy` releases it early; without that
call, the counter is released when `counter` leaves its scope. The
[complete example](../examples/c-imports/main.pome) relies on the release at
scope exit and also uses an enum, a struct, a string result and a macro
constant.

## Native bindings and adapters

The [direct interop policy](pomeranian-target-policy.md#checked-c-bindings-and-adapters)
preserves the native declaration and its ownership and lifetime contract.
By default, an import uses the direct form of each C declaration. A pointer
parameter receives the address of the caller's existing storage, a nullable
pointer receives null or that address, an allocator keeps its C return
value, and a handle owns its pointer until the paired release function runs.
Koichiro
checks the adapter, the annotated header and, when listed, the C
implementation against the same contracts.

A native struct passed by value follows the target C ABI. A struct listed in
`nativeStructs` is imported as a [named native C struct](#named-native-c-structs)
whose values are the declared C type. Other structs use the projected record
described under [Values](#values). `T *` signatures of named structs are not
yet supported.

Adapters add source-level conveniences on top of the direct forms. A project
selects each one explicitly in `cHeaders`. An adapter changes the source
signature or the storage that C observes, so pointer identity and native
aliasing are available only through the direct form.

| C declaration | Direct form (default) | Adapter and selection |
| --- | --- | --- |
| `const T (*rows)[N]`, `T (*rows)[N]` | Passes a pointer to the caller's array storage. C observes the same address on every call with the same array. | `"adapter": "copy-rows"` copies into temporary C rows and, when writable, copies the rows back after the call. |
| Nullable `const T *` with a fixed extent | `Array<T>`. An empty array passes null. Any other array passes a pointer to its storage and must hold at least the extent. | `"adapter": "optional-record"` accepts `{present, value: T[N]}` and lends `value` when present. |
| Allocator writing `T **` | Takes an empty handle by reference, returns the C result and stores the written pointer in the handle. | `"adapter": "handle-result"` on the function returns the handle and discards the C result. |
| `@allocator` handle | An owner like `std::unique_ptr` with the paired release function as deleter. A live handle is released when its owner leaves the scope or is replaced; calling the release function releases it early. | `"handles": [{"type": "T", "release": "manual"}]` keeps the raw-pointer contract: the program calls the release function. See [releasing handles](#releasing-handles). |
| Retained callback | A function pointer retained by C. Pomeranian functions have static storage duration. | A `queue` delivers events from a retained callback with `void *` user data through a bounded queue. |
| `const T *` buffer, writable `T *` buffer | Passes a pointer to the caller's array storage. | None. |
| Struct by value, `T *` output | Copies the value into and out of the call. | None. |

The direct forms do not choose a policy that the C contract leaves to the
caller. For example, a direct allocator does not decide whether a nonzero
status means that no handle was written. The caller tests the status and
the handle, as C code would. A program can wrap a direct form in an ordinary
Pomeranian function to provide its own policy.

The adapters are generated with the C adapter header. They are part of each
function's interface and use the same direct C call internally. The direct
forms do not depend on the adapters.

## Register a header

```json
{
  "version": 1,
  "entry": "main.pome",
  "includeDirs": ["native"],
  "libraryDirs": ["build"],
  "libraries": ["counter"],
  "cHeaders": [{
    "name": "counter",
    "header": "counter.h",
    "implementation": ["native/counter.c"],
    "functions": [{"name": "counter_range", "outputs": ["output"]}]
  }]
}
```

| Field | Meaning |
| --- | --- |
| `name` | Library name used in `from "..."`. It must be a C identifier. |
| `header` | Header found through `includeDirs`. |
| `standard` | Optional C dialect for Clang header discovery and Koichiro contract and implementation checks. Choose `c11` (default) or `c17`. Compile the C library separately with the same dialect. |
| `contracts` | Optional header containing only Koichiro annotations, for a library header that cannot be edited. |
| `implementation` | C sources that Koichiro must verify. Paths are relative to the project file. |
| `trustReason` | Review note. Required for buffer and callback projections and when `implementation` is absent. |
| `functions[].outputs` | Parameters through which the call writes one value. |
| `functions[].buffers` | Scalar buffers with counts or fixed extents. Set `writable` to lend mutable storage. |
| `functions[].callbacks` | Call-scoped scalar callbacks or a retained event queue. |
| `functions[].parent` | Borrowed C parameter whose handle must outlive the returned child. Requires a handle result or the `handle-result` adapter. |
| `functions[].adapter` | `handle-result` for an allocator that writes its handle through `T **`. |
| `handles` | Release policy per handle type: `owned` (default) or `manual`. The earlier spellings `scope` and `explicit` are accepted for `owned` and `manual`. |
| `nativeStructs` | C struct types, by typedef or tag name, imported as [named native C structs](#named-native-c-structs). |

C and C++ libraries have separate names. `import cpp` cannot select a library
from `cHeaders`.

Use `as` to give a C declaration a local name. For example,
`import c { Box as CBox } from "geometry";` makes the C type available as
`CBox` alongside Pomeranian's `Box<T>`. A C name that is reserved in Pomeranian
requires a valid local alias.

## Declare ownership

Write the annotations in the C header. The same comments then apply to the C
implementation, the generated adapter and the import.

```c
typedef struct Counter Counter;
/* @allocator example::counter { alloc: counter_create, free: counter_destroy } */

/* @owns(ret) */
/* @nullable */
Counter *counter_create(int32_t start);
/* @frees(counter) */
void counter_destroy(Counter *counter);
/* @borrows(counter) */
int32_t counter_step(Counter *counter, int32_t amount);
```

For a header that cannot be edited, put the contracts in the overlay named by
`contracts`. Parameters can be selected by position.

```c
// @allocator vendor::node { alloc: node_create node_open, free: node_close }
// @contract node_value { borrows: $1 }
// @contract node_absorb { borrows: $1, moves: $2 }
```

- `@allocator` with `alloc` and `free` turns a struct pointer into a handle
  that owns the pointer. See [releasing handles](#releasing-handles).
- `@borrows` and `@unique` lend a pointer for the call. A `const T*` handle is
  read-only. A `T*` handle needs a `let` binding.
  Read a value into a local before passing it to a call that changes the same
  handle.
- `@moves` and `@frees` consume the handle. Later use is a compile error.
- The release function consumes the handle.

Every pointer parameter needs one of these contracts, including strings and
outputs. An undeclared pointer stops the import.

A C constructor can return null. For a handle type `Counter`, import
`hasCounter` to test it. Passing a null handle to another C function traps
before the call. A null handle needs no release.

### Releasing handles

By default a handle is an owner, equivalent to `std::unique_ptr` with the
paired release function as its deleter. The release function runs once on
every exit from the owning scope, and assigning a new handle releases the
previous one. An explicit call to the release function releases early and
leaves the handle empty, as does moving it. A null handle needs no release.

To keep the raw-pointer contract of the C API, select manual release for the
handle type.

```json
"handles": [{"type": "Counter", "release": "manual"}]
```

The program then calls the release function for every handle that holds a
pointer, as C code would. A handle from an allocator that is never released,
moved or returned in its scope is a compile error. When a live handle is
destroyed or replaced on a path that the compiler accepts, for example after
a release in only one branch, the program stops at that point instead of
leaking the resource.

Earlier releases spelled these policies `scope` and `explicit`. Both
spellings remain accepted.

### Allocators that write through T **

For a declaration such as `int32_t node_open(int32_t value, Node **out)`,
the direct form keeps the C signature. Declare the output with Koichiro's
`@owns(*out)` contract, which states that the callee stores an owned
pointer through `out`. The handle type comes from an `@allocator` whose
`free` function releases it.

```c
/* @owns(*out) */
int32_t node_open(int32_t value, Node **out);
```

Create an empty handle with the generated `nullNode()` and pass it as a
`let` binding.

```ts
import c { Node, hasNode, nullNode, node_open, node_close } from "nodes";

function result(): int64 {
  let node = nullNode();
  const status = node_open(int32(42), node);
  if (status != int32(0) || !hasNode(node)) { return -1; }
  node_close(node);
  return 42;
}
```

The adapter initializes the native pointer to null, calls C and stores the
written pointer in the handle, regardless of the status. The C function must
leave the pointer null or write a pointer that the caller owns. Passing a
handle that already holds a pointer stops the program before the call.

The `handle-result` adapter returns the handle instead and discards the C
result. Register it as `{"name": "node_open", "adapter": "handle-result"}`.
A dependent handle with `parent` requires this adapter or a handle result.

## Values

| C | Pomeranian |
| --- | --- |
| Integers, `bool`, `float`, `double` | Fixed-width scalar of the same size |
| `typedef int32_t Status` | `Status` as an alias of `int32` |
| `enum Mode` | `Mode.MEMBER`, with its own type |
| Enumerator or scalar macro | Pure call, such as `COUNTER_LIMIT()` |
| `struct` of supported values | Record with the same field names, or the declared C type when listed in `nativeStructs` |
| `int32_t cells[2][3]` inside a struct | `cells: int32_t[2][3]` |
| `unsigned int channel : 5` inside a struct | `channel: uint32_t` in the projected record, with the native width applied at the call boundary |
| `const char *` parameter | `string`. An embedded NUL traps. |
| `const char *` result | `{ present: boolean; value: string }`, copied after the call |
| `T *` listed in `outputs` | Part of the result |
| `T **` of an `alloc` function | Empty handle passed by reference, with the C result returned. The `handle-result` adapter returns the handle instead. |

With one output, a `void` function returns that value. A function that also
returns a value gives `{ status, value }`. Several outputs keep their parameter
names, next to `status` when the function returns a value.

### Fixed arrays in C records

The [tile example](../internal/cppfrontendtest/testdata/c_record_arrays/api.h)
uses a row typedef, an array of points and an array of bytes. The outer
dimension comes first, including when the inner dimension comes from a typedef.

```ts
import c { Point, Tile, shift_tile } from "tiles";

function result(): int64_t {
  const cells: int32_t[2][3] = [[1, 4, 3], [5, 6, 10]];
  const points: Point[2] = [{x: 7, y: 8}, {x: 9, y: 12}];
  const flags: uint8_t[2] = [9, 2];
  const input: Tile = {cells, points, flags};
  const output = shift_tile(input);
  return int64_t(output.cells[1][2]);
}
```

The adapter copies the fields by value in both directions. In this example
`input.cells[1][2]` stays at 10 and the returned element is 22. Native C
layout and padding stay on the C side. Each field path allows up to eight
array dimensions. A record may contain at most 256 scalar values inside
arrays in total, including arrays of records. For larger payloads, use a
buffer parameter with an explicit extent or count.

### Anonymous members in C records

C11 and C17 promote fields of an anonymous struct or union into its
containing record. Pomeranian uses the same property names in the projected
value. The adapter initializes the native aggregate in declaration order,
including the storage occupied by each anonymous member.

The [packet example](../internal/cppfrontendtest/testdata/c_record_anonymous/api.h)
promotes `counter` and `marker` from nested anonymous structs and `sample`
from an anonymous union with one member. Its promoted `grid` retains the
fixed shape `int16_t[2][3]`. A union with multiple alternatives requires an
active-member contract and is rejected by this projection.

### Packed C records

By-value record imports support headers that use GNU packed attributes or a
scoped `#pragma pack`. The C compiler supplies the record size and alignment,
and the byte offset and size of each addressable named member. The generated
C++ adapter checks those values on its side of the boundary before native
compilation. A header that changes packing under `__cplusplus` fails the layout
check when the definitions disagree.

The native function still receives the header's packed type. Pomeranian
receives a projected record whose fields can be copied and updated as values.
Bit-fields contribute to the checked record size and alignment. Their
individual bit offsets are outside the layout check.

The [packed record example](../internal/cppfrontendtest/testdata/c_packed_records/api.h)
passes both packed forms through separately compiled C functions. Its nested
record contains an inline fixed array.

### Bit-fields in C records

Named signed and unsigned integer bit-fields, including fixed-width typedefs,
and boolean bit-fields map to their declared scalar types. The adapter
initializes `const` members as part of the native aggregate. This also
applies inside fixed arrays and nested records. The [telemetry example](../internal/cppfrontendtest/testdata/c_record_bit_fields/api.h)
includes unnamed padding and a zero-width separator. Unnamed fields
contribute to the native layout and have no corresponding source property.

```ts
import c { Reading } from "telemetry";

const sample: Reading = {
  delta: int32_t(-8), channel: uint32_t(97), enabled: true,
  quality: uint32_t(17), marker: int32_t(100)
};
```

`sample.channel` starts at 97. When passed by value to C, the adapter
initializes the native unsigned five-bit field with 97, which stores 1. Results
from C carry the value read from the native field. A projected record
stores ordinary scalar fields and copies values across the call boundary.
The C and C++ compilations must use compatible bit-field layouts and settings.

### Named native C structs

List a struct in `nativeStructs` to import it as a named native type. The
Pomeranian type is the declared C type itself, as the target compiler lays
it out from the imported header:

```json
{"name": "telemetry", "header": "api.h", "implementation": ["api.c"], "nativeStructs": ["Reading"]}
```

```c
typedef struct Point { int16_t y; int16_t x; } Point;
#pragma pack(push, 1)
typedef struct Reading {
    uint8_t tag;
    int32_t delta : 5;
    uint32_t channel : 5;
    bool enabled : 1;
    uint32_t : 0;
    uint64_t total;
    Point origin;
    uint8_t lanes[2][3];
} Reading;
#pragma pack(pop)
Reading adjust_reading(Reading value, uint32_t step);
```

```ts
import c { Reading, adjust_reading } from "telemetry";

function result(): int64_t {
  let input: Reading = {tag: 7, delta: -14, enabled: true, total: 1000,
                        origin: {y: -2, x: 40}, lanes: [[1, 2, 3], [4, 5, 250]]};
  input.channel = uint32_t(97);
  const output = adjust_reading(input, uint32_t(40));
  return int64_t(output.channel);
}
```

- The type follows the [native struct](cpp-native-structs.md) rules. Members
  keep the C declaration order, and initializers name them in that order.
  Omitted members are value-initialized.
- A by-value parameter or result passes the C object itself. C receives a
  copy, as with any C by-value argument. The generated C++ does not define the
  type; it uses the definition from the header.
- Member reads and writes are C++ member accesses on the C object. A write to
  a bit-field converts the value to the declared width as the target
  compiler does: `input.channel = uint32_t(97)` stores 1 in the five-bit
  field above. A read returns the stored value in the declared member type.
- Nested struct members become named native C structs of the same header.
  Members may be fixed-width integers, `bool`, `float`, `double`, nested
  structs and fixed arrays of those types.
- The type identity includes the header binding. Structs with the same name
  from different registered headers are distinct types.
- Pomeranian does not compute offsets, padding, packing or bit-field
  allocation. Clang reads the declaration for the selected target, and the
  generated C++ asserts the size, alignment and member offsets that a C
  compilation of the same header reports, as for
  [packed records](#packed-c-records).

A bit-field has no address and no byte offset. `offsetOf` on a bit-field,
a `CppRef` to it and a compound update with a computed operand are compile
errors; a compound update with a constant or a named operand is allowed.
Anonymous members, enum members, pointer members and unions are rejected for
named native structs. A named native struct cannot appear inside a projected
record, as one of several outputs, in a buffer `layout` path or in a retained
event. Those uses keep the projected record. The
[fixture](../internal/cppfrontendtest/testdata/c_native_structs/api.h)
compares the generated program with a handwritten C program built against
the same header and a separately compiled implementation.

### Functions without parameters

In C11 and C17, declare a zero-argument function as `int query(void);`.
A compatible redeclaration or a function typedef can supply the prototype.
If only `int query();` is visible, the importer rejects the call because
the parameter types are unspecified.

## Buffers and callbacks

Clang reads the C parameter types. The project names the parameters that
together represent one source argument. For example, this C header exposes
a byte buffer and a callback.

```c
typedef int32_t (*Transform)(int32_t, void *);
/* @borrows(bytes) */
uint64_t checksum(uint32_t count, const uint8_t *bytes);
/* @borrows(context) */
int32_t apply(Transform transform, void *context, int32_t value);
```

Register these projections under `cHeaders[].functions`.

```json
[
  {"name": "checksum", "buffers": [{"pointer": "bytes", "count": "count"}]},
  {"name": "apply", "callbacks": [
    {"pointer": "transform", "context": "context", "lifetime": "call"}
  ]}
]
```

```ts
import c { checksum, apply } from "native_api";

function plusOne(value: int32_t): int32_t { return value + int32_t(1); }

function result(): int64_t {
  const bytes: Array<uint8_t> = [uint8_t(1), uint8_t(2), uint8_t(3)];
  return int64_t(checksum(bytes)) + int64_t(apply(plusOne, int32_t(35)));
}
```

- The buffer lends its existing storage for the call. The adapter derives
  the count in elements, checks that it fits the C integer type and passes
  a null pointer for an empty array. The C contract must permit that case.
  Set `extent` for a fixed-length array. A fixed nonzero extent can omit
  `count` when the C signature has no count parameter. The element must
  have a matching contiguous integer or floating-point representation.
- Set `nullable: true` with a fixed `extent` from 1 through 4095 when the
  C function accepts a null pointer. The Pomeranian argument is an
  `Array<T>`. An empty array passes null and, when configured, a count of
  zero. Any other array lends its storage and passes its element count. An
  array shorter than the extent stops the program before the call.
- Add `"adapter": "optional-record"` to a nullable buffer to accept
  `{ present: boolean, value: T[N] }` instead. A present value lends its
  array and a count of `N`. An absent value passes null and a count of zero.
- Use `countUnit: "bytes"` when the native length is in bytes. The adapter
  derives it from the array size and element width, and checks the arithmetic
  and the native count type before converting it. The default unit is elements.
- A call-scoped callback takes and returns scalar values and can return `void`.
  When `context` is declared, its C type is `void *` and the callback
  signature has a trailing `void *`. The generated C trampoline uses
  that argument to call the Pomeranian function and returns its result.
  The context lives until the C call returns. Omit `context` for a
  compatible plain function pointer.
- These projections require a `trustReason` for the reviewed buffer and
  callback behavior. Koichiro must see a borrowing contract for the C
  buffer and for a call-scoped callback's context pointer. A synchronous adapter assumes
  the callee will finish any callback invocations before returning and will
  release its references to the temporary state.

For example, register an optional four-byte input with
`{"pointer": "initial_rgba", "extent": 4, "nullable": true}`. Pass an
`Array<uint8_t>` of four bytes to supply the buffer, or an empty array to
request the C library's default. With `"adapter": "optional-record"`, pass
`{ present: true, value: rgba }` or `{ present: false, value: rgba }`.

### Minimum extents of C array parameters

A C declaration such as `const int32_t data[static 4]` requires four
accessible elements even though C passes a pointer. A `[4]` declaration
without `static` only adjusts the parameter to a pointer. Pomeranian reads
the constant minimum from the Clang declaration and keeps the largest
minimum declared for that parameter.

Use a non-nullable checked buffer projection. A fixed `extent` must be at
least the declared minimum. A counted dynamic buffer checks its element count
before calling C, including when the paired C count uses bytes. A short
writable buffer returns its configured `invalidResult` without calling C.
The header must expose a C++-compatible declaration when included by the
generated adapter. The [minimum extent fixture](../internal/cppfrontendtest/testdata/c_static_array_minimum/api.h)
does that with `__cplusplus`. Variable `static` bounds and pointers to
arrays cannot use this scalar buffer projection.

### Fixed rows passed to C

For `const int32_t (*rows)[3]`, use
`{"pointer": "rows", "extent": 2}` to accept an `int32_t[2][3]` argument.
Clang supplies the column count from the declaration. The configured extent
counts rows. An adjusted multidimensional parameter such as
`const int32_t rows[][3]` has the same type. A C `static` minimum on the
outer dimension still constrains the row extent. A one-dimensional `T a[N]`
continues to adjust to a scalar pointer.

The direct form passes a pointer to the first row of the caller's array.
C reads the original storage, and repeated calls with the same array pass
the same address. The generated adapter checks at compile time that the
element type matches the C element type and that the source rows have the
C row size, alignment and stride. Elements declared as `long long` differ
from the 64-bit source integer type and require the copy adapter. A fixed
rectangular array may hold up to 256 integer or floating-point values. A
paired `count` receives the number of rows. The buffer needs a borrowing
contract, and the C function must only access the supplied rows during the
call.

With a non-const row pointer and an integer status result, register a counted
projection to lend a mutable array variable of the exact shape.

```json
{"pointer": "rows", "count": "count", "extent": 2, "writable": true, "invalidResult": -99}
```

C writes directly to the caller's array. Writes made by C remain visible when
it returns an error status.

Add `"adapter": "copy-rows"` to copy the argument into a temporary native C
array for the call instead. With `writable`, the adapter copies the rows back
before returning the C status. C then observes the address of the temporary,
not the caller's array. The [writable row fixture](../internal/cppfrontendtest/testdata/c_writable_rows)
exercises both outcomes of the direct form, and the
[direct binding fixture](../internal/cppfrontendtest/testdata/c_direct)
compares the addresses that C receives in both forms. Nullable,
variable-width, byte-counted and higher-dimensional row projections are
rejected.

### Writable buffers

For a C declaration such as
`int32_t fill_bytes(uint8_t count, uint8_t *dst, uint8_t value)`, declare
`@borrows(dst)` in the header or its contract file. Add the following entry
to the header's `functions` list in `pomec.json`.

```json
{
  "name": "fill_bytes",
  "buffers": [
    {"pointer": "dst", "count": "count", "writable": true, "invalidResult": -9}
  ]
}
```

```ts
import c { fill_bytes } from "projections";

function result(): int64_t {
  let dst: Array<uint8_t> = [uint8_t(0), uint8_t(0)];
  const written = fill_bytes(dst, uint8_t(9));
  if (written != int32_t(2)) { return -1; }
  return int64_t(arrayRead(dst, 0).value);
}
```

The call lends the original storage without resizing it. Here C receives
the count 2 and the caller reads back 9. An empty dynamic array passes
null and zero. For a fixed array such as `uint16_t[2]`, set `extent` to 2.
With `countUnit` set to `bytes`, that array supplies four bytes.

Use one mutable array variable of the exact element type. Constants,
temporaries and conflicting reads of the destination in the same call
are rejected. A writable projection requires a count and an integer result.
If the count cannot be represented, the adapter returns `invalidResult`
without calling C. For a strided buffer, specify this status inside `layout`.
Choose a status the application can distinguish from successful results.

The count is the available capacity. C must honor that bound and discard
the pointer before returning. Document both obligations in `trustReason`.
The adapter does not interpret a successful status as a length or roll
back changes if the C function returns an error.

### Strided buffers

A byte-counted buffer can carry a `layout` contract for rectangular reads or writes.
For an RGBA input such as `cbss_raster_surface_update_region`, configure its
buffer projection as follows.

```json
{
  "pointer": "bytes",
  "count": "byte_length",
  "countUnit": "bytes",
  "layout": {
    "width": "region.width",
    "height": "region.height",
    "stride": "source_stride",
    "bytesPerUnit": 4,
    "zeroStrideIsPacked": true,
    "invalidResult": 1
  }
}
```

The caller supplies the region, the array and the stride. Width, height and
stride can name scalar C integer parameters or fields in by-value records.
Stride is measured in bytes. Set `zeroStrideIsPacked` when the C API treats
zero as tightly packed; the adapter passes the original stride to C. The
adapter requires positive width and height and storage covering every row
through the last row's data. Padding after the last row is optional.

If the buffer is too short, the stride is invalid, or the count cannot be
represented, the adapter returns `invalidResult` before calling C. The status
must fit the scalar C integer result type. A layout applies to a non-nullable
buffer on a call without output projections or ownership transfer. The native
library remains responsible for destination bounds and other API constraints.

## Retained callbacks

When C keeps a function pointer after registration returns, declare
`lifetime: "retained"` without a context. For
`int32_t scale_register(int32_t (*scale)(int32_t))`, register
`{"name": "scale_register", "callbacks": [{"pointer": "scale", "lifetime": "retained"}]}`
and pass a Pomeranian function with exactly matching scalar types. C stores
and later calls the function pointer directly. A Pomeranian function has
static storage duration, so the pointer remains valid for the rest of the
program. Calls must come from the registering thread or be serialized with
it. A retained callback with a `void *` context requires the queue adapter
described below.

### Retained event queues

The queue adapter delivers events from a retained callback with user data.
For example, this entry in `cHeaders[].functions` describes the
[event fixture](../internal/cppfrontendtest/testdata/c_retained).

```json
{
  "name": "subscribe",
  "outputs": ["id"],
  "callbacks": [{
    "pointer": "callback", "context": "data", "lifetime": "retained",
    "queue": {
      "owner": "source", "unregister": "unsubscribe", "poll": "nextEvent",
      "fields": ["serial", "kind"], "capacity": 32, "returnValue": 7
    }
  }]
}
```

```ts
import c { open_source, hasSource, subscribe, nextEvent, publish, unsubscribe } from "events";

function result(): int64_t {
  let source = open_source();
  if (!hasSource(source)) { return -5; }
  const reg = subscribe(source, "updates");
  if (reg.status != int32_t(0)) { return -1; }
  if (publish(source, int32_t(42)) != uint32_t(7)) { return -2; }
  const event = nextEvent(source, reg.value);
  if (unsubscribe(source, reg.value) != int32_t(0)) { return -3; }
  if (!event.present || event.overflow) { return -4; }
  return int64_t(event.value.kind);
}
```

Registration accepts an owner, an optional borrowed `const char *` name,
a callback, a `void *` context and an integer output token pointer. Removal
accepts the same owner and token. Both return the same integer status type,
with zero indicating success. Mark the owner, name and output pointer as
borrowed. The callback and context are retained by C, so a call-only
borrow or ownership transfer contract on either conflicts with this mode.

The generated `uint32_t callback(Owner *, const Event *, void *)` copies
1–32 selected top-level scalar fields into a FIFO of 1–4096 entries per
registration and returns the configured value. A full queue drops new events.
Polling returns the oldest snapshot, or `present: false` for an empty or
unknown token. It reports and clears the overflow flag. No event pointer
survives delivery. Each owner type supports one registration family.

Record the following assumptions in `trustReason`. Delivery and polling must
be serialized on one thread. Active tokens must be unique per owner. Failed
registration must retain nothing. Successful removal and owner destruction
must stop delivery before returning. The queue remains valid during those
calls, including any final callback. Failed removal leaves the queue intact.
Koichiro cannot establish these properties from a header alone.

## Dependent handles

For an allocator such as `View *open_view(Source *source)`, add
`{"name":"open_view","parent":"source"}` to `functions` and mark the
parent parameter as borrowed. Declare the child directly from a named parent.

```ts
let source = open_source();
const view = open_view(source);
const value = read_view(view);
close_view(view);
close_source(source);
```

The compiler rejects moving, reassigning or releasing a parent with live
children. A child cannot be returned or moved into another variable. An
unconditional release ends the dependency in the current block. Otherwise,
local owners are destroyed in reverse declaration order. Closing a child
only in a nested branch does not discharge the outer block's obligation.

## What is checked

`pomec` runs Koichiro on the generated C++, including the adapter and the
annotated C header. A finding stops the build.

With `implementation`, `pomec` also runs Koichiro on those C sources. The import
fails if the checker reports an error or if an imported function with a pointer
contract is not verified without trusted callees. Koichiro checks the sources;
building and linking the library from the same sources is the project's task.

Without `implementation`, the contracts describe the library but nothing proves
that it honors them. `trustReason` records that decision.

Koichiro 0.5.2 checks `@owns(ret)` against the implementation. For example,
returning the address of static storage violates this contract, even when
another branch returns a new allocation. An unknown factory must provide
evidence of ownership. The checker also detects missing releases for
modeled members of `@raii` classes.
The generated owner has a fixed form, and allocation counts, ASan and Valgrind
cover its release paths in the
[import tests](../internal/cppfrontendtest/c_imports_test.go).
See the [C import verification report](verification/c-import-aliases.md)
for the tested alias and ownership cases.

## Limits

- Linux x86-64 with an LP64 data model.
- A writable buffer cannot be optional or combined with another buffer,
  a callback, an output projection or an ownership transfer in the same call.
- Concurrent event delivery, retained callbacks with caller-supplied
  `void *` user data outside the queue adapter, and copying pointer fields
  out of events are unsupported. A nullable pointer in the direct form is
  available for read-only fixed-extent scalar buffers.
- No variadic functions, unions, flexible array members, arrays
  of pointers or nested type declarations inside a struct.
- Named bit-fields require a supported signed integer, unsigned integer or
  boolean type. Volatile, plain `char` and enum bit-fields are unsupported.
- No borrowed handle results, and one release function for each handle type.

## Migrating from earlier releases

Earlier releases applied the adapters automatically. To keep the previous
behavior, select them in `pomec.json`. Handles keep their earlier behavior
without a selection: they are owned and released at scope exit.

| Previous behavior | Selection |
| --- | --- |
| `T **` allocator returning the handle | `{"name": "node_open", "adapter": "handle-result"}` |
| Nullable buffer as `{present, value}` | `"adapter": "optional-record"` on the buffer |
| Fixed rows copied into temporaries | `"adapter": "copy-rows"` on the buffer. Without it, C receives the caller's storage. Results are unchanged unless the C function depends on the address. |

Structs keep the projected record unless listed in `nativeStructs`. A listed
struct changes its source type from a structural record to the declared C
type: initializers must name members in declaration order, and the type is no
longer interchangeable with a record literal type of the same fields.

Without a selection, the import reports a type mismatch for the changed
source signatures.

See the [verification report](verification/c-import-projections.md) for
handwritten C comparisons, lifetime rejections and the CBSS raster example.

For C++ declarations, see [header discovery](cpp-header-discovery.md). Integer
and buffer calls through a handwritten catalog remain available with
[C linkage contracts](cpp-c-linkage.md).
