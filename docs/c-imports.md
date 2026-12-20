# Importing C libraries

`import c` calls C functions from a registered header. Clang reads the
signatures and Koichiro reads the ownership annotations. The compiler
generates the adapter, so a project does not need a handwritten bridge.

```ts
import c { Counter, hasCounter, counter_create, counter_step } from "counter";

function result(): int64 {
  let counter = counter_create(int32(40));
  if (!hasCounter(counter)) { return -1; }
  return int64(counter_step(counter, int32(2)));
}
```

The counter is released when it leaves its scope. The
[complete example](../examples/c-imports/main.pome) also uses an enum, a
struct, a string result and a macro constant.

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
| `contracts` | Optional header containing only Koichiro annotations, for a library header that cannot be edited. |
| `implementation` | C sources that Koichiro must verify. Paths are relative to the project file. |
| `trustReason` | Review note. Required for buffer and callback projections and when `implementation` is absent. |
| `functions[].outputs` | Parameters through which the call writes one value. |
| `functions[].buffers` | Scalar buffers with counts or fixed extents. Set `writable` to lend mutable storage. |
| `functions[].callbacks` | Call-scoped scalar callbacks or a retained event queue. |
| `functions[].parent` | Borrowed C parameter whose handle must outlive the returned child. |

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

- `@allocator` with `alloc` and `free` turns a struct pointer into a handle.
  Its release function runs once, on every exit from the owning scope.
- `@borrows` and `@unique` lend a pointer for the call. A `const T*` handle is
  read-only. A `T*` handle needs a `let` binding.
  Read a value into a local before passing it to a call that changes the same
  handle.
- `@moves` and `@frees` consume the handle. Later use is a compile error.
- Importing the release function permits an early release by consuming the handle.

Every pointer parameter needs one of these contracts, including strings and
outputs. An undeclared pointer stops the import.

A C constructor can return null. For a handle type `Counter`, import
`hasCounter` to test it. Passing a null handle to another C function traps
before the call.

## Values

| C | Pomeranian |
| --- | --- |
| Integers, `bool`, `float`, `double` | Fixed-width scalar of the same size |
| `typedef int32_t Status` | `Status` as an alias of `int32` |
| `enum Mode` | `Mode.MEMBER`, with its own type |
| Enumerator or scalar macro | Pure call, such as `COUNTER_LIMIT()` |
| `struct` of supported values | Record with the same field names |
| `const char *` parameter | `string`. An embedded NUL traps. |
| `const char *` result | `{ present: boolean; value: string }`, copied after the call |
| `T *` listed in `outputs` | Part of the result |
| `T **` of an `alloc` function | Owned handle. The C status is discarded; test the handle. |

With one output, a `void` function returns that value. A function that also
returns a value gives `{ status, value }`. Several outputs keep their parameter
names, next to `status` when the function returns a value.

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
  C function accepts a null pointer. The Pomeranian argument is
  `{ present: boolean, value: T[N] }`. A present value lends its array.
  An absent value passes null and, when configured, a count of zero.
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
`{"pointer": "initial_rgba", "extent": 4, "nullable": true}`. Pass
`{ present: true, value: rgba }` to supply a `uint8_t[4]` buffer. To request
the C library's default, pass `{ present: false, value: rgba }`.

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

When the native API can deliver events after registration returns, use
`lifetime: "retained"` with a queue. For example, this entry in
`cHeaders[].functions` describes the [event fixture](../internal/cppfrontendtest/testdata/c_retained).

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

Koichiro 0.4.4 accepts an `@raii` class whose destructor omits its release.
The generated owner has a fixed form, and allocation counts, ASan and Valgrind
cover its release paths in the
[import tests](../internal/cppfrontendtest/c_imports_test.go).
See the [C import verification report](verification/c-import-aliases.md)
for the tested alias and ownership cases.

## Limits

- Linux x86-64 with an LP64 data model.
- A writable buffer cannot be optional or combined with another buffer,
  a callback, an output projection or an ownership transfer in the same call.
- Concurrent event delivery, retained user functions and copying pointer
  fields out of events are unsupported.
- No variadic functions, unions, bit-fields, array fields or nested type
  declarations inside a struct.
- No borrowed handle results, and one release function for each handle type.

See the [verification report](verification/c-import-projections.md) for
handwritten C comparisons, lifetime rejections and the CBSS raster example.

For C++ declarations, see [header discovery](cpp-header-discovery.md). Integer
and buffer calls through a handwritten catalog remain available with
[C linkage contracts](cpp-c-linkage.md).
