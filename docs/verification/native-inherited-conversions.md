# Inherited C++ scalar conversions

The [project fixture](../../internal/cppfrontendtest/testdata/native_inherited_conversions/pomeranian.json)
imports scalar conversion operators on a derived owner. It selects both
`uint64` receiver overloads from one base, including a typedef inside an
inline namespace. It also calls a consuming `uint16` conversion, a
protected `bool` conversion made public by two `using` declarations,
and a signed integer conversion through a second base. The fixture
counts live resources and releases before and after consumption.

Discovery tests cover conversion hiding by target, external class and
namespace aliases, a shared virtual base, ambiguous distinct bases,
repeated nonvirtual bases, nonpublic paths, and deleted or throwing
conversions.

## Checker and toolchain

Verification used the clean Koichiro revision
`3c9fbba68221ff82bfe321595d0d7f7bc6242f32`
and tree `f9364312fdbf3d8ee2314527d98a4e9e0fd76ed0`, matching the previous
verified revision. The archived source was compiled with Nim 2.2.10,
checksums 0.2.2 and `-d:release`. The executable reports
`koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `47e29cedc1546e3ca129e6ffc7500c5e7c1b5b55eccee12018d8e06926a981d2`.

The verification host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4
and Valgrind 3.18.1. Koichiro completed the positive controls and reported
zero Red findings across 246 frontend translation units and 872
function-name entries before frontend compilation. Project `check`
reported six verified memory functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project selections and the
  equivalent standalone catalog emitted byte-identical C++.
  The [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_inherited_conversions/reference.cpp)
  and the generated executable produced `20`, `25`, `25`, `true`,
  `-13`, `1`, `32`, `0` and `1` on separate lines with Clang at
  `-O0` and `-O2` and GCC at `-O2`. The live count drops from one
  to zero across the consuming conversion, with one release.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both builds and both
  frontend subprocesses used for KIR emission. Standalone LSan passed
  at both optimization levels outside the sandbox and detected the
  intentional 32-byte leak in the positive control.
- Project `check` rejected mutation through a read-only owner and
  observation after consuming it. A checker report containing a vouch
  and a checker returning an empty report both blocked C++ emission
  and preserved the existing output.
- Nine selected frontend regression groups passed. The public command
  matrix passed with ten Koichiro Red rejections. Targeted binding and
  KIR tests, source compiler, project configuration, binding CLI,
  checker gate, native build, public CLI and coverage tests passed.
  Go vet passed for binding discovery, source compilation and the
  coverage tool.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeInheritedConversions$' -count=1 -v
```
