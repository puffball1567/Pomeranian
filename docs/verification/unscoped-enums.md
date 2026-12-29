# Fixed-base unscoped C++ enums

## Test scope

The [Pomeranian program](../../internal/cppfrontendtest/testdata/unscoped_enums/main.pome)
and [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/unscoped_enums/reference.cpp)
use a signed byte state, an unsigned 16-bit port and an unsigned 64-bit value.
A second header re-exports the state under another name. The checks exercise
the actual declarations, including the native function signatures.

| Observation | Expected output |
| --- | --- |
| Local initialization and reassignment | -128, 42 |
| Integer parameter and return | -128, 42 |
| Explicit numeric conversions | 65535, -128 |
| Exact enum, underlying type, promoted type overloads | 10, 20, 30 |
| Switch and condition results | 255 |

The last result combines eight distinct bits. They check a negative member,
zero, a positive member, an unnamed value, a nonzero condition, the maximum
16-bit and 64-bit words, and an integer subject with an enum label. Cases
128 and -1 check that small subjects promote before comparison. The reference
uses unary plus to make the promotion explicit for out-of-range labels.

KIR round trips retain the scope distinction for all eight signed and
unsigned integer bases. Discovery tests cover type aliases, namespace
re-exports, cross-header identity and rejection of inferred bases. These
checks do not cover arbitrary arithmetic on enum operands or public enum ABI.

## Results on 2026-12-20

All ten output lines matched on Clang at `-O0` and `-O2` and on GCC at
`-O2`. The two clients passed UBSan, ASan and Valgrind Memcheck. A separate
`pomec emit -executable` run produced the same output. Valgrind on that
binary counted two allocations, two frees, zero bytes in use at exit and
zero errors. Koichiro reported zero Red findings, nine verified memory
functions out of ten and `basic_string` on the trusted frontier for the emitted
code. It reported no modeled memory functions for the reference.

The focused run passed 18 header discovery, 43 KIR and 23 frontend top-level
tests, including six new source rejection cases. The coverage report suite
also passed. The sandbox's ptrace restrictions prevented 13 standalone
LSan subtests from running. The two new clients were built with
`-O2 -fsanitize=leak -fno-pie -no-pie` and run separately outside ptrace.
Both exited successfully with matching output and no leak report. The eleven
older LSan subtests were not repeated outside the sandbox.

## Verification environment

Linux x86-64, Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1, Go 1.26.10.
The selected checker was Koichiro v0.4.4 at
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, SHA-256
`8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.
The separate development revision `7525e57f4bd5cd3222f7d17496fe2561d679b009`
was reviewed for changes to reports, annotations and native analysis.
The results here apply to the release checker.

Koichiro ran before frontend compilation. Its positive control passed.
File-wide ownership, bounds and initialization checks covered 254 translation
units. Of 109 reported memory functions, 26 were marked verified and none
were Red. The initial check detected a move from a borrowed expression.
The conversion now allocates the enclosing expression before swapping the
original into it. The final gate passed without suppressing that finding.

## Reproduction

Set `KIR_KOICHIRO` to the verified checker and run from the repository root.

```sh
go test -buildvcs=false -count=1 ./internal/cppbindings -run 'Enum'
go test -buildvcs=false -count=1 ./kir -run 'Enum|Switch|ValueComparab'
go test -buildvcs=false -count=1 -timeout=45m ./internal/cppfrontendtest -run '^TestCPPFrontendUnscopedEnum'
```
