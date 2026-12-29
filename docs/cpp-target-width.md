# Explicit pointer-width integer profile

The independent frontend supports `isize`, `usize` and `uintptr` when a 32- or
64-bit pointer-width profile is explicitly selected. The signed type maps to
`int32`/`int64`; both unsigned types map to `uint32`/`uint64`. They compose with
aliases, arrays, records, function signatures, conversions and integer operations.
They are transparent integer aliases, not pointer values or nominal address types.

```ts
type Offset = isize;
function advance(value: Offset): Offset { return value + 1; }
function result(): int64 { return int64(advance(isize(41))); }
```

Select a profile with the generation command:

```sh
go run -buildvcs=false ./tools/kir-source \
  -frontend "<path-to-checked-frontend>" -pointer-bits 64 \
  -koichiro "<path-to-koichiro>" -executable program.kirsrc
```

The raw frontend accepts `--pointer-bits 32` or `--pointer-bits 64`, optionally
combined with `--library`. Without the flag, these types are unavailable; no host
width is inferred. Their names cannot be redefined by type aliases. The setting
applies to the whole compilation unit and must match the requested driver profile.

## Target contract

KIR stores the choice as `pointerBits`; zero/omitted means unspecified. Nonzero
values other than 32/64 are rejected. The generated C++ implementation and public
library header assert `sizeof(void*) * CHAR_BIT` equals the specified width.
Using an incompatible C++ compiler target therefore fails at compilation rather
than silently producing an artifact with a different pointer-size assumption.
The retained Go emitter rejects this C++ target contract instead of ignoring it.
Handwritten Go remains an independent oracle for matching integer operations.

For checked source artifacts, select Clang's analysis target and sysroot with
`-target` and `-sysroot` when the host defaults do not satisfy the contract.
Pointer width alone does not specify an ABI: alignment, endianness, C++ `int` and
`long` widths require the data-model option below; calling conventions and foreign layouts remain separate work.
This profile does not enable pointer dereferences, integer-to-pointer casts,
MMIO, freestanding builds or raw memory management.

## Evidence boundaries

Tests check both 32/64-bit type resolution, metadata round trips, library guards,
driver forwarding and invalid configurations/literals. Runtime differential tests
use the native pointer width; the incompatible-width header is required to fail
compilation. A 64-bit-host run is not evidence of native 32-bit execution or a
complete cross-compilation toolchain. See the [verification record](koichiro-compiler-verification.md).

## C++ integer data models

Select `-data-model ilp32|lp64|llp64` in the generation driver, or
`--data-model` in the raw frontend. This also sets the pointer-width profile.
An explicit conflicting pointer width is rejected in either argument order.
No model is inferred from the build host.

| Model | `c_int` / `c_uint` | `c_long` / `c_ulong` | Pointer width |
| --- | --- | --- | --- |
| `ilp32` | 32 bits | 32 bits | 32 bits |
| `lp64` | 32 bits | 64 bits | 64 bits |
| `llp64` | 32 bits | 32 bits | 64 bits |

These reserved names are transparent fixed-width integer aliases enabled by the
model selection. The model also supplies the widths of `int`, `long` and
`long long` used for [integer literal types](cpp-integer-conversion.md#integer-literal-types),
so `7l` is an `int64_t` under LP64 and an `int32_t` under ILP32 and LLP64.
Without a data model, literals use the hosted Linux x86-64 target (LP64).
Arithmetic on these aliases follows the C++ integral promotions and
[undefined-behavior rules](cpp-integer-conversion.md#undefined-operations)
like any other fixed-width integer.

```ts
function extend(value: c_int): c_long { return c_long(value) + 1; }
function result(): int64 { return int64(extend(c_int(41))); }
```

KIR preserves `dataModel` alongside `pointerBits`. Its validator requires a known
model and matching pointer width. The implementation and public C++ header check
the native `int` and `long` widths as well as pointer width. Thus LP64 and LLP64
are distinguished even though both use 64-bit pointers. The generated API still
uses fixed-width C++ types: this is a width contract, not nominal C++ type identity,
overload equivalence, foreign layout verification or complete ABI compatibility.

Tests cover all three resolutions and independently probe the native C++ model
to verify header acceptance/rejection. Runtime differential evidence currently
covers LP64; ILP32/LLP64 execution is not claimed. Compiler memory checks process
each of the three profiles separately.

The [cross-target width probes](../internal/cppfrontendtest/target_width_cross_abi_test.go)
compare the emitted implementation and header guards, then compile the guards
with Clang for i686 Linux (ILP32), x86-64 Linux (LP64), and x86-64 Windows
(LLP64). They use Clang's target `CHAR_BIT` and a handwritten `sizeof` check.
Each target accepts its matching model and rejects the other two. The probes
measure compiler ABI widths without target SDKs. Runtime tests use the native
host toolchain.
