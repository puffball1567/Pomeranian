# Scoped enum forward declaration verification

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_enum_forward/pomeranian.json)
imports `State` and `sample` from a forward-only header. A second header
redeclares the type, defines its enumerators and provides `advance` by value.
The program uses the shared definition through both imports, including
`State.Ready` in a module constant and a native static assertion. Both
original headers appear in the dependency report.

## Checker and toolchain

Verification used Koichiro commit `205b0804536fd9f7e577fe6e20af6be9c0a41361`,
tree `fdf2f0820f4917f86db003752e2c95d90facd5f5`. This merge has the same
source tree as the [previous verified development revision](native-enum-headers.md#checker-and-toolchain).
Pomeranian uses the C++ checker input path.

The checker was built in release mode with Nim 2.2.10 and checksums 0.2.2.
It reports `koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `a12ea469a402591377b4fd8fee4073d2aed967fa9cabf2d93655fc9a082f897d`.

The Linux x86-64 run used Go 1.26.10, Clang 14 and Valgrind 3.18.1.
Koichiro checked 246 frontend translation units and 872 reported function-name
entries for ownership, bounds and initialization before native compilation.
The positive control passed and the checker reported zero Red findings. The
generated program passed its gate with six memory functions verified.

## Results

- The generated program matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_enum_forward/reference.cpp)
  at `-O0` and `-O2`. Both printed `7`, `42` and `7` on separate lines.
- ASan, UBSan, standalone LSan and full Valgrind passed at both optimization
  levels. The standalone LSan control detected a 32-byte allocation leak
  outside the sandbox. Valgrind reported zero errors and zero bytes in use
  at exit for the generated program, the frontend import scan and the
  frontend source-to-KIR pass.
- The public CLI verification matrix passed, including ten Koichiro Red
  rejection cases.
- The CLI rejected four invalid source programs. They cover member access
  with only a forward declaration, an unrelated declaration with the same
  name, an empty competing definition and conflicting values from different
  include contexts. The binding tests also passed for function-only discovery
  of the defining header and the existing cross-header equality cases.
- Sixteen frontend test groups passed, including the new forward-declaration
  and rejection tests and the earlier enum import, aggregate and namespace
  cases. Binding discovery, source compilation, native build, targeted KIR
  checks, coverage-report tests and Go vet also passed.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumForward' -count=1 -v
```
