# Scoped enum signatures of re-exported C++ functions

The [project fixture](../../internal/cppfrontendtest/testdata/native_enum_signatures/pomeranian.json)
imports three functions through a namespace alias and namespace
`using` declarations. The source infers the enum from the function
results. The C++ declarations refer to an inherited enum name and
typedefs, including a typedef to a const-reference parameter and a
trailing enum return type. The public namespace also declares an
unrelated type with the same short name. The generated function pointers
keep the original scoped enum and the reviewed const-reference mode.

## Checker and toolchain

Verification used Koichiro revision `7275088b34168dce4edc77d6437f7b4f39140b64`
and tree `a9272e256b26cc6b6c4fdaa2d1497e82e01f65e5`. The archived source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The
executable reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `c09bbb600febd08d4273f817721ad4335a3b684c010e518f65d258d7a2a292ef`.
Verification used the archived revision throughout. Working-tree edits
in the sibling checker checkout were outside this run.

The verification host used Linux x86-64, Go 1.26.10, Clang 14,
GCC 11.4 and Valgrind 3.18.1. Koichiro reported zero Red findings
for 246 frontend translation units and 872 function-name entries
before frontend compilation. Project `check` reported six verified
memory functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project discovery and the
  equivalent standalone function catalog emitted byte-identical C++.
  The generated executable matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_enum_signatures/reference.cpp)
  at Clang `-O0` and `-O2` and GCC `-O2`. Both printed `513`,
  `2051` and `2051` on separate lines.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and both frontend subprocesses used for KIR emission.
  Standalone LSan passed at both levels outside the sandbox and detected
  the intentional 32-byte leak in the positive control.
- A checker report containing a vouch and a checker returning an empty
  report both blocked C++ emission and preserved the existing output.
- Ten frontend regression groups passed before the final adjustment
  to which signatures request the probe. With the final implementation,
  focused binding regressions, Go vet, public commands and ten Koichiro
  Red rejections passed. The final catalog and emitted C++ matched the
  previously tested artifacts byte for byte. Source compiler, project
  configuration, binding CLI, checker gate, native build and generated
  coverage report checks also passed.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumSignatures$' -count=1 -v
```
