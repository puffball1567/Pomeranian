# Automatic scoped enum import verification

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_enum_imports/pomeranian.json)
registers one C++ header and uses `import cpp { Mode } from "modes"`.
It exercises a C++ alias, an inline namespace, an enum-valued free function,
a source type re-export and enum members in an inline array and local union.

## Checker and toolchain

Verification used Koichiro v0.4.1 from release commit
`7e0fdca722a8ff8a976c5432095c6314f254df92`, tree
`98e726b07b22533930deb9c92a8f58c4520e92e1`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is
`7d293d55c7227c3cd6d428b416c8acbd49eee12fc70bf9b3ac5abdb6fa4a7c5d`.
The revision matches the [enum aggregate verification baseline](native-enum-aggregates.md).

On Linux x86-64 with Go 1.26.10 and Clang 14, Koichiro checked 246
frontend translation units and 871 reported function-name entries for
ownership, bounds and initialization. The gate reported zero Red findings.

## Results

- The generated program matched the [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_enum_imports/reference.cpp)
  at `-O0` and `-O2`. The five output lines cover an untouched input,
  a value-initialized enum array field, native layout, and the result of a
  by-value enum call assigned to a union member.
- The generated program passed ASan/UBSan, standalone LSan, and full
  Valgrind at both optimization levels. LSan detected the intentional
  32-byte positive-control leak when run outside the sandbox. Valgrind
  also reported zero errors and zero bytes in use at exit for the
  frontend's import scan and its source-to-KIR pass.
- The rejection tests cover unscoped enums, unsupported underlying types,
  different enum identities, duplicate aliases, local name collisions,
  and borrowed arguments that require an explicit binding.
- Eight frontend test groups passed, including existing scalar imports,
  computed `noexcept`, native aggregate layout, and enum module reuse.
  The Go checks and vet passed for binding discovery, source compilation,
  native build orchestration and the coverage report. The public command
  matrix passed, including ten paths that reject a Koichiro Red result.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAutomaticEnumImport' -count=1 -v
```
