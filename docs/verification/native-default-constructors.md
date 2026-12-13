# Native C++ default constructors

The [project fixture](../../internal/cppfrontendtest/testdata/native_default_constructors/pomeranian.json)
selects zero-argument construction for an ordinary scalar aggregate, a
derived class with an inherited parameterized constructor, and a class
with an explicitly defaulted constructor. The latter two each own a
separate native allocation. The fixture observes the initialized values,
the live count inside the function, and both releases after scope exit.

Discovery checks cover a materialized implicit declaration, a public
class alias, inaccessible constructors and classes, a throwing member,
a deleted or inaccessible base or member, and an uninitialized
reference member. The full-arity rule for parameterized constructors
continues to apply, even if a C++ declaration provides defaults.

## Checker and toolchain

Verification used the clean Koichiro revision
`3c9fbba68221ff82bfe321595d0d7f7bc6242f32`
and tree `f9364312fdbf3d8ee2314527d98a4e9e0fd76ed0`, matching the previous
verified revision. The archived source was compiled with Nim 2.2.10,
checksums 0.2.2 and `-d:release`. The executable reports
`koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `75c4f540b1299deb56f3c92f498cbbfa719e04be981c0db0ad36b10007157f49`.

The verification host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4
and Valgrind 3.18.1. Koichiro completed the positive controls and
reported zero Red findings across 246 frontend translation units and
872 function-name entries before frontend compilation. Project `check`
reported six verified memory functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project selections and
  the standalone catalog produced byte-identical C++.
  The generated executable and
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_default_constructors/reference.cpp)
  both printed `0`, `13`, `11`, `2`, `0` and `2` on separate lines
  with Clang at `-O0` and `-O2` and GCC at `-O2`. The first three
  values are the initialized members. The last three show two live
  resources, zero live resources after scope exit, and two releases.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and for both frontend subprocesses used for KIR emission.
  Standalone LSan passed at both optimization levels outside the sandbox
  and detected the intentional 32-byte leak in the positive control.
- AST-only discovery rejected constructors with unverified defaulted
  exception specifications. A checker report containing a vouch and
  a checker that returned an empty report both blocked C++ emission
  and preserved the existing output.
- Seven selected frontend regression groups and the public command
  matrix with ten Koichiro Red rejections passed. Targeted binding and
  KIR tests, source compiler, project configuration, binding CLI,
  checker gate, native build, public CLI and coverage tests passed.
  Go vet passed for binding discovery, source compilation and the
  coverage tool.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeDefaultConstructors$' -count=1 -v
```
