# Passing members of returned structs by reference

The [source rules](../cpp-local-aliases.md#members-of-returned-structs-as-arguments)
and [KIR representation](../kir.md) cover a private call that borrows a
subobject of a native struct returned by value. The complete receiver must
survive evaluation of the remaining arguments and the receiving call.

## Comparison cases

- [Fields and elements](../../internal/cppfrontendtest/testdata/temporary_arguments/main.pome)
  and [handwritten C++20](../../internal/cppfrontendtest/testdata/temporary_arguments/reference.cpp)
  cover a scalar field inside a nested struct, a field selected by a runtime
  index, simultaneous mutable and read-only struct references, and a nested
  call as a later argument. The result includes the factory invocation count.
- [Inline arrays](../../internal/cppfrontendtest/testdata/temporary_array_arguments/main.pome)
  and [handwritten C++20](../../internal/cppfrontendtest/testdata/temporary_array_arguments/reference.cpp)
  combine rows from two independent temporary matrices, a constant row
  selection and a whole matrix passed by rvalue reference. A later argument
  changes the index after the first selection. The callee also forwards a
  named row using `move`.

The handwritten functions sequence operations on shared counters and indices
in separate statements to make the order independent of compiler choices.
All runtime selections are in range. The programs and the documentation
example each returned 42 through `pomec run`. A separate call to a
`void` function passed an existing accumulator and
`Make(calls).lines[i].values[j]`. The updated accumulator and factory
count summed to 42.

The [frontend tests](../../internal/cppfrontendtest/temporary_arguments_test.go)
use the 64 signed inputs from −32 through 31 and the six smallest and six
largest unsigned 64-bit values. This gives 768 input pairs per program
and covers every combination of row and column at both ends of the unsigned
range. The 17 diagnostic cases include addresses of temporaries, invalid
`move`, mutable lvalue references, wrong type or rank, incompatible array
representations and out-of-range constants.

The [KIR tests](../../kir/cpp_alias_call_temporary_test.go) verify argument
modes, serialization, preservation of the input module, rejection of
malformed paths and the order of receiver, index and sibling evaluation.
An additional [struct literal test](../../kir/cpp_struct_alias_test.go)
accepts a read-only field argument and rejects a mutable lvalue binding.

## Checker and environment

Linux x86_64, Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind 3.18.1.
The [Koichiro 0.4.4 executable](koichiro-v0.4.4.md) was built from
`c7d83e383290f446916c45ff8b383e33d7d84fb3` and reported Ubuntu Clang 14.0.0.
Its SHA-256 was `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The comparison checkout at `720c49b6be520c99b484e0e1761caaab55c7880a`
had the same committed tree. Local changes to per-check coverage reporting
were excluded.

Before native compilation the positive control passed and Koichiro enabled
ownership, bounds and initialization checks across 252 frontend translation
units. It reported 912 function-name entries, 105 memory functions,
26 verified and zero Red findings. The generated and handwritten probes
also enabled reference checks. Each generated probe reported 29 function-name
entries and each handwritten probe reported seven. The four probes had
zero findings, unsafe vouches and modeled memory functions. These counts
describe the scope of the analysis.

## Regression results

The focused suite passed 54 top-level KIR tests and 28 top-level frontend
tests without skips. Fifteen fixture comparisons matched handwritten C++.
Both new fixtures passed all eight configurations below. The
[gate tests](../../internal/cppfrontendtest/local_aliases_test.go) also
confirmed that omitting Koichiro blocks C++ generation for both programs.

| Profile | Optimization |
| --- | --- |
| Clang with UBSan | O0, O2 |
| GCC with UBSan | O2 |
| Clang with ASan and UBSan | O0, O2 |
| Clang with standalone LSan | O2 |
| Valgrind Memcheck on Clang builds | O0, O2 |

## Additional checks

Each signed input was also combined with the smallest and largest 64
unsigned values. Both implementations matched an independent calculation
on all 8,192 pairs per program under Clang O1 with ASan and UBSan and
GCC O2 with UBSan. Clang enabled stack use after scope checks and
`-fsanitize-address-use-after-return=always`. This sweep includes the
automated inputs. The calculation used the original row index for the
first argument and its complement for the second row, with successive
factory counts substituted directly into each field.

Frontend Memcheck used full leak checking for all leak kinds. Both runs
produced byte-identical KIR with and without instrumentation.

| Program | Allocations | Frees | Live bytes at exit | Errors |
| --- | ---: | ---: | ---: | ---: |
| Fields and elements | 6,863 | 6,863 | 0 | 0 |
| Inline arrays | 5,880 | 5,880 | 0 | 0 |

See the [follow-up measurements](native-array-fields.md#optimized-comparisons) for the revised array access and member update code.

## Optimized probes

The [paired comparison procedure](reference-temporaries.md#optimized-c-comparison)
used separate C++20 objects at O2 without link-time optimization. The driver
alternated call order, discarded four warm-up pairs and compared checksums
for all batches of 1.5 million calls. Both implementations inlined the
evaluation into the probe. Sizes refer to that symbol only. Each ratio is
the median of generated time divided by handwritten time across twelve
pairs in the indicated link order.

| Program | Compiler | Handwritten bytes | Generated bytes | Handwritten linked first | Generated linked first |
| --- | --- | ---: | ---: | ---: | ---: |
| Fields and elements | Clang | 114 | 114 | 1.038 | 0.953 |
| Fields and elements | GCC | 171 | 176 | 1.124 | 1.122 |
| Inline arrays | Clang | 273 | 261 | 0.888 | 0.864 |
| Inline arrays | GCC | 361 | 324 | 0.912 | 0.886 |

The GCC field case took about 12% longer in both link orders. For the
Clang field case the difference changed direction with link order. The
inline array case took less time in both orders on this host. The ratios
include arithmetic, driver work and checked indexing. They apply only
to the measured workloads.
