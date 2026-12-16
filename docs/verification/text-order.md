# Text execution order and generated code

[Isolated timing data](text-order.json) · [Concurrent run and memory profiles](text-order-memory.json) ·
[Source](../../examples/text-cost/kernels.pome) · [Field-vector C++](../../examples/text-cost/reference.cpp) ·
[Direct C++](../../examples/text-cost/direct.cpp) · [Runner](../../examples/text-cost/runner.cpp)

At 8 KiB, the baseline rejoin took 7.03% longer with Pomeranian first
and 6.48% longer with C++ first. Reversing execution order did not
remove that gap. After the change, rejoin took 64.07% less time than
the field-vector reference and 0.02% more than the direct implementation.
The latter difference was smaller than the 0.90 percentage point block
MAD. All 12 comparisons with direct C++ were within one block MAD of
parity. These data do not establish a systematic speed advantage over
equally optimized C++.

## What changed

The baseline driver and its generated C++ match the SHA-256 values for
the updated driver and output in the [previous measurement](text-cost.md).
The Pomeranian source, field-vector C++ and common runner are unchanged.

The baseline passed a by-value string through a private function and then
a converter. Clang retained string moves and short-string checks before
the ASCII loop. The updated public wrapper can apply the transformation
to its own private parameter. It preserves calls to functions with source
contracts, unknown effects or non-value parameters.

When a split feeds a join with literal separators and the field array is
unobservable, the emitter can skip the vector. It streams the replacements
or uses `std::erase` for one-byte deletion. The direct C++ reference makes
the same algorithmic choice. The vector reference remains useful for
measuring the cost of building and reading all the fields. It does not
represent the fastest possible native implementation.

## Balanced comparisons

Each pair has 40 rounds, 20 with either program first. Each block contains
one round in each order, with the starting order chosen by a seeded random
generator. These are separate two-way comparisons. No third program runs
between the two measurements in a round. For each round the runner starts
a fresh process per side, warms up once and measures only the batch loop.
The same CPU affinity applies to both processes. Each row reports the median
of 20 block ratios. The geometric mean of the two ratios in a block cancels
a stable multiplicative first-position effect. MAD is the median absolute
deviation of the block ratios, expressed in percentage points.

The field-vector reference runs against itself as an A/A control. Deviations
from zero in that column reflect measurement variability. The first run
overlapped frontend regression tests. The table uses a second run after those
tests finished. Both runs are retained. Scheduling, frequency and cache state
can still vary. No samples were discarded.

All differences are time relative to the indicated reference. Negative
values mean the numerator took less time. “Before first” and “C++ first”
are medians by order for the baseline compiler versus the field-vector C++.
The other columns use balanced blocks. MAD refers to the after/direct comparison.

| Kernel | Bytes | Before first | C++ first | Before / vector | After / vector | After / direct | MAD | A/A |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| lower | 32 | +5.83% | +3.65% | +4.32% | +0.79% | +0.41% | 0.56 | -0.62% |
| lower | 1024 | +1.08% | +1.06% | +0.90% | -0.38% | -0.63% | 1.59 | -0.99% |
| lower | 8192 | +2.50% | +2.03% | +2.21% | +1.21% | -0.74% | 2.38 | +0.36% |
| upper | 32 | +11.37% | +10.70% | +10.58% | +0.52% | +0.22% | 0.61 | -0.52% |
| upper | 1024 | +3.60% | +3.40% | +3.46% | -0.21% | +0.16% | 0.63 | -0.01% |
| upper | 8192 | +3.25% | +1.38% | +2.75% | +0.75% | -0.04% | 2.04 | +0.51% |
| rejoin | 32 | +7.63% | +8.22% | +6.58% | -37.11% | +0.30% | 2.40 | +0.73% |
| rejoin | 1024 | +13.18% | +11.41% | +11.74% | -70.38% | +0.31% | 2.40 | -1.72% |
| rejoin | 8192 | +7.03% | +6.48% | +6.65% | -64.07% | +0.02% | 0.90 | +0.26% |
| compact | 32 | +5.48% | +4.75% | +4.77% | -68.35% | +1.40% | 4.27 | +0.29% |
| compact | 1024 | +7.22% | +7.01% | +6.86% | -52.66% | -0.60% | 3.90 | -0.19% |
| compact | 8192 | +3.43% | +3.67% | +4.01% | -69.43% | -2.08% | 6.95 | +0.12% |

