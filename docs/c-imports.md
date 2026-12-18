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
| `functions[].buffers` | Read-only scalar buffers and their element counts or fixed extents. |
| `functions[].callbacks` | Call-scoped scalar callbacks and their optional context parameters. |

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
- The callback takes and returns scalar values and can return `void`.
  When `context` is declared, its C type is `void *` and the callback
  signature has a trailing `void *`. The generated C trampoline uses
  that argument to call the Pomeranian function and returns its result.
  The context lives until the C call returns. Omit `context` for a
  compatible plain function pointer.
- These projections require a `trustReason` for the reviewed buffer and
  callback behavior. Koichiro must see a borrowing contract for the C
  buffer and for a callback's context pointer. A synchronous adapter assumes
  the callee will finish any callback invocations before returning and will
  release its references to the temporary state.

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
- The projections currently cover read-only buffers of supported scalar
  elements and call-scoped callbacks with scalar parameters. Retained
  callbacks, writable buffers and callbacks with record or pointer payloads
  need additional contracts.
- No variadic functions, unions, bit-fields, array fields or nested type
  declarations inside a struct.
- No borrowed handle results, and one release function for each handle type.
- A handle that must outlive another handle is not expressed. Keep the parent
  in an enclosing scope when the C library requires it.

## Required extensions

An editor that shows its canvas through the CBSS C ABI needs the following
additions. Each one keeps the rule that an undeclared pointer stops the import.

### Byte counts and stride

```c
CbssStatus cbss_raster_surface_update_region(
    CbssRasterSurface *surface, CbssRasterRegion region,
    const uint8_t *bytes, uint64_t byte_length, uint32_t source_stride);
```

For `uint8_t` the derived element count is also the byte length. Validate
the region's stride and dimensions against that length under the native
API's contract.

### Optional and fixed-length pointers

```c
CbssStatus cbss_raster_surface_create(
    uint32_t width, uint32_t height, const uint8_t *initial_rgba,
    CbssRasterSurface **output);
```

`initial_rgba` is null or points to exactly four bytes, and no parameter carries
that length. Support a declared fixed length and an optional value that becomes
a null pointer when absent.

### Retained callbacks

```c
typedef uint32_t (*CbssRenderSurfaceCallback)(
    CbssContext *context, const CbssRenderSurfaceEvent *event, void *user_data);
```

`cbss_context_register_render_surface` returns `CBSS_INVALID_ARGUMENT` for a null
callback, so a canvas cannot be registered without one.

- Start with a generated callback that copies each event into an owned queue.
  Pomeranian reads the queue after the C call returns.
- Keep the queue alive until the callback is unregistered or its context is
  released. The owner relationship must be enforced by the compiler.
- Let the declaration choose the value returned to C.
- Never let the borrowed `context` and `event` pointers escape the callback.

### Dependent handles

Express that one handle must be released before another, such as a registration
before its context. Reject a program that releases the parent first.

### Acceptance check

Import the raster surface and render surface functions from `cbss.h`. Create a
32 × 32 surface, update a region from an array, publish it, draw it into a
registered canvas and read the resulting paint commands. Verify that a short
buffer, a released parent and a missing contract are rejected. Repeat with
ASan and Valgrind using a C fixture that counts live objects and callbacks.

For C++ declarations, see [header discovery](cpp-header-discovery.md). Integer
and buffer calls through a handwritten catalog remain available with
[C linkage contracts](cpp-c-linkage.md).
