# References and pointers to fixed array elements

The [source fixture](../../internal/cppfrontendtest/testdata/array_aliases/main.pome)
and [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/array_aliases/reference.cpp)
exercise local bindings, private function parameters, multidimensional
arrays, nested struct members and calls that update other arguments.
The two paths retain separate copies of the original cell. A read-only
view of an element observes the write through a pointer to the same element.

## Results

Linux x86_64, Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and
[Koichiro v0.4.4](koichiro-v0.4.4.md) were used. The static positive
control and frontend gate passed before native compilation. The generated
fixture passed file-wide ownership, bounds, initialization and reference
checks with 26 reported function-name entries and zero Red findings.
The fixture contributed zero functions to the memory-function metric.

- Both handwritten builds agreed for 64 integers from −32 to 31 crossed
  with 12 bit patterns. All eight generated profiles matched all 768 results.
- Clang UBSan at O0 and O2, GCC UBSan at O2, Clang ASan with UBSan at O0
  and O2, LSan at O2 and Valgrind Memcheck at O0 and O2 passed. LSan ran
  on a host supporting its runtime checks.
- In a separate Memcheck run the frontend emitted byte-identical KIR and
  reported 7,851 allocations, 7,851 frees, zero bytes at exit and zero errors.
- Fourteen invalid source cases produced diagnostics and no KIR. The
  missing-checker control blocked emission. [Direct KIR tests](../../kir/cpp_array_alias_test.go)
  cover mutability, temporary roots, variable indices, and bounds within
  nested storage paths.
- The [documented example](../cpp-local-aliases.md#fixed-array-elements)
  and the full fixture both printed `42` through the installed driver.

## Optimized instruction bytes

Follow the [probe procedure](struct-aliases.md#optimized-code-comparison)
with each compiler at `-std=c++20 -O2`. Check both input files with
Koichiro before compilation. To isolate individual updates, keep the
same function body and change only its final return expression in both
implementations. The first two rows use the corresponding variables from
the source fixture and the C++ reference.

| Returned value | Clang generated / handwritten | GCC generated / handwritten | Bytes identical within each compiler |
| --- | ---: | ---: | --- |
| `seen` after the shared pointer and reference call | 5 / 5 | 9 / 9 | Yes |
| `ptr[0].cells[1][0].count` after nested writes | 16 / 16 | 17 / 17 | Yes |
| Full weighted sum of intermediate and final values | 62 / 36 | 52 / 38 | No |

The full Clang probe contains extra arithmetic instructions. Both Clang
versions of the probe use only registers and have no remaining calls.
The difference persists with `-fwrapv` on both compilers. The measurements
cover instruction size only. They do not imply a particular runtime ratio.

## Reproduction

Select the [versioned checker](../getting-started.md#select-a-fixed-koichiro-release)
and run on a host with working LSan and Valgrind. Check the verbose output
for skipped modes.

```sh
go test -buildvcs=false ./kir -run '^TestCPPArrayAlias' -count=1 -v
go test -buildvcs=false ./internal/cppfrontendtest -count=1 -v -timeout=25m \
  -run '^TestCPPFrontend(ArrayElementAlias.*|LocalAliasGate|Koichiro)$'
```
