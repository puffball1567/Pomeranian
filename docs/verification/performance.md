# Native performance measurements

The tables compare generated code with hand-written C++20. A ratio of 1.000
means equal time. Lower ratios indicate a shorter measured time for the
generated program. Each workload has its own inputs and reference. Averages
across these workloads would have no useful interpretation.

## 2026-12-22 string construction and append

The [runtime probe](../../internal/cppfrontendtest/runtime_probe_test.go)
constructs a record, copies it, appends to a field and reads both versions.
The baseline here already uses in-place field updates from the previous
measurement below. The new emitter passes read-only strings to eligible
private helpers by const reference. It also reserves space for concatenated
strings and combines a fresh value copy and an immediately following
plain append. This avoids growing a second buffer for the copied field.
Escaping callbacks and public functions keep their original signatures.

Medians in milliseconds after one warm-up and seven rotated rounds on Linux
x86-64 with Clang 14, C++20, libstdc++ and `-O2`. Both versions matched the
[handwritten C++ reference](../../internal/cppfrontendtest/testdata/runtime_probe_native.cpp)
on every checksum. Compare variants within each run as host load varied.

| Input | Iterations | Before | After | Handwritten C++ | After / handwritten |
| --- | ---: | ---: | ---: | ---: | ---: |
| 32-byte string | 300,000 | 64.173 | 27.157 | 46.530 | 0.58 |
| 4,096-byte string | 100,000 | 996.720 | 415.959 | 408.453 | 1.02 |

The 4,096-byte ranges overlap at 334.730–450.533 ms for generated code
and 388.419–477.705 ms for handwritten C++. In a separate eight-round
rotation the corresponding medians were 378.699 and 363.110 ms.
Neither run demonstrates a speed advantage over C++ for long inputs.

Valgrind totals include startup and 1,000 iterations on 4,096-byte inputs
with seed `123456789`. All runs returned `13178130104756180788` with zero
errors and zero live bytes at exit. Bytes are cumulative allocations.

| Implementation | Allocations | Bytes allocated |
| --- | ---: | ---: |
| Previous in-place update | 6,004 | 32,863,566 |
| Read-only parameters and reserved concatenation | 3,003 | 16,473,993 |
| Including combined copy and append | 2,003 | 8,278,945 |
| Handwritten C++ | 4,003 | 24,665,469 |

The [four-part join regression](../../internal/cppfrontendtest/string_append_allocations_test.go)
compares generated code with a separate handwritten implementation using
one reserved buffer. Both processes made 132 allocations totalling 615,499
bytes for 128 joins. The [update tests](../../internal/cppfrontendtest/string_updates_test.go)
cover embedded zero bytes, self-append, independent copies and checked
indexing. Native checks used the locally built
[Koichiro v0.5.2 executable](koichiro-v0.5.2.md) before compilation.

## 2026-12-22 string updates in arrays and records

The [runtime probe](../../internal/cppfrontendtest/runtime_probe_test.go)
constructs a record, copies it, appends a suffix to one field of the copy
and reads both records. For `copy.data += "?"` this first revision snapshots
the right operand and appends to the selected string in place. The previous
code formed a temporary concatenation and assigned it back. Both versions
evaluate the selector and right operand once, including for self-append.

The table shows medians in milliseconds from the same seven rotated rounds
after warm-up on Linux x86-64 with Clang 14, C++20, libstdc++ and `-O2`.
All checksums matched the [handwritten reference](../../internal/cppfrontendtest/testdata/runtime_probe_native.cpp).

| Input | Iterations | Before | After | Handwritten C++ | After / handwritten |
| --- | ---: | ---: | ---: | ---: | ---: |
| Integer control | 30,000,000 | 69.920 | 71.543 | 79.243 | 0.90 |
| 32-byte string | 300,000 | 56.502 | 48.702 | 35.863 | 1.36 |
| 4,096-byte string | 100,000 | 843.313 | 818.898 | 359.706 | 2.28 |

For the long input the ranges overlapped (744.592–1,000.991 ms before
and 728.279–857.588 ms after). The allocation reduction was reproducible.
In a separate Valgrind run of 1,000 iterations the program made 7,004
allocations before and 6,004 after, versus 4,003 in handwritten C++.
All three runs reported zero errors and zero live bytes at exit.
These totals include process startup.

The remaining copies in this revision include passing the input string to the constructor
and to its branch helper. A diagnostic build borrowing the input at both
boundaries made 4,004 allocations with the same checksum. This experiment
applies only to the read-only inputs in this probe. General borrowing
requires preserving snapshots across aliases and calls that mutate inputs.

## 2026-12-21 record and array updates

