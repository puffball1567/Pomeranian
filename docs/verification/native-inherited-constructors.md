# C++ inherited constructor discovery

The [project fixture](../../internal/cppfrontendtest/testdata/native_inherited_constructors/pomeranian.json)
constructs a derived native owner with an inherited `uint16` constructor
and a directly declared `uint64` constructor. The inherited overload
passes through an intermediate class and a type alias. The derived class
keeps the `using` declaration in its private section and initializes an
additional resource-owning member for both constructor calls.

Discovery checks cover the full parameter list of a constructor with a
default argument, a read-only reference parameter, independent bases,
ambiguous signatures, protected or deleted base constructors, and a
derived member whose default construction can throw.

## Checker and toolchain

Verification used Koichiro commit `3c9fbba68221ff82bfe321595d0d7f7bc6242f32`
and tree `f9364312fdbf3d8ee2314527d98a4e9e0fd76ed0`. The release build used
Nim 2.2.10 and checksums 0.2.2 and reports
`koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `0228b0cde6174fcc2896989073326b17a65dc38c5ac73c12436eb99c9ff5c0aa`.
This revision adds ownership-boundary comparisons for IR interchange
inputs and a `coverage.boundaries` object to JSON reports.
Pomeranian's native gate checks the emitted C++.

The verification host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4
and Valgrind 3.18.1. Before frontend compilation, Koichiro reported zero
Red findings across 246 frontend translation units and 872 reported
function-name entries in the ownership, bounds and initialization checks.
The generated program reported six verified memory functions and zero
Red findings.

## Results

- Project `check`, `emit` and `run` passed. The project selections and
  the equivalent standalone catalog emitted byte-identical C++.
  The generated executable matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_inherited_constructors/reference.cpp)
  with Clang at `-O0` and `-O2` and GCC at `-O2`. Output was
  `32`, `144`, `2`, `0` and `2` on separate lines. The last three
  values track live objects before and after scope exit and the number
  of releases.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both optimization levels
  and both frontend subprocesses used for KIR emission.
- Standalone LSan passed at both optimization levels outside the sandbox.
  The positive control detected an intentional 32-byte leak.
- A checker report containing a vouch and a checker returning an empty
  report both blocked C++ emission and preserved the existing output.
- All 19 selected frontend regression groups passed. The public command
  matrix passed with ten Koichiro Red rejections. Binding discovery and
  native-owner KIR tests passed in focused runs.
  The broader binding and KIR batches reached the Go test deadline.
  Go vet passed for binding discovery, source compilation and the
  coverage tool. Vetting the entire frontend test package reported
  existing self-assignment and shift diagnostics in unrelated test files.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeInheritedConstructors$' -count=1 -v
```
