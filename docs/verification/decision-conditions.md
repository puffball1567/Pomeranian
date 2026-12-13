# Condition declarations

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/decision_conditions/main.pome)
uses scalar `if` and `while` decisions, a `switch` decision with an initializer,
and per-iteration Box storage. The [handwritten C++ fixture](../../internal/cppfrontendtest/testdata/decision_conditions/reference.cpp)
uses C++ condition declarations and `std::unique_ptr` for the corresponding
scope-bound storage. The differential suite compares branch results and the
number of initializer calls over 64 signed inputs and 12 floating-point bit
patterns. It exercises signed zero, subnormals, infinities, NaNs, skipped
else-if evaluation, switch fallthrough, and loop exits by false condition,
break, continue and return.

## Checker and toolchain

Koichiro was built from commit `197d549d7e42098ebeb5349c57f3660f65d02d44`
and tree `ed79506c806fc9d9707b1159c51b93f61e808bcc` with Nim 2.2.10 in release
mode. It reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
The binary SHA-256 is
`e782e71a645b821b43903d799ea12d84d22eeb80ba83db198a0582ed6be02dda`.
The host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4 and Valgrind 3.18.1.

This revision adds tracking for explicitly moved standard-library values. The
initial frontend check flagged locals constructed afresh in loop iterations
and repeated lambda calls. Offset paths and namespace alias views now build
directly in their destination containers, and signature tables exchange storage
with `swap`. The new loop lowering is covered by the same file-wide ownership,
bounds and initialization checks as the existing scope lowering.

## Results

| Verification | Result |
| --- | --- |
| Frontend gate before native compilation | 246 translation units, 874 reported function-name entries, file-wide ownership/bounds/initialization and zero Red findings. |
| `pomec check`, `emit` and `run` | Passed. The program reported eight verified memory functions, zero Red findings and output `3`. |
| Handwritten C++ comparison | All 768 results matched under Clang at `-O0` and `-O2` and GCC at `-O2`. Twelve invalid condition declarations were rejected. |
| ASan, UBSan and Valgrind | Passed for the generated program at `-O0` and `-O2`. Valgrind also reported zero errors and zero bytes in use at exit when the frontend emitted KIR. |
| Standalone LSan | All 768 results matched at both optimization levels outside the sandbox, with no leak report. The positive control detected a 32-byte leak. The sandboxed subtests encountered the ptrace restriction and were skipped. |
| Regression and command checks | Existing conditional, switch, loop, namespace-alias and offset tests passed. The CLI command matrix blocked ten Red results. Missing, malformed and vouched reports were rejected by the frontend gate. |

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendDecisionConditions' -count=1 -v -timeout=30m
```
