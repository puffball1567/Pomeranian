# Inherited C++ member operators

The [project fixture](../../internal/cppfrontendtest/testdata/native_inherited_operators/pomeranian.json)
imports operators on a derived native owner. Two class `using` declarations
make a protected index operator callable and choose it over a competing
base. A scalar assignment overload updates the resource through a mutable
borrow. The fixture selects an inherited narrow addition and a declared
wide addition, then invokes an inherited rvalue call operator and observes
the release of the complete owner.

Discovery checks cover visible overloads, hiding by derived declarations,
virtual and repeated nonvirtual bases, inaccessible and competing bases,
and deleted or throwing operators. Implicit assignment participates in
lookup and hides base assignment until a class `using` declaration
exposes an eligible overload.

## Checker and toolchain

Verification used Koichiro revision `7275088b34168dce4edc77d6437f7b4f39140b64`
and tree `a9272e256b26cc6b6c4fdaa2d1497e82e01f65e5`. The archived source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The executable
reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `34bba64ba191e01ccd8000f727233e1831de141ce18cbde2c1fdb359e74db402`.
The sibling checkout contained working-tree edits for tracking moved
standard-library values. The archived build keeps those edits outside
this verification.

The verification host used Linux x86-64, Go 1.26.10, Clang 14,
GCC 11.4 and Valgrind 3.18.1. Koichiro completed its positive controls
and reported zero Red findings across 246 frontend translation units
and 872 function-name entries before frontend compilation. Project
`check` reported six verified memory functions and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. Project selections and
  the standalone catalog emitted byte-identical C++.
  The generated program and the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_inherited_operators/reference.cpp)
  both printed `20`, `26`, `25`, `205`, `1`, `60`, `0` and `1`
  on separate lines with Clang at `-O0` and `-O2` and GCC at `-O2`.
  The consuming call changes the live count from one to zero and
  releases the resource once.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and both frontend subprocesses used for KIR emission. Standalone LSan
  passed at both optimization levels outside the sandbox and detected
  the intentional 32-byte leak in the positive control.
- A checker report containing a vouch and a checker returning an empty
  report both blocked C++ emission and preserved the existing output.
- Nine frontend regression groups passed. The public command matrix,
  binding discovery, KIR operators, source compilation, project
  configuration, binding CLI, checker gate, native build, public CLI
  and generated coverage report checks also passed.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeInheritedOperators$' -count=1 -v
```
