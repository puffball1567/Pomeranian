# C++ namespace alias verification

The [project fixture](../../internal/cppfrontendtest/testdata/automatic_namespace_aliases/pomeranian.json)
registers the original namespace and two public aliases. The aliases reach
the same `engine::v1::control::Mode` even though another `control` namespace
defines a different `Mode`. The fixture uses a scoped enum by value, accesses
its enumerators and calls functions through both public spellings.

Binding discovery also checks an alias for an enclosing namespace, chained
aliases, inline namespace spellings, explicit overload selection and an
explicit enumerator selection. A same-named alias in an unrelated namespace
leaves the existing direct static-member lookup usable. Automatic lookup
rejects an overloaded name and a missing member.

## Checker and toolchain

Verification used Koichiro commit `205b0804536fd9f7e577fe6e20af6be9c0a41361`,
tree `fdf2f0820f4917f86db003752e2c95d90facd5f5`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `b65ddb4ed45050f7fd7431337f857470c1da9aeb3e00dec0cd71e989b9b95e03`.

The Linux x86-64 run used Go 1.26.10, Clang 14, GCC 11.4 and Valgrind 3.18.1.
Before frontend compilation, Koichiro reported zero Red findings across
246 frontend translation units and 872 reported function-name entries in
the ownership, bounds and initialization checks. The generated fixture
passed with six memory functions verified and zero Red findings.

## Results

- The generated program and the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_namespace_aliases/reference.cpp)
  both printed `42`, `7` and `49` on separate lines. The results matched
  with Clang at `-O0` and `-O2`, and GCC at `-O2`.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both optimization levels
  and both frontend subprocesses.
- The sandbox prevented standalone LSan from attaching. A separate run
  outside the sandbox passed at `-O0` and `-O2`. The positive control
  detected its intentional 32-byte leak.
- Fourteen frontend regression groups passed, along with the binding
  discovery, source compilation and native build packages, targeted KIR
  tests and coverage report tests. The CLI verification matrix passed
  ten Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAutomaticNamespaceAliases$' -count=1 -v
```
