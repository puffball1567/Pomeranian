# Native C++ method discovery across multiple bases

The [project fixture](../../internal/cppfrontendtest/testdata/native_inherited_methods/pomeranian.json)
selects methods on a derived owner through a C++ namespace alias. Two direct
bases share one virtual base. The [Pomeranian program](../../internal/cppfrontendtest/testdata/native_inherited_methods/main.pome)
reads, mutates and consumes the owner through methods declared by the
shared base. It also calls a method declared only by the second direct
base and a static method declared by the shared base.

Discovery tests cover unrelated sibling bases, a shared virtual base reached
through both public and private paths, a repeated static declaration in a
nonvirtual diamond, and rejection of an ambiguous instance receiver.
Nonpublic branches and enumerator names still participate in lookup, so a
competing declaration cannot silently change which operation is bound.

## Checker and toolchain

Verification used Koichiro commit `3c711c5cdf14ad5c5c89a3cb69d95a8ded3e231d`
and tree `b20720e050e28ba20437a24e1278b9c16606def1`. The committed source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The binary
reports `koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `20ebfa5fe812d5713473f459a133cef622c7bda8303c384b6b4980ff7d16e742`.

The verification host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4
and Valgrind 3.18.1. Before frontend compilation, Koichiro reported zero Red
findings across 246 frontend translation units and 872 reported function-name
entries in the ownership, bounds and initialization checks. The generated
executable passed with six memory functions verified and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. The project selections
  and the equivalent standalone catalog produced byte-identical C++.
  The generated executable and the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_inherited_methods/reference.cpp)
  printed `42`, `51`, `21`, `43`, `0` and `1` on separate
  lines with Clang at `-O0` and `-O2` and GCC at `-O2`.
  The final two values count live and released owners after consumption.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and the two frontend subprocesses used for KIR emission.
- Standalone LSan passed at both optimization levels outside the sandbox.
  The positive control detected its intentional 32-byte leak.
- The frontend rejected reusing the consumed derived owner. Eighteen
  frontend regression groups passed, along with binding, project
  configuration, source compiler, native build, targeted KIR, Go vet
  and coverage report checks. The public command matrix checked ten
  Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeInheritedMethods$' -count=1 -v
```
