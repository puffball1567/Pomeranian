# Selected C ABI library exports

Library source may select a fixed-width scalar function for both native C++
and C ABI publication:

```ts
function increment(x: int64): int64 { return x + 1; }
export c function add(x: int64, y: int64 = 2): int64 {
  return increment(x) + y;
}
export c const positive = (x: int64): boolean => x > 0;
export function nativeOnly(x: int64): int64 { return add(x); }
```

`export c` is accepted only in library mode. Ordinary `export` retains native
C++ namespace linkage; it does not implicitly become a C ABI. Selected functions
also remain available through the native namespace. Helpers and default-argument
adapters remain private. C callers must provide all parameters; defaults apply
only to calls in source code.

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
Boolean uses `uint8_t` transport: zero is false,
nonzero is true, and results are normalized to 0 or 1. Arrays, records, callbacks,
owned values and pointers are not C ABI parameters in this source profile.
The public C symbol is the source function name; custom aliases are not provided.
Reserved names and collisions with the selected C++ namespace are rejected.
Distinct libraries must choose distinct global C symbols.

The C interface defines scalar linkage. It does not specify general struct layouts,
translate exceptions or guarantee compatibility across toolchains. Callers and
implementations must target compatible platforms and ABIs. The generated C header
uses fixed-width types; it does not carry the C++ implementation's target-profile
assertions. Arithmetic trap behavior remains the same as ordinary source calls.
The retained Go library emitter rejects modules with selected C exports.
