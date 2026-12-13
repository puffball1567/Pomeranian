# Computed exception specifications on C++ constructors

The [project fixture](../../internal/cppfrontendtest/testdata/computed_constructor_noexcept/pomeranian.json)
uses the project's preprocessor definitions to discover a direct
constructor taking a const-reference snapshot and two inherited
constructors taking different fixed-width integers. The derived object
adds a member with its own computed exception specification. Native
resources remain owned by the constructed objects.

Changing the narrow policy rejects both the direct and inherited narrow
constructors while the wide overload remains usable. Changing only the
member policy rejects the derived construction with the wide argument.
AST-only discovery rejects the unresolved exception specification.

## Checker and toolchain

Verification used Koichiro revision `7275088b34168dce4edc77d6437f7b4f39140b64`
and tree `a9272e256b26cc6b6c4fdaa2d1497e82e01f65e5`. The archived source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The executable
reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `986731c2fe82425a21ba71fa6c91a1db80e785fe971f4d8938cc697d93cdca2d`.
Verification used the archived revision throughout. Later working-tree
edits in the sibling checkout were outside this run.

Compared with revision `3c9fbba68221ff82bfe321595d0d7f7bc6242f32`,
this revision analyzes calls nested in the left operand of overloaded
operators and in member-call receivers. The checker reported the four
expected use-after-move findings in its static regression control.

The verification host used Linux x86-64, Go 1.26.10, Clang 14,
GCC 11.4 and Valgrind 3.18.1. Koichiro completed its positive controls
and reported zero Red findings across 246 frontend translation units
and 872 function-name entries before frontend compilation. Project
`check` reported six verified memory functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project selections and
  the standalone catalog produced byte-identical C++.
  The generated program and the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/computed_constructor_noexcept/reference.cpp)
  both printed `90`, `28`, `137`, `3`, `0` and `3` on separate lines
  with Clang at `-O0` and `-O2` and GCC at `-O2`. The last three
  values show three live resources, zero after scope exit, and three
  releases.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and both frontend subprocesses used for KIR emission.
  Standalone LSan passed at both optimization levels outside the sandbox
  and detected the intentional 32-byte leak in the positive control.
- Clang rejected the generated C++ with either preprocessor definition
  changed to make construction potentially throwing. A checker report
  containing a vouch and a checker returning an empty report both
  blocked C++ emission and preserved the existing output.
- Seven frontend regression groups passed. The public command matrix
  passed with ten Koichiro Red rejections. Targeted binding and KIR
  tests, source compilation, project configuration, binding CLI,
  checker gate, native build, public CLI and coverage tests passed.
  Go vet passed for binding discovery, source compilation and the
  coverage tool.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendComputedConstructorNoexceptDiscovery$' -count=1 -v
```
