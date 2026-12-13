# C++ scoped enum alias re-export verification

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_enum_alias_exports/pomeranian.json)
imports a scoped enum by its original name and through aliases declared by
C++ `using` and `typedef`. The aliases are re-exported through an inline
namespace and another namespace. All names resolve to `::engine::v1::State`
for enumerator access, static assertions, native fields and by-value calls.
The binding tests also exercise a type-only header and an explicit
enumerator selection through the re-exported typedef.

## Checker and toolchain

Verification used Koichiro commit `205b0804536fd9f7e577fe6e20af6be9c0a41361`,
tree `fdf2f0820f4917f86db003752e2c95d90facd5f5`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `ac47f6fc54537c899db5c96edb7c2beabd4d2d3d6d052a17f7c69f74f9632aec`.

The Linux x86-64 run used Go 1.26.10, Clang 14 and Valgrind 3.18.1. Koichiro
passed its positive control and reported zero Red findings across 246
frontend translation units and 872 reported function-name entries for
ownership, bounds and initialization. The generated fixture passed the gate
with six memory functions verified.

## Results

- The generated program matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_enum_alias_exports/reference.cpp)
  at `-O0` and `-O2`. Both printed `7`, `42` and `7` on separate lines.
- ASan, UBSan, standalone LSan and full Valgrind passed at both optimization
  levels. The standalone LSan control detected a 32-byte allocation leak
  outside the sandbox. Valgrind reported zero errors and zero bytes in use at
  exit for the generated program and both frontend subprocesses.
- `pomec check` rejected a pointer alias, a const-qualified alias and an
  unscoped enum alias selected as scoped enum types. The public CLI matrix
  also passed ten Koichiro Red rejection cases.
- Eighteen frontend test groups passed, including the earlier inline
  namespace, cross-header, forward declaration and aggregate cases.
  Binding discovery, source compilation, native build, targeted KIR checks,
  coverage-report tests and Go vet also passed.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumAliasExports' -count=1 -v
```
