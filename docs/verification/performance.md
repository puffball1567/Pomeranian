# Native performance measurements

The tables compare generated code with hand-written C++20. A ratio of 1.000
means equal time. Lower ratios indicate a shorter measured time for the
generated program. Each workload has its own inputs and reference. Averages
across these workloads would have no useful interpretation.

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
