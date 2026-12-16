# Index arithmetic for temporary member references

The [earlier measurements](native-array-fields.md#optimized-comparisons)
found that Clang scheduled the column calculation differently for a
[temporary member selection](../../internal/cppfrontendtest/testdata/temporary_members/main.pome)
and the [handwritten C++ comparison](../../internal/cppfrontendtest/testdata/temporary_members/reference.cpp).
The Pomeranian expression remains inline.

```ts
let slot: CppRRef<int64_t> = Make(calls, x).grid[i][bits % 3];
```

The [C++ emitter](../../kir/cpp_alias_indices.go) looks at the first
consecutive group of local references to members of returned or constructed
structs in the initial declarations of a function. It can compute a quotient
or remainder before materializing those objects when the dividend is a
private unsigned scalar and the constant divisor fits the operand width
and is nonzero. It treats possible exposure through references, calls and
other storage operations conservatively. It preserves the original KIR,
the order of factory calls, the lifetime of each complete object and the
point at which each bound is checked.

## Evaluation order

The [order test](../../internal/cppfrontendtest/testdata/temporary_index_order/main.pome)
selects three values. The first uses a by-value input. The second factory
takes a mutable reference to a cursor and advances it. Both the second
and third selections must see that new cursor. With zero inputs, the
expected values are 0, 7 and 7, giving a weighted sum of 56. The
[handwritten C++](../../internal/cppfrontendtest/testdata/temporary_index_order/reference.cpp)
sequences the update and the subsequent read in separate statements.

[KIR tests](../../kir/cpp_alias_indices_test.go) cover independent
expressions, two dimensions, nested fields, storage aliases, calls
that may update the cursor, a sibling index with side effects, name
collisions and divisors that would become zero after conversion.
Potentially trapping examples are checked only during code generation.

## Verification environment

The Linux x86_64 runs used Go 1.26.10, Ubuntu Clang 14.0.0, GCC 11.4.0
and Valgrind 3.18.1. The [Koichiro 0.4.4 executable](koichiro-v0.4.4.md)
was built from `c7d83e383290f446916c45ff8b383e33d7d84fb3` with SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The comparison checkout at `720c49b6be520c99b484e0e1761caaab55c7880a`
had the same committed tree. The per-axis reporting changes subsequently
committed at `54e4a134d3649c9085627cf2dab3eb0fce40be8d` were reviewed
and excluded from the release binary.

Before the frontend build, Koichiro's positive control passed. The checker
reported ownership, bounds and initialization enabled across 252 translation
units and 912 function-name entries, 105 memory functions, 26 verified and
zero Red findings. Each comparison probe additionally enabled reference
checks. The frontend ran under Memcheck with full leak checking and produced
byte-identical KIR with and without instrumentation.

| Program | Allocations | Frees | Memcheck errors |
| --- | ---: | ---: | ---: |
| Temporary members | 6,333 | 6,333 | 0 |
| Index order | 2,949 | 2,949 | 0 |

The focused regression run passed 57 top-level KIR tests and 21 top-level
frontend tests without skips. Twelve programs each matched the handwritten
C++ results on 768 inputs. Both temporary member cases passed Clang UBSan
at O0 and O2, GCC UBSan at O2, Clang ASan with UBSan at O0 and O2,
standalone LSan at O2 and Valgrind Memcheck at O0 and O2. The frontend
was built in separate translation units after the checker passed and
reused through the test suite's fingerprinted snapshot.

Both programs matched independent calculations on 8,192 input pairs per
program for the handwritten, original and revised implementations. Each
signed value from −32 through 31 was paired with the 64 smallest and 64
largest unsigned 64-bit values. The sweep used Clang O1 with ASan, UBSan,
stack use after scope and stack use after return checks, and GCC O2 with
UBSan. At O2, `pomec run` with Clang returned 42 for the member program
and 56 for the order program.

## Clang output

For the member probe, Clang 14 at O2 emitted 235 bytes, down from 238.
The revised probe and handwritten implementation used the same instructions
in a slightly different order. LLVM MCA 14 on the znver3 model counted 43
instructions excluding the return for both and 44 before the change. All
three had an estimated block throughput of 10.5 cycles. The model does
not establish a runtime speedup. GCC 11 emitted 348 bytes including the
private function and probe, up from 343. The handwritten GCC probe and
private function occupied 350 bytes.

## Paired timing

To repeat a comparison on Linux, use a checked frontend and driver from
the same build. The [measurement tool](../../scripts/measure-temporary-members.py)
requires Python 3, GNU nm and objcopy, the C++ compiler and Koichiro.
It runs Koichiro on the timing driver and each probe before compilation.

```sh
python3 scripts/measure-temporary-members.py \
  --driver /path/to/pomec --frontend /path/to/pomeranian-frontend \
  --koichiro /path/to/koichiro --cxx clang++
```

Add `--previous-driver /path/to/older/pomec` for a direct comparison of
two compatible emitters using the same frontend. Select an allowed
logical CPU with `--cpu N`. Switch to `--cxx g++` to measure GCC.
The JSON output lists each configuration separately. A checksum mismatch
stops the run. Timing ratios have no pass or fail threshold.

The [paired comparison procedure](reference-temporaries.md#optimized-c-comparison)
used C++20 at O2 with separate objects, no link-time optimization and
1.5 million inputs per batch. Every pair produced equal checksums. Four
warm-up pairs preceded twelve measured pairs with alternating execution
order. Each run used both link orders and both driver argument assignments.
The member probe was measured four times, twice each on logical CPUs 10
and 11. The table reports the median of the sixteen per-configuration
median ratios for each comparison, with the range in parentheses. Times
are measured in separate pairwise comparisons. A ratio below 1 indicates
less time spent by the numerator.

| Compiler | Comparison | Elapsed time | Process CPU time |
| --- | --- | ---: | ---: |
| Clang | Previous / handwritten | 1.003 (0.901–1.156) | 1.005 (0.903–1.156) |
| Clang | Revised / handwritten | 1.012 (0.943–1.117) | 0.996 (0.936–1.072) |
| Clang | Revised / previous | 0.984 (0.940–1.063) | 0.986 (0.939–1.040) |
| GCC | Previous / handwritten | 0.970 (0.888–1.035) | 0.970 (0.925–1.007) |
| GCC | Revised / handwritten | 1.020 (0.964–1.078) | 1.019 (0.983–1.095) |
| GCC | Revised / previous | 1.067 (0.875–1.096) | 1.061 (0.997–1.081) |

The earlier 1.130 Clang ratio did not reproduce for the previous output
on this loaded host. The current direct comparison slightly favored the
revised Clang output, with overlapping timings. GCC showed a regression
in the direct comparison. Four additional placements of the independent
calculation, from immediately before the row calculation through immediately
after materializing the indexed receiver, produced the same revised GCC
instructions. A speedup across hosts or compilers is unproven.
