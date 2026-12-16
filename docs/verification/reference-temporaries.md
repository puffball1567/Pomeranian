# Local reference lifetime verification

The [local reference rules](../cpp-local-aliases.md#local-lifetime-extension)
allow selected value expressions to initialize a local reference. Two
programs cover different lifetime rules.

- [Value results](../../internal/cppfrontendtest/testdata/reference_temporaries/main.pome)
  and [handwritten C++20](../../internal/cppfrontendtest/testdata/reference_temporaries/reference.cpp)
  bind scalars of different widths, booleans, structs and fixed arrays.
  A later write changes the original variable. A reference to the earlier
  arithmetic result retains its value. Other paths mutate a temporary
  through a pointer and return an array by value.
- [Members of returned structs](../../internal/cppfrontendtest/testdata/temporary_members/main.pome)
  and [handwritten C++20](../../internal/cppfrontendtest/testdata/temporary_members/reference.cpp)
  select a nested field, a struct in an inline array, a scalar in a matrix,
  individual rows and a whole matrix. The result includes the number of
  factory calls. Changing the index after binding must leave the original
  selection intact.

The generated code keeps the complete struct in the declaring block before
a checked projection. Extending the lifetime of a reference returned from
a helper would leave its temporary receiver unprotected. A local reference
to an element of a temporary `std::array` is rejected for the same reason.

## Static checks

The test host used Linux x86_64, Go 1.26.10, Clang 14.0.0, GCC 11.4.0
and Valgrind 3.18.1. The [Koichiro v0.4.4 executable](koichiro-v0.4.4.md)
was built from `c7d83e383290f446916c45ff8b383e33d7d84fb3`.
Its SHA-256 was `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The comparison checkout at `720c49b6be520c99b484e0e1761caaab55c7880a`
had the same committed tree. Uncommitted changes to coverage reporting
were excluded.

Before native compilation the positive control passed. Koichiro checked
ownership, bounds and initialization in all 252 frontend translation units.
It reported 912 function-name entries, 105 memory functions, 26 verified
and zero Red findings. The four C++ probes also enabled reference checking.
The generated probes each had 26 function-name entries. The handwritten
probes had five and three, respectively. These probes had no findings,
unsafe vouches or modeled memory functions. The counts describe checker
scope and do not establish a proof for arbitrary C++.

## Tests and inputs

The focused regression passed 51 top-level KIR tests and 34 top-level
frontend tests with no skips. These counts include related pointer, array
and parameter regressions. Subtests are excluded from the totals.

The [source tests](../../internal/cppfrontendtest/reference_temporaries_test.go)
combine signed inputs from −32 through 31 with the smallest six and largest
six unsigned 64-bit values. Each set of six selects all combinations of
row and column in the two-by-three matrix. Each program has 768 input
pairs. The handwritten Clang and GCC results must agree before comparison
with the generated programs. Both programs passed all eight configurations
without sanitizer or Memcheck diagnostics.

| Tool | Optimization levels |
| --- | --- |
| Clang with UBSan | O0, O2 |
| GCC with UBSan | O2 |
| Clang with ASan and UBSan | O0, O2 |
| Clang with standalone LSan | O2 |
| Valgrind Memcheck on Clang builds | O0, O2 |

The [gate tests](../../internal/cppfrontendtest/local_aliases_test.go)
also verified that each fixture fails to produce C++ when Koichiro is
missing. With the pinned executable both outputs requested reference checks.

The 19 negative source cases cover type and storage mismatches, mutability,
pointer creation, inappropriate `move`, bounds and scope. The
[KIR tests](../../kir/cpp_alias_temporary_test.go) also check the order and
multiplicity of factory and index evaluation, input immutability and
rejection of malformed projections before serialization or C++ emission.

An additional sweep expanded the two unsigned ranges to 64 values each.
For each fixture both programs agreed with an independent calculation of
the writes and return value on all 8,192 pairs. This sweep includes the
automated inputs. Clang ran at O1 with ASan and UBSan, stack use after
scope checks and `-fsanitize-address-use-after-return=always`. GCC ran at
O2 with UBSan. All accesses used valid indices. Both programs and the
documentation example returned 42 via `pomec run`.

## Frontend Memcheck

| Source | Allocations | Frees | Live bytes at exit | Errors |
| --- | ---: | ---: | ---: | ---: |
| Value results | 6,091 | 6,091 | 0 | 0 |
| Members | 6,333 | 6,333 | 0 | 0 |

KIR was byte-identical with and without Memcheck. The CMake and Ninja
build at O0 produced the same KIR as the O1 verification build.

A separate six-iteration check bound a local reference using
`Build(calls).row[Next(calls)]`. Both functions incremented a shared counter
starting at zero. The factory returned two adjacent values starting at the
new count. The index function returned the new count modulo two. The final
counter was 12 and the selected values summed to 36, consistent with one
construction followed by one index evaluation in each iteration.

See the [follow-up measurements](native-array-fields.md#optimized-comparisons) for the revised array access and member update code.

## Optimized C++ comparison

Each C-linkage probe called a private `noexcept` evaluation function.
Measurements used C++20 at O2, separate objects and no link-time
optimization. Sizes use `nm -S` and `objdump`. For the GCC member case
both probes jumped to a separate evaluation function. Its size is included
along with the nine-byte jump stub.

| Program | Compiler | Handwritten bytes | Generated bytes | Paired time ratio, handwritten linked first | Paired time ratio, generated linked first |
| --- | --- | ---: | ---: | ---: | ---: |
| Value results | Clang | 107 | 107 | 0.970 | 0.902 |
| Value results | GCC | 151 | 154 | 1.066 | 0.973 |
| Members | Clang | 235 | 238 | 1.054 | 1.064 |
| Members | GCC | 350 | 491 | 1.565 | 1.494 |

A single-CPU driver alternated the order within each pair of 1.5 million
calls per implementation. Each batch started with unsigned state 17 and
updated it with `state * 6364136223846793005 + 1` modulo 2 to the power
of 64. The high six bits minus 32 and the full state supplied the inputs.
Checksums agreed in every batch. The table shows the median of generated
time divided by handwritten time for twelve pairs after four warm-up pairs.
Ratios above one indicate longer generated runtimes.

GCC retained extra stores to unused fields of the returned objects in the
member case. Its dead store elimination dump and final instructions show
this difference. Enabling `-fwrapv` for the handwritten member probe still
gave ratios of 1.461 and 1.555 in the two link orders. The measurements
include the driver, arithmetic and indexing. They do not isolate the cost
of lifetime extension or predict throughput on other compilers and hosts.
