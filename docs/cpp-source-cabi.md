# Selected C ABI library exports

Library source may select a function with a fixed-width value signature for
both native C++ and C ABI publication:

```ts
function increment(x: int64): int64 { return x + 1; }
export c function add(x: int64, y: int64 = 2): int64 {
  return increment(x) + y;
}
export c const positive = (x: int64): boolean => x > 0;
export function nativeOnly(x: int64): int64 { return add(x); }
```

Selecting `export c` in a library's entry module publishes a C symbol as well
as the native C++ namespace entry. Ordinary `export` publishes the native C++
namespace entry alone. Helpers and default-argument adapters remain private.
C callers must provide all parameters. Defaults apply to calls in source code.

A Pomeranian module can use the same declaration through a source import, for
example `import { add } from "./api.pome"`. The importing build compiles the
function as a source dependency with an internal symbol. To call a separately
compiled library through its C ABI, register the generated header in `cHeaders`
and use [`import c`](c-imports.md).

Use [library packages](library-packages.md#a-shared-library-for-a-c11-project)
to build the selected interface and install its header and library together.

```sh
pomec package --c-shared -library sample -o dist/sample api.pome
```

To emit the individual source and headers for a custom build, run

```sh
pomec emit -library sample -o api.cpp api.pome
pomec emit -library sample -header -o api.hpp api.pome
pomec emit -library sample -cabi-header -o api.h api.pome
```

The native header declares `sample::add`, `sample::positive` and
`sample::nativeOnly`. The C-compatible header declares only global `add` and
`positive`. It can be included from C11 or C++; C++ declarations use `extern "C"`
and `noexcept`. Compile C callers as C and link their objects with the generated
C++ translation unit using the target C++ toolchain. Do not compile generated C++
as C. Header emission fails if no C exports are selected.

Parameters and results support signed/unsigned 8/16/32/64-bit integers and
boolean, plus IEEE float32/float64 and void results. The floating types use
native C `float`/`double` transport under a compatible platform ABI and the
[floating-point host contract](cpp-source-overview.md#floating-point-values).
Boolean uses C11/C17 `_Bool` (spelled `bool` through `<stdbool.h>`) and C++
`bool`, with the size and representation of the selected target ABI. A C
caller's integer argument converts to `false` or `true` at the call.
The public C symbol is the source function name; custom aliases are not provided.
Reserved names and collisions with the selected C++ namespace are rejected.
Distinct libraries must choose distinct global C symbols.

## Pass structs by value

A C ABI aggregate is a [native struct](cpp-native-structs.md) declared with
`struct`. It contains at least one named member. Members are fixed-width
integers, booleans, `float32`/`float64`, nested C ABI structs and nonempty
fixed arrays of those types. Explicit `alignas` is not part of this profile.

```ts
type Flags = struct { offset: int16_t; enabled: boolean };
type Packet = struct { total: uint32_t; flags: Flags; tail: uint8_t; lanes: int8_t[2][3] };

export c function Advance(packet: Packet): Packet {
  packet.total += 1;
  return packet;
}
```

The generated C11 header declares each struct under its source name, with
the members in declaration order, before any struct that contains it:

```c
typedef struct Flags {
  int16_t offset;
  bool enabled;
} Flags;
typedef struct Packet {
  uint32_t total;
  Flags flags;
  uint8_t tail;
  int8_t lanes[2][3];
} Packet;
typedef Packet kir_cabi_Advance_parameter0;
typedef Packet kir_cabi_Advance_result;
Packet Advance(Packet p0);
```

A handwritten C declaration with the same members in the same order has the
same layout, because the C compiler lays out both from the same
declaration rules for the selected target. The per-signature aliases remain
available. The native C++ library header declares the same global structs and
the namespace function, for example `sample::Advance(Packet)`.

The C++ implementation keeps its own private native struct and checks, with
`static_assert`, that it is standard-layout and trivially copyable and has the
size, alignment and member offsets of the C declaration. The wrapper then copies
the object representation. Identical declarations from separately generated
headers share an include guard, so two headers can be included together. Two
different structs with the same name conflict in C; a module that exports two
distinct structs with one name, or a struct and a function with the same name,
is rejected.

Structural record types such as `type Packet = { ... }` are ordered by field
name inside the compiler and have no declaration order. They are rejected in
`export c` signatures with a diagnostic that asks for a `struct` type.
Strings, pointers, callbacks, unions, enums and owned values have no C ABI
layout in this profile. The C ABI remains a hosted library interface. The
retained Go library emitter rejects modules with selected C exports.

## Native ABI compatibility

C and C++ declarations of exported functions use the selected target's
native types: `_Bool`/`bool` for booleans and named structs in declaration
order for aggregates. A struct imported with
[`nativeStructs`](c-imports.md#named-native-c-structs) cannot be republished
as a new C ABI declaration; it already belongs to its header.

### Migrating from earlier releases

- **Booleans (breaking).** Earlier headers declared boolean parameters and
  results as `uint8_t`. They are now `bool` (`_Bool` in C). Rebuild C and C++
  clients against the new header. On targets where `_Bool` and `uint8_t`
  have the same size, a client built against the old header remains
  compatible while it passes only 0 or 1 and treats results as 0 or 1.
  Passing any other byte value to the new library is undefined behavior; the
  old wrappers accepted such values and treated them as true.
- **Aggregates (breaking).** Earlier development builds accepted structural
  records in `export c` signatures and declared the fields in name order as
  `kir_cabi_record_<digest>`. Declare the type with `struct` instead. The new
  header names the struct after its source declaration and keeps the member
  order, so offsets, padding and size can differ from the earlier header.
  Rebuild all clients against the new header.
- For independently deployed clients that cannot be rebuilt together,
  publish the changed signatures under new symbol names or a new library ABI
  version, and keep the earlier library for existing clients.

## Verification

On Linux x86-64, the scalar ABI matched a handwritten C++20 implementation
for 203 inputs from the same separately compiled C11 client. The struct ABI
test compiles a handwritten C11 client that declares the expected structs
in source order. It checks size, alignment and member offsets, including a
nested member and a two-dimensional array, with `_Static_assert`, and
compares 256 value round trips. A C++ client calls the namespace wrapper.
[Koichiro v0.6.0](verification/koichiro-v0.6.0.md) checks the sources before
compilation, and the comparison runs at O0 and O2 and under ASan, UBSan,
LSan and Valgrind.

```sh
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCABI' -count=1 -timeout=25m -v
go test ./kir -run '^TestCABI' -count=1
```
