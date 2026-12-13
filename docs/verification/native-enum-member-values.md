# Scoped C++ enumerator verification

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_enum_members/pomeranian.json)
checks `Mode.Ready` through automatic header discovery, source aliasing,
KIR and native C++ emission. It covers default arguments, module constants,
switch arms, inline arrays, signed and unsigned underlying values and
compile-time comparisons of distinct names with the same native value.

## Checker and toolchain

Verification used Koichiro v0.4.1 release commit
`7e0fdca722a8ff8a976c5432095c6314f254df92`, tree
`98e726b07b22533930deb9c92a8f58c4520e92e1`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is
`70f7766f52d2f90fd90ff1882607d20c4219575d384fb51a7a9b430dc69a851a`.

The Linux x86-64 run used Go 1.26.10, Clang 14 and Valgrind 3.18.1.
Koichiro reported zero Red findings across 246 frontend translation units
and 872 reported function-name entries in its file-scope ownership, bounds
and initialization analysis. The generated fixture passed the gate with
six memory functions verified. The checker positive control also passed.

## Results

- The generated program matched the [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_enum_members/reference.cpp)
  at `-O0` and `-O2`. Both printed `5`, `5`, `42`, `-7`,
  `18446744073709551615` and `42` on separate lines.
- ASan, UBSan, standalone LSan and full Valgrind passed for the generated
  program at both optimization levels. The standalone LSan run outside the
  sandbox detected the 32-byte positive-control leak. Valgrind also reported
  zero errors and zero bytes in use at exit for both frontend subprocesses,
  the import scan and source-to-KIR translation.
- Six rejection cases passed, covering unknown members even in unused
  constants, different enum types, false static assertions, a macro that
  would rename an enumerator, and attempted frontend folding of native enum
  values. The KIR test also checks the nominal type and individual member name.
- Nine native frontend test groups passed, including existing automatic
  imports, computed `noexcept`, enum aggregates and enum module reuse. The
  public CLI verification matrix passed, including ten Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumMember' -count=1 -v
```
