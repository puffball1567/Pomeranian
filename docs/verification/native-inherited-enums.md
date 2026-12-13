# Inherited C++ scoped enums

The [project fixture](../../internal/cppfrontendtest/testdata/native_inherited_enums/pomeranian.json)
imports the same scoped enum through its declaring class and through
a public derived class alias. A class `using` declaration selects a
particular base when a sibling base declares another enum with the same
name. The fixture passes the enum through functions whose C++ signatures
use derived spellings, imports a reviewed enumerator, and combines both
source spellings in a switch.

Discovery tests also cover inherited typedefs, repeated nonvirtual
bases, a competing declaration, private inheritance and hiding by a
non-type member. The declaring enum must remain public. Clang checks
the visible type name and the importer retains the declaring type's
identity for generated C++.

## Checker and toolchain

Verification used Koichiro revision `7275088b34168dce4edc77d6437f7b4f39140b64`
and tree `a9272e256b26cc6b6c4fdaa2d1497e82e01f65e5`. The archived source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The executable
reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `6c87f5b8937308d6546ab26bf1c075406736b9bb2dcd735f6c811376be4561b1`.
Verification used the archived revision throughout. Working-tree edits
in the sibling checker checkout were outside this run.

The verification host used Linux x86-64, Go 1.26.10, Clang 14,
GCC 11.4 and Valgrind 3.18.1. Koichiro reported zero Red findings across
246 frontend translation units and 872 function-name entries before
frontend compilation. Project `check` reported six verified memory
functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project selections and
  an equivalent standalone function and enumerator catalog emitted
  byte-identical C++. The generated program and the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_inherited_enums/reference.cpp)
  printed `3`, `513`, `2049` and `513` on separate lines with Clang at
  `-O0` and `-O2` and GCC at `-O2`.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds and
  both frontend subprocesses that emitted KIR. Standalone LSan passed at
  both optimization levels outside the sandbox and detected the
  intentional 32-byte leak in the positive control.
- A checker report containing a vouch and a checker returning an empty
  report both blocked C++ emission and preserved the existing output.
- Nine selected frontend regression groups passed. The public command
  matrix checked ten Koichiro Red rejections. Binding discovery, source
  compiler, project configuration, binding CLI, checker gate, native
  build, public CLI and generated coverage report checks passed.
  Go vet passed for binding discovery, source compilation and the
  coverage tool.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeInheritedEnums$' -count=1 -v
```
