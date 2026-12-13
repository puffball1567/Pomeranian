# C++ scoped enum re-export verification

The [fixture project](../../internal/cppfrontendtest/testdata/automatic_enum_using/pomeranian.json)
imports a scoped enum through a chain of namespace `using` declarations and
from its original namespace. The chain crosses a namespace alias and an inline
namespace. A different enum with the same short name appears in the same
header. Both source imports use the same header and resolve to
`::model::v1::Mode`, including in `Mode.Ready`, `staticAssert` and calls to
`service::next`. An explicit enumerator selection through the re-export resolves
to `model::v1::Mode::Ready`.

## Checker and toolchain

Verification used Koichiro v0.4.1 release commit
`7e0fdca722a8ff8a976c5432095c6314f254df92`, tree
`98e726b07b22533930deb9c92a8f58c4520e92e1`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is
`b198c2dffdd17e6af32a1d7ec408d06bde48090e79b0cad54ddf39148c7dd0c7`.

The Linux x86-64 run used Go 1.26.10, Clang 14 and Valgrind 3.18.1.
Before native compilation, Koichiro passed its positive control and
reported zero Red findings across 246 frontend translation units covering
872 reported function-name entries for ownership, bounds and initialization.
The generated fixture passed the gate with six memory functions verified.

## Results

- The generated program matched the [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_enum_using/reference.cpp)
  at `-O0` and `-O2`. Both printed `42`, `42` and `5` on separate lines.
- The generated program passed ASan, UBSan, standalone LSan and full Valgrind
  at both optimization levels. The LSan positive control found the intentional
  32-byte allocation leak outside the sandbox. Valgrind reported zero errors
  and zero bytes in use at exit for both frontend subprocesses, the import scan
  and the source-to-KIR pass.
- The new rejection tests cover unscoped enums reached through a `using`
  declaration and unknown members on a re-exported type. Twelve frontend test
  groups passed, including existing enum imports, aggregate use, inline
  namespaces and computed `noexcept`.
- The binding discovery suite, source compiler and native build tests,
  targeted KIR tests and coverage report tests passed. The public CLI
  verification matrix also passed, including ten Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumUsing' -count=1 -v
```
