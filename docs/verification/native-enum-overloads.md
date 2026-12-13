# Re-exported C++ enum overloads

The [project fixture](../../internal/cppfrontendtest/testdata/native_enum_overloads/pomeranian.json)
imports a C++ overload set through a namespace alias and a namespace
`using` declaration. The header defines enum value, enum const-reference
and integer overloads. Both enum overloads use a scoped enum inherited in
the declaring namespace. The public namespace contains a different enum
with the same short name and integer representation.

The discovery tests select the two enum passing modes independently and
check rejection of the unrelated enum, an incorrect underlying type,
omitted passing information for the ambiguous pair, and a potentially
throwing overload alongside a nonthrowing one.

## Checker and toolchain

Verification used Koichiro revision `7275088b34168dce4edc77d6437f7b4f39140b64`
and tree `a9272e256b26cc6b6c4fdaa2d1497e82e01f65e5`. The archived source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The executable
reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `b201ef4b204752206ecbbf4489ade252481c2f12742c62e7684c26d3f76fd9ff`.
Verification used the archived revision throughout. Working-tree edits
in the sibling checker checkout were outside this run.

The verification host used Linux x86-64, Go 1.26.10, Clang 14,
GCC 11.4 and Valgrind 3.18.1. Koichiro reported zero Red findings
for 246 frontend translation units and 872 function-name entries
before frontend compilation. Project `check` reported six verified
memory functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project selections and
  the equivalent standalone catalog emitted byte-identical C++.
  The generated program and the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_enum_overloads/reference.cpp)
  both printed `513`, `2051`, `1027` and `78` on separate lines
  with Clang at `-O0` and `-O2` and GCC at `-O2`.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and both frontend subprocesses used for KIR emission. Standalone LSan
  passed at both optimization levels outside the sandbox and detected
  the intentional 32-byte leak in the positive control.
- A checker report containing a vouch and a checker returning an empty
  report both blocked C++ emission and preserved the existing output.
- Eight frontend regression groups and the public command matrix with
  ten Koichiro Red rejections passed. Binding discovery, source
  compilation, project configuration, binding CLI, checker gate,
  native build, public CLI, Go vet and coverage report checks passed.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumOverloads$' -count=1 -v
```
