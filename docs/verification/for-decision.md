# For condition declarations

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/for_decision/main.pome)
declares a scalar decision binding in the second clause of a `for` loop. It
tests the value seen by the update, initializer and update call counts, and the
cleanup of an iteration-local Box. Nested loops and switches exercise ordinary
and labeled `break` and `continue`, as well as `return`. Boolean and floating
conditions, including both signed zeros and NaNs, are included.

The [handwritten C++ reference](../../internal/cppfrontendtest/testdata/for_decision/reference.cpp)
uses C++ `for` declarations and consumes 768 input pairs. The reference runs
under Clang. On the verification host, GCC 11.4 at `-O0` diagnosed the condition
variable used in the update as possibly uninitialized, and at `-O2` it produced
different output from Clang for that spelling. The emitted C++ uses scoped
blocks and loops and is compared against the Clang reference under both Clang
and GCC.

## Checker and toolchain

Koichiro was built from commit `197d549d7e42098ebeb5349c57f3660f65d02d44`
and tree `ed79506c806fc9d9707b1159c51b93f61e808bcc` with Nim 2.2.10 in release
mode. It reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
The binary SHA-256 is
`af95b8268d41dba138645b07cc1928950267fbe82a71ff10c4ff73f18f69a710`.
The archived commit matches the previous verified checker source. The sibling
checkout's working changes to moved-from tracking and `@valid_after_move` were
outside this verification. The host used Linux x86-64, Go 1.26.10, Clang 14,
GCC 11.4 and Valgrind 3.18.1.

## Results

| Verification | Result |
| --- | --- |
| Frontend gate | 246 translation units and 876 reported function-name entries passed file-wide ownership, bounds and initialization checks with zero Red findings before native compilation. |
| C++ comparison | All 768 outputs matched with Clang at `-O0` and `-O2` and GCC at `-O2`. The frontend rejected all eight invalid declaration and scope cases. |
| ASan, UBSan and Valgrind | The generated program passed at `-O0` and `-O2`. Valgrind also reported zero errors and zero bytes live at exit when the frontend emitted KIR. The existing labeled-loop compiler memory cases passed under ASan/UBSan and Valgrind. |
| Standalone LSan | The generated program matched the reference and produced no leak report at `-O0` and `-O2` outside the sandbox. The positive control detected a 32-byte leak. Sandboxed LSan subtests hit the ptrace restriction and were skipped. |
| Public command and regression checks | `pomec check`, `emit` and `run` passed for the fixture, with eight verified memory functions, zero Red findings and output `7607`. Ten Red reports blocked publication through the CLI command matrix. The frontend also rejected absent, malformed and vouched reports. Existing conditional, loop, switch and freestanding labeled-loop regressions passed. |

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendForDecision' -count=1 -v -timeout=30m
```
