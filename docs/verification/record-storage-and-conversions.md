# Record storage and explicit conversions

Measurements on 2026-12-21 used Linux x86-64 and Ubuntu Clang 14.0.0.

## Nested record storage

[Issue #24](https://github.com/puffball1567/Pomeranian/issues/24) uses a
binary tree of records with one 32-bit field at each leaf. An uncalled
function reads the same leaf repeatedly. Both `pomec check` and
`pomec emit -emit kir` succeeded in all four cases.

| Depth | Reads | Previous frontend bytes reported in #24 | Frontend bytes | Emitted KIR bytes |
| ---: | ---: | ---: | ---: | ---: |
| 6 | 1 | — | 20,710 | 23,114 |
| 7 | 1 | Encoding limit | 40,557 | 43,301 |
| 6 | 400 | 61,723,799 | 302,803 | 1,053,332 |
| 6 | 450 | 69,425,049 | 338,153 | 1,182,432 |

The [regression test](../../internal/cppfrontendtest/record_storage_test.go)
checks output size, KIR round trips, deterministic re-encoding and C++
emission. The [record format](../kir.md#record-layout-encoding) retains
the existing size limits. The driver identifies output and diagnostic
overflows separately.

## Runtime measurements

The [Pomeranian workload](../../internal/cppfrontendtest/testdata/record_array_edits/workload.pome)
and [handwritten C++20 program](../../internal/cppfrontendtest/testdata/record_array_edits/workload.cpp)
append 25,000 elements to each of two arrays, update and read 25,000
elements, then return 250 modified copies of the grid. Each run printed
`624975250`. Elapsed times include process startup and output collection.
The launch order alternated within pairs.

| Comparison | Program | Timed runs | Median (ms) | Range (ms) |
| --- | --- | ---: | ---: | ---: |
| `pomec build -O 2` | Installed v0.3.2 | 6 | 493.128 | 477.254–590.177 |
| `pomec build -O 2` | Updated compiler | 6 | 2.316 | 1.996–2.534 |
| `clang++ -std=c++20 -O2` | Updated compiler's emitted C++ | 30 | 2.728 | 2.417–3.783 |
| `clang++ -std=c++20 -O2` | Handwritten C++ | 30 | 2.802 | 2.465–3.887 |

The Clang comparison discarded two warm-up pairs. The ranges overlap.
This sample measures the combined workload and does not isolate the
contribution of each change. The installed baseline predates v0.3.4 used
in the performance reports.

The [array edit test](../../internal/cppfrontendtest/testdata/record_array_edits/main.pome)
also checks separate destination fields, preserved copies, out-of-range
writes and reads of the receiver before appending.

- [#25](https://github.com/puffball1567/Pomeranian/issues/25) updates a scalar
  array in place when the root and complete field path match.
- [#26](https://github.com/puffball1567/Pomeranian/issues/26) evaluates eligible
  scalar helper calls, conditional arguments and scalar record literals before
  the first append. A conditional read index permits borrowing the array
  when its condition and both branches are readonly. Unknown effects, native
  aliases and throwing calls retain the fallback.
- [#27](https://github.com/puffball1567/Pomeranian/issues/27) uses const
  references for eligible private readonly record parameters. Exported
  signatures and address-taken functions retain their declared contracts.
  An identity spread of a local can return the local directly when no
  deferred work or alias requires a snapshot. In a nonthrowing function, a
  same-shape return spread that replaces scalar fields with read-only
  expressions evaluates every replacement before moving untouched storage.
  Replacement calls retain the normal
  snapshots. The [replacement fixture](../../internal/cppfrontendtest/testdata/record_spread_updates)
  swaps two fields using their original values and preserves the array and input
  record.

## Record regressions with Koichiro v0.6.0

On Linux x86-64 with Clang 14, the development driver and checked Pomeranian
v0.3.7 frontend passed the reduced issue reproductions below.
[Koichiro v0.6.0](koichiro-v0.6.0.md) checked each generated translation unit.

| Workload | Result |
| --- | --- |
| Nested type at depth 7 and one read | `pomec check` passed. Emitted KIR was 30,132 bytes. |
| Nested type at depth 6 and 450 reads | `pomec check` passed. Emitted KIR was 1,175,863 bytes. |
| 100,000 field appends and 100,000 same-field writes | Printed `100001`. Generated code used in-place append and checked element writes. |
| 100,000 iterations appending a call result and a conditional call result | Printed `200005`. Neither append copied the receiver. |
| 10,000 returned scalar updates on a record with 100,000 array elements | Printed `50005000`. Read-only calls used a reference, and returning the updated record moved the array after evaluating the scalar replacement. |

## Native verification

The frontend gate used [Koichiro v0.4.4](koichiro-v0.4.4.md), revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The positive control passed. Across 256 translation units, the checker
reported 110 memory functions, 26 verified and zero Red findings.
The combined timing sources had seven verified memory functions out of
seven, zero Red findings and no unsafe vouches.

The [class conversion tests](../../internal/cppfrontendtest/class_conversion_test.go)
compare explicit casts and short-circuit conditions with
[handwritten C++](../../internal/cppfrontendtest/testdata/class_conversions/reference.cpp),
reject 11 invalid declarations or uses, and link C11 and C++20 clients to
an exported scalar function. The conversion and array edit comparisons
passed Clang at O0 and O2, GCC, ASan with UBSan, LSan and Valgrind Memcheck.
These checks cover the exercised paths and input values.

## KIR transport for record-bearing containers

An application and its six test entry points were measured on Linux x86-64 with Clang 14.
For each source, the checked frontend generated raw KIR from the project's
binding catalog. The table reports serialized bytes. The inputs include
the application changes made after the original size report.

| Entry | Pomeranian v0.3.2 | Compact records | Shared compound types |
| --- | ---: | ---: | ---: |
| Application | 53,804,335 | 5,881,182 | 2,976,169 |
| Core test | 4,912,166 | 831,791 | 560,153 |
| Snapshot test | 57,830,127 | 6,045,525 | 2,988,289 |
| File test | 60,151,068 | 6,068,012 | 3,008,961 |
| Frame test | 65,348,956 | 6,113,957 | 3,033,676 |
| Turn test | 57,317,014 | 6,054,117 | 2,994,646 |
| Tag test | 65,898,825 | 6,111,662 | 3,031,020 |

The compiler decoded identical modules in the two compact formats for
all seven inputs. The nested container regression repeated 450 reads from
an array of deeply nested records. The frontend output was 381,150 bytes,
and the emitted KIR was 1,465,508 bytes. Decoding and re-emitting it
preserved C++ output byte for byte.

An independent transport fixture produced 65 MiB of whitespace followed
by valid quickstart KIR. Pomeranian v0.3.2 surfaced a broken pipe.
The current CLI reports the 64 MiB budget, includes the exact byte count,
and suggests the override. With `-max-kir-mib 80` it decoded and emitted
the module successfully. Tests also cover the exact configured limit,
one byte over it, and an oversized diagnostic stream.

Koichiro v0.5.3, release revision
`4a1d815257520f7e965d432ebc7e1bf2aefe0e8a`, checked the 256-translation-unit
frontend before compilation. It reported zero Red findings and covered
file-wide ownership, bounds and initialization. Its executable SHA-256
was `62a23cf23860a177a84557e5d3db03d5a9f16e84fb6ffbd9d9972ea776833aba`.
The development checkout included newer copy, move and ownership analysis
at `e20bea4`. The tests used the verified release binary.

The rebuilt frontend SHA-256 was
`5bf368b80f469eb784788684adff534c26659293a63c6e2773e7778e68413cc7`.
The driver SHA-256 was
`58abf8d3b10cb1440c5fb51e2381913e928ee58444637374de56a320c556abb3`.

The full application check completed source lowering and reached Koichiro
with the configured lock and reference checks. Koichiro rejected the
generated C++ before native compilation with 178 `UNDECLARED_SHARED_DATA`
findings and one `REF_RETURN_UNDECLARED` finding. The seven-input comparison
above records transport and decode results.

The rebuilt compiler passed the native smoke suite and the four C import
fixtures. The record and import differential tests passed ASan, UBSan,
LSan and Valgrind with their respective memory test profiles.
