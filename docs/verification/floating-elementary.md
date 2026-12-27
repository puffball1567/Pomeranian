# Elementary floating-point verification

The [Pomeranian test](../../internal/cppfrontendtest/floating_elementary_test.go)
compares 21 unary functions against typed `<cmath>` calls in a
[handwritten C++ reference](../../internal/cppfrontendtest/testdata/floating_elementary_reference.cpp).
Each of 18 inputs is tested at both floating widths as a folded module
constant and a runtime call. The 72 output rows contain 1,512 results per
native mode. The comparison uses exact binary representations for non-NaN
values and classification for NaNs. It covers signed zero, subnormal inputs,
negative domains, poles, overflow and infinities. The runtime driver reads
operand bits from standard input, and the KIR contains math operations only
for the runtime calls.

| Native mode | Results |
| --- | --- |
| Clang O0 and O2 with UBSan | Both matched the reference. |
| GCC O2 with UBSan | Matched the reference. |
| Clang ASan and UBSan | Matched with no sanitizer findings. |
| Standalone Clang LSan | Matched with no leaks. A positive control detected a 32-byte leak. |
| Valgrind Memcheck with full leak checking | Matched with no reported memory errors or leaks. |

Six invalid calls were rejected. A same-name user function retained priority
over the builtin at runtime.

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1,
and Go 1.23.5 for the test runner. The frontend gate and native fixture checks
used official Koichiro v0.6.0 at revision `d352c22bc9d5500e44f5f4ff8036988d6b33297d`
with SHA-256 `c3cae4429b2ad6666c7594d640ce21d8eaa61c836cdec5769263bdfab715bdc8`.
The frontend preflight passed the positive control and reported no Red
findings across 256 translation units.

```sh
export KIR_KOICHIRO="<path-to-koichiro>"
go test -buildvcs=false -count=1 -v -timeout=22m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFloatingElementary(Functions|RejectionsAndShadowing)$'
```

Module folding uses the frontend host math library. A different target
math library can return different result bits for approximated functions.
The native comparison covers the host floating-point environment.