The [record and array workload](record-storage-and-conversions.md#runtime-measurements)
compares repeated updates and readonly calls with a handwritten C++20 implementation.
Both programs produced `624975250` in every run.

## 2026-12-20 runtime probe

The [runtime probe](../../internal/cppfrontendtest/runtime_probe_test.go) and
[handwritten C++](../../internal/cppfrontendtest/testdata/runtime_probe_native.cpp)
produced matching checksums on Linux x86-64 with Clang 14, C++20 and `-O2`.
Each column reports the median of seven timed runs in milliseconds, followed
by the range. The probe rotates the launch order after one warm-up per variant.
Other regression tests ran concurrently. Use these samples to identify work
for isolated measurements.

| Input | Iterations | Generated | Handwritten | Checksum |
| --- | ---: | ---: | ---: | ---: |
| Integer | 30,000,000 | 71.715 (67.277–73.426) | 79.009 (74.616–85.157) | 4278023174912881216 |
| 32-byte string | 300,000 | 48.740 (47.182–55.779) | 30.853 (28.516–33.305) | 11633803188256940926 |
| 4,096-byte string | 100,000 | 956.465 (890.035–1066.633) | 387.552 (350.287–503.169) | 9401757778779165935 |

The text workloads compare equivalent results with different storage costs.
The generated constructor takes a string by value on each iteration, and
the field update builds a concatenated string. The reference constructor
borrows a constant string and updates the copied field with `+=`. The probe
does not isolate the cost of each difference. Both C++ sources passed
Koichiro before compilation.

## 2026-12-15 at a glance

These are elapsed time ratios against handwritten C++ on Linux x86-64
with C++20 at O2. Parentheses give the range across four caller and link
positions. Each range includes 1. See the [array field study](array-field-cost.md)
and [paired run](paired-probes.md)
for the processor, input sets, CPU times and same-object controls.

| Workload | Clang 14 | GCC 11.4 |
| --- | ---: | ---: |
| Native structure fields | 1.004 (0.953–1.088) | 1.044 (0.987–1.112) |
| Record fields | 1.001 (0.893–1.056) | 0.971 (0.815–1.178) |
| Multidimensional array update | 0.999 (0.964–1.032) | 0.995 (0.908–1.113) |
| Shift and checked array update | 1.021 (0.816–1.176) | 1.014 (0.910–1.131) |
| Signed right shift | 1.020 (0.846–1.312) | 0.904 (0.623–1.343) |
| References to temporary members | 1.013 (0.941–1.096) | 1.017 (0.930–1.111) |

## Measurement records

| Workload | Evidence | What the comparison covers |
| --- | --- | --- |
| Multiple scalar owners | [Branch and cleanup comparison](scalar-lifetimes.md) · [Data](scalar-lifetimes.json) | Object code with and without allocation elision |
| Scalar allocations in loops | [Iteration and cleanup comparison](scalar-loops.md) · [Data](scalar-loops.json) | Unsigned counter updates, nested loops and allocation retention |
| Early loop returns | [Control flow and allocation elision](scalar-loop-exits.md) · [Data](scalar-loop-exits.json) · [Regression data](scalar-loop-regression.json) | Nested cleanup and native for initializers |
| Fixed-width bitwise operations | [Bitwise and integer cast comparison](scalar-bitwise.md) · [Data](scalar-bitwise/bitwise.json) | Integer promotions, XOR scheduling and allocation retention |
| Fixed-width arithmetic | [Wrapping arithmetic](scalar-arithmetic.md) · [Data](scalar-arithmetic/arithmetic.json) | Direct C++ operators, result widths and object code with allocations retained |
| Shifts and integer division | [Operand bounds](scalar-bounded.md) · [Data](scalar-bounded/bounded.json) | Shift counts, nonzero divisors and intermediate bitwise casts |
| Bit and byte order | [Reversals and rotations](scalar-transforms.md) · [Data](scalar-transforms/transforms.json) | Compiler intrinsics, C++20 fallback and allocation retention |
| Integer boundaries | [Checked scalar results](scalar-boundaries.md) · [Data](scalar-boundaries/boundaries.json) | Conversions, alignment, overflow and result copies across delete |
| Overflow arithmetic | [Checked and saturating operations](scalar-overflow.md) · [Data](scalar-overflow/overflow.json) | Wrapped values, overflow flags and saturation with explicit release |
| Fixed arrays and byte order | [Byte encoding and updates](scalar-bytes.md) · [Data](scalar-bytes/bytes.json) | Integer encoding, array copies and indexed updates across delete |
| Nested records and fixed arrays | [Field updates and row copies](scalar-fields.md) · [Data](scalar-fields/fields.json) | Mixed field and index paths while a scalar allocation is live |
| Owned array access and reordering | [Results](scalar-owner-access.md) · [Object comparison](scalar-owner-access/changes.json) | Default reads, handle swaps and moves under Clang and GCC |
| Owned array intervals | [Results](scalar-intervals.md) · [Object comparison](scalar-intervals/changes.json) | Executed instruction counts for range transfer, extraction and consuming slices |
| Scalar code generation | [Results](scalar-codegen.md) · [Function changes](scalar-codegen/changes.json) | Exact matches against a fixed reference, size changes and remaining differences |
| Vector storage and ranges | [Results](scalar-ranges.md) · [Isolated code](scalar-ranges/probe.json) | Direct vector members, ownership transfers and overlapping updates |
| Moving boxes and owning arrays | [Lifetime and code comparisons](scalar-moves.md) · [Data](scalar-moves/moves.json) | Transfers, replacement, growth and extraction with explicit scalar allocation |
| Borrowed boxes and dynamic arrays | [Lifetime and code comparisons](scalar-borrows.md) · [Data](scalar-borrows/borrows.json) | Checked reads, fallback values and in-place updates alongside explicit allocation |
| Matched scalar allocation | [Box and explicit new/delete](scalar-ownership.md) · [Data](scalar-ownership.json) | Paired CPU and elapsed time with allocations retained and elided |
| Integer bounds and scoped ownership | [API costs](api-cost.md) · [Data](api-cost.json) | Throughput, allocations and optimized function bodies |
| Text conversion and split/join | [Initial costs](text-cost.md) · [Follow-up](text-order.md) · [Data](text-order.json) | Direct C++ and a separate implementation that builds a vector |
| References to returned objects | [Lifetime tests](reference-temporaries.md) · [Array fields](native-array-fields.md) · [Index scheduling](temporary-index-order.md) | Object lifetime, access order and code placement |
| Fixed-width arithmetic | [C++20 emission](scalar-cpp20.md) · [Native parity](native-parity.md) | Signed shifts, checked array updates and integer code generation |
| Arrays in structs and records | [Checked fields](array-field-cost.md) · [Data](probes/2026-12-15-fields) | Indexing, initialization and compile-time range proofs |
| Multidimensional arrays and repeated probes | [Paired measurements](paired-probes.md) | Named and literal indices, caller position, link order and same-object controls |

## Selected earlier measurements

| Operation | Generated / C++ time | Other measurements |
| --- | ---: | --- |
| Clamp | 1.0035 | 3.135 vs 3.131 ns per call |
| Inclusive range | 0.9994 | 3.992 vs 3.983 ns per call |
| Value addition | 1.0013 | 8 bytes for either implementation |
| Scoped Box versus raw C++ allocation | 1.0000 | Clang eliminated both local allocations |
| ASCII lower, 8 KiB | 0.9926 | 1 allocation, 8,193 bytes |
| ASCII upper, 8 KiB | 0.9996 | 1 allocation, 8,193 bytes |
| Split and rejoin, 8 KiB | 1.0002 | 236 allocations reduced to 3 |
| Split and compact, 8 KiB | 0.9792 | 236 allocations reduced to 1 |

The first four rows use paired medians from the API cost study. The text
rows use the [direct C++ baseline](text-order.md#balanced-comparisons).
The differences in all four text rows are within one block median absolute
deviation. Input sizes, compiler options and memory checks are recorded
in each study.

## Changes over time

| Workload | Compiler | Earlier / C++ | Revised / C++ | Revised / earlier | Record |
| --- | --- | ---: | ---: | ---: | --- |
| Temporary member array access | GCC | 1.462 | 1.009 | 0.696 | [Field access](native-array-fields.md) |
| Temporary member array access | Clang | 1.142 | 1.130 | 1.023 | [Field access](native-array-fields.md) |
| Temporary member index scheduling | GCC | 0.970 | 1.020 | 1.067 | [Scheduling](temporary-index-order.md) |
| Temporary member index scheduling | Clang | 1.003 | 1.012 | 0.984 | [Scheduling](temporary-index-order.md) |
| Signed right shift | Clang | 3.011 | 0.998 | 0.344 | [Scalar operations](scalar-cpp20.md) |
| Shift and checked array update | Clang | 1.674 | 1.000 | 0.579 | [Scalar operations](scalar-cpp20.md) |
| Multidimensional array update | Clang | 1.028 | 0.999 | 0.982 | [Paired probes](paired-probes.md) |
| Multidimensional array update | GCC | 1.147 | 0.995 | 0.898 | [Paired probes](paired-probes.md) |

Each row represents separate pairwise runs. The last ratio is measured
directly. Timing variation can prevent the three columns from dividing
exactly. In particular, the earlier Clang member-access gap did not
reproduce in the scheduling study. That study also recorded slower GCC
timings relative to its earlier emitter. Neither result supports a
general speed ranking.

## Adding results

Keep the previous record. Add a dated run with the exact inputs, tool
identities, optimization flags and a link to the data. Check the matching
reference first. Record residual differences, same-object controls and
variation across placements. See the [measurement policy](../api-performance.md)
and [paired runner instructions](paired-probes.md#reproduction).
