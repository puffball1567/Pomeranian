# Owner transfer and C++ import checks

The Linux x86-64 checks on 2026-12-20 used Clang 14 and the official Koichiro
0.4.4 binary from release commit `c7d83e383290f446916c45ff8b383e33d7d84fb3`.
Its SHA-256 was `8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.

The frontend gate passed its positive control and reported 254 translation
units, 108 memory functions, 26 verified and zero Red. Ownership, bounds and
initialization checks had file scope. Zero Red does not establish verification
of every function. The following runtime checks exercise specific paths.

| Test | Observation | Passing native modes |
| --- | --- | --- |
| [LazyOwnerTemporaries](../../internal/cppfrontendtest/lazy_owner_temporaries_bounded_test.go) | 1,550 inputs at each of 0, 1 and 2 pool slots. With one slot, a temporary borrowed on the left of `&&` keeps the slot until the full expression ends. The next statement can reuse it. | Clang O0/O2 with UBSan, ASan/UBSan, LSan, Valgrind |
| [OwnedValuesDifferential](../../internal/cppfrontendtest/owned_values_test.go) | 257 input values matched the scalar reference. Both exits of an early-return function transfer the same Box after evaluating the condition. | Clang O0/O2 and GCC O2 with UBSan, ASan/UBSan, Valgrind |
| [NativeStringArguments](../../internal/cppfrontendtest/native_string_arguments_test.go) | 512 string pairs, 12,800 compared values. The handwritten C++ client and the generated program agreed on overloads, preserved inputs and releases. | Clang O0/O2 and GCC O2 with UBSan, ASan/UBSan O0/O2, LSan, Valgrind O0/O2 |

The [allocation counter](../../internal/cppfrontendtest/native_allocation_counter_test.go)
interposes throwing and nonthrowing allocation in separate test programs.
Counter samples are volatile so the optimizer cannot move a measurement
across the operation being measured. The field argument and bounded snapshot
checks passed 128 cycles of 64 calls per compiler mode without an additional
allocation or release during the calls.

To repeat these checks, select the release binary as described in the
[setup guide](../getting-started.md) and run from the repository root.

```sh
go test -buildvcs=false -count=1 -timeout=3h ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(LazyOwnerTemporaries|OwnedValuesDifferential|NativeStringArguments|FieldArguments|BoundedSnapshots)$' -v
```
