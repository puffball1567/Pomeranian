# Checked array fields and scalar updates

This follow-up covers [local references to temporary members](reference-temporaries.md)
and [passing members to functions](temporary-arguments.md). Source syntax and
the lifetime of the complete enclosing object are unchanged.

## Generated code

The [comparison program](../../internal/cppfrontendtest/testdata/native_array_fields/main.pome)
uses two fields with the same name and outer extent. One selects a scalar
and the other selects a row.

```ts
type Line = struct { samples: int64_t[2]; };
type Matrix = struct { samples: int64_t[2][3]; };
type Packet = struct { header: Line; data: Matrix; };
```

Given a mutable packet and a read-only copy, both accesses preserve the
type of the selected storage.

```ts
let edit: CppRef<int64_t> = packet.header.samples[i];
const row: CArrayRef<int64_t[3]> = copy.data.samples[i];
edit += row[j];
packet.data.samples[i][j] += edit;
```

- A runtime first index calls a [checked accessor](../../kir/native_array_field_cpp.go)
  overloaded on the concrete parent type and its const qualification.
  The field selection stays inside the accessor. The returned reference
  points into the parent. Subsequent runtime indices retain their own checks.
- For named scalar arrays, [validated literals](../../kir/array_validate.go)
  use direct subscripting. A scalar read produces a value. Writes preserve
  RHS evaluation and the existing arithmetic helpers.
- An integer compound assignment to a named struct member can use the
  member expression directly when the RHS is a literal or a named variable
  or member. Calls, temporary receivers and indexed paths still stage
  operands to preserve order and single evaluation.

## Verification

Linux x86_64, Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind 3.18.1.
The [Koichiro 0.4.4 binary](koichiro-v0.4.4.md) was built from
`c7d83e383290f446916c45ff8b383e33d7d84fb3` with SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The comparison checkout at `720c49b6be520c99b484e0e1761caaab55c7880a`
had the same committed tree. Local edits to per-axis coverage reporting
were excluded from this build.

Koichiro ran before native compilation. Its positive control passed.
The frontend check covered 252 translation units and 912 function-name
entries with ownership, bounds and initialization enabled. The report
listed 105 memory functions, 26 verified and zero Red findings. The
comparison probes also enabled reference checks.

The focused runs passed 53 top-level KIR tests and 33 top-level frontend
tests with no skips on the final runs. Eleven programs each matched
handwritten C++ on 768 input pairs. The [new test](../../internal/cppfrontendtest/native_array_fields_test.go)
compares the program above with a [handwritten implementation](../../internal/cppfrontendtest/testdata/native_array_fields/reference.cpp)
using Clang UBSan at O0 and O2, GCC UBSan at O2, Clang ASan with UBSan
at O0 and O2, standalone LSan at O2 and Valgrind Memcheck at O0 and O2.
A static-only control widened all four outer guards from `< 2` to `<= 2`.
Koichiro reported `INAPPROPRIATE_BOUND` at all four locations. The control
was never compiled or executed.

The [field path tests](../../kir/native_array_field_cpp_test.go) cover
all four combinations of constant and runtime row and column indices.
[Scalar access tests](../../kir/native_scalar_access_test.go) check reads,
writes and updates at both endpoints, negative and past-end literals,
runtime indices, self-assignment and RHS calls.

Frontend Memcheck on the new program recorded 5,203 allocations, 5,203
frees, no live bytes at exit and zero errors. Its KIR output was byte
identical to the uninstrumented run.

The local member, field argument and row argument programs also passed the
[8,192-pair sweep](temporary-arguments.md#additional-checks) for handwritten
C++, previous output and revised output. Each result matched an independent
calculation under Clang ASan with UBSan including stack lifetime checks and
GCC UBSan.

## Optimized comparisons

See the [index scheduling follow-up](temporary-index-order.md) for the later Clang comparison.

GCC's early dead-store elimination dump and the final machine code showed
stores to unused parts of temporary structs. Passing the parent to the
accessor alone reduced the count of instructions addressing the stack via
`%rsp` from 38 to 36 in the local member probe. Simplifying either the
member update or the literal subscript operations in isolation on that
version reduced it to 29. Applying both reduced it to 22, equal to the
handwritten count. Counts are static occurrences in disassembly, not
dynamic memory transactions.

The [paired procedure](reference-temporaries.md#optimized-c-comparison)
used C++20 at O2 without LTO, one logical CPU, 1.5 million calls per batch,
four warm-up pairs and twelve measured pairs alternating execution order.
Checksums matched throughout. The table reports medians of the paired
ratios across both link orders. Two runs compared the previous output
with handwritten C++. Three runs compared revised output with each of the
other implementations, including one run with reversed driver roles.
Each run and link order contributes one median. Ratios below one mean
less elapsed time for the numerator. Each comparison was timed separately.

| Compiler and program | Bytes, previous → revised | Previous / handwritten | Revised / handwritten | Revised / previous |
| --- | ---: | ---: | ---: | ---: |
| GCC, local members | 491 → 343 | 1.462 | 1.009 | 0.696 |
| GCC, field arguments | 176 → 168 | 1.148 | 0.946 | 0.883 |
| GCC, row arguments | 324 → 321 | 0.875 | 0.873 | 0.974 |
| GCC, indexed C array aliases | 279 → 278 | 1.021 | 1.018 | 0.968 |
| Clang, local members | 238 → 238 | 1.142 | 1.130 | 1.023 |
| Clang, field arguments | 114 → 114 | 0.992 | 0.996 | 0.988 |
| Clang, row arguments | 261 → 261 | 0.895 | 0.891 | 1.018 |
| Clang, indexed C array aliases | 222 → 222 | 0.994 | 1.000 | 1.014 |

Sizes include the probe and its private evaluation function if emitted
separately. Clang emitted identical instructions before and after for
each program. Small timing changes occurred even with identical instructions.
The GCC local member revised/previous ratio ranged from 0.655 to 0.726
and the field argument ratio from 0.811 to 0.981.

The [local member program](../../internal/cppfrontendtest/testdata/temporary_members/main.pome)
computes `bits % 3` at the selection, whereas its
[handwritten counterpart](../../internal/cppfrontendtest/testdata/temporary_members/reference.cpp)
computes the column before the factory calls. In a separate Clang control,
moving only that computation to the earlier position in Pomeranian produced
235 bytes and generated/handwritten ratios of 1.005 and 1.040. Moving
the handwritten computation to the selection instead produced 238 bytes
and ratios of 1.065 and 1.045. The remaining differences include instruction
scheduling. General code generation preserves the source evaluation order.
These measurements apply to the selected programs and toolchains.