## Linked code

The linked C++20 binaries use the same runner object. Entry sizes below
exclude callees, so a smaller wrapper may still do more work. The old
rejoin and compact entries called split and join helpers. The updated public
entries perform those operations without separate vector helpers.

| Operation | Before bytes | After bytes | Direct C++ bytes | Comparison with direct C++ |
| --- | ---: | ---: | ---: | --- |
| Lower | 614 | 494 | 494 | Identical function bytes |
| Upper | 614 | 494 | 494 | Identical function bytes |
| Rejoin | 296 | 428 | 428 | Same instructions after resolving direct calls by symbol |
| Compact | 296 | 290 | 290 | Identical function bytes |

The report hashes each public symbol over its full linked extent. It also
hashes disassembly with direct call addresses replaced by resolved names.
The two rejoin functions use different relative offsets for calls including
`std::string::reserve`. The executable sections as a whole differ. Matching
one entry does not establish equivalence for every caller, library or target.

## Allocation and correctness

Valgrind DHAT subtracted one-call totals from nine-call totals and divided
by eight. These figures include the copy from the retained caller input.
The updated compiler and direct reference matched in block counts and
requested bytes across all 12 operation/size pairs.

| 8 KiB input | Before blocks / bytes | After blocks / bytes | Direct C++ blocks / bytes |
| --- | ---: | ---: | ---: |
| Lower or upper | 1 / 8,193 | 1 / 8,193 | 1 / 8,193 |
| Rejoin | 236 / 40,933 | 3 / 32,771 | 3 / 32,771 |
| Compact | 236 / 40,427 | 1 / 8,193 | 1 / 8,193 |

All four implementations produced the same 56 complete byte results as
the independent Python expectations at `-O0` and `-O2`. The first run also
checked these outputs under ASan with UBSan, standalone LSan and Valgrind
Memcheck with all leak kinds treated as errors. No findings were reported.
The separate sandboxed frontend and KIR suites skipped their LSan
subtests due to ptrace restrictions. The standalone run above covered
the four benchmark implementations. The [edge program](../../examples/text-cost/edges.pome) returned zero for
embedded NUL and high bytes, non-overlapping multi-byte matches, empty
delimiters, limited splits and replacements containing the delimiter.

Koichiro 0.4.3 at release revision `c33e39689b158f3da297089602152d4f5363e67d`,
SHA-256 `1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`,
ran before native compilation. The frontend positive control passed with
251 translation units checked and zero Red findings. Ownership, bounds and
initialization checks covered the generated code, both handwritten references
and runner at file scope. The baseline had 14 of 14 modeled memory functions
verified. The new output had 11 of 11. The references and runner had zero
modeled memory functions. These counts reflect the checker model, not a
proof of all possible inputs.

## Reproduce

Linux x86-64, AMD Ryzen 5 5600H, CPU 3, Clang 14.0.0, libstdc++, GNU binutils
and Valgrind 3.18.1. Timing uses `-O2 -DNDEBUG` without LTO, PIE or sanitizers.
Each driver needs its matching frontend alongside it. Omit `--baseline`
if only comparing the current compiler to native code. Choose a CPU in the
host affinity mask. Standalone LSan requires a host without ptrace restrictions.

```sh
python3 -B scripts/measure-text-cost.py --order-study --cpu 3 \
  --driver build/pomeranian/pomec --baseline build/before/pomec \
  --koichiro build/koichiro-v0.4.3/koichiro \
  --memory --lsan --heap --report build/text-order-memory.json
```

For an isolated timing repeat, wait for other builds and tests to finish,
omit `--memory --lsan --heap` and select a separate report path.
