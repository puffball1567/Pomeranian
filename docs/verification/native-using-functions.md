# C++ namespace function re-export verification

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_using_functions/pomeranian.json)
imports `advance` and `sum` from their public C++ namespace. The functions
are forwarded through a namespace alias, an inline namespace and a second
`using` declaration. Clang resolves the address of each public name to the
original declaration. The generated C++ uses `&::service::advance` and
`&::service::sum`. A same-named function in an unrelated namespace provides
a distinct declaration and result.

The fixture exercises a computed `noexcept`, a scoped enum argument and
result, scalar arguments, and an import alias in Pomeranian. The binding
tests also exercise explicit discovery of a single re-export and preserve
the existing explicit signature selection of a direct overload.

## Checker and toolchain

Verification used Koichiro commit `205b0804536fd9f7e577fe6e20af6be9c0a41361`,
tree `fdf2f0820f4917f86db003752e2c95d90facd5f5`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `182c14e0cdaa03fca6464f394a19e2e8877a3e42953a864f1db210b1b7569642`.

The Linux x86-64 run used Go 1.26.10, Clang 14 and Valgrind 3.18.1. Koichiro
passed its positive control and reported zero Red findings across 246
frontend translation units and 872 reported function-name entries for
ownership, bounds and initialization. The generated fixture passed with six
memory functions verified.

## Results

- The generated program matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_using_functions/reference.cpp)
  at `-O0` and `-O2`. Both printed `42`, `7` and `49` on separate lines.
  The generated program also matched when built with GCC 11.4 at `-O2`.
- ASan, UBSan, standalone LSan and full Valgrind passed at both optimization
  levels. The standalone LSan control detected a 32-byte allocation leak
  outside the sandbox. Valgrind reported zero errors and zero bytes in use
  at exit for the generated program, import scan and source-to-KIR pass.
- `pomec check` rejected overloads brought in together by `using`, a mixed
  direct and re-exported overload set, a throwing function, a borrowed
  parameter and an internal-linkage function.
- Both new frontend test groups passed in focused verification. The broader
  regression run passed all eighteen existing frontend groups.
- Binding discovery, source compilation, native build, targeted KIR checks,
  coverage-report tests and Go vet passed. The public CLI matrix passed ten
  Koichiro Red rejection cases.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAutomaticUsingFunctions' -count=1 -v
```
