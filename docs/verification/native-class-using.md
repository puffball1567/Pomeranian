# C++ class using declaration verification

The [project fixture](../../internal/cppfrontendtest/testdata/native_class_using/pomeranian.json)
imports calls through public `using` declarations on a multiply derived
owner. A base's protected method becomes public through two declarations
and a competing name on a sibling base stays hidden. The fixture selects the
re-exported `uint16` overload and the `uint64` overload declared directly by
the owner. It also calls a re-exported mutating method, static method and
consuming `&&` method.

Discovery tests cover the re-export inherited by a further derived class,
lookup through a class-local type alias and through an injected base name,
explicit overload selection and rejection of a private declaration or
an inaccessible instance base.

## Checker and toolchain

Verification used Koichiro commit `1cecf9564d684d1352fa2df7794b5f0e116ef140`
and tree `09eca12601510348be1c8d997d37fbc2c8430271`. The committed source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The binary
reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `6529474c960b3ae58d4f9c5e1b38e114f240f1218dc5a0b74719ec93715e8b46`.
This revision includes the diagnostic code in each report entry for an
`@unsafe` vouch.

The verification host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4
and Valgrind 3.18.1. Before frontend compilation, Koichiro reported zero
Red findings across 246 frontend translation units and 872 reported
function-name entries in the ownership, bounds and initialization checks.
The generated program passed with six memory functions verified and zero
Red findings.

## Results

- Project `check`, `emit` and `run` passed. The project selections and
  the equivalent standalone catalog produced byte-identical C++.
  The [handwritten reference](../../internal/cppfrontendtest/testdata/native_class_using/reference.cpp)
  and the generated program both printed `42`, `7`, `109`, `11`,
  `43`, `0` and `1` on separate lines with Clang at `-O0` and
  `-O2` and GCC at `-O2`. The last two values count live and released
  owners after the consuming method.
- ASan and UBSan passed at both optimization levels. Valgrind reported
  zero errors and zero bytes in use at exit for both generated builds
  and both frontend subprocesses used for KIR emission.
- Standalone LSan passed at both optimization levels outside the sandbox.
  Its positive control detected the intentional 32-byte leak.
- A checker report containing a v0.4.2-style vouch and a checker that
  returned an empty report both caused emission to fail. Neither trial
  replaced the existing output file.
- Eighteen frontend regression groups passed, along with binding,
  project configuration, source compiler, checker gate, native build,
  targeted KIR, Go vet and coverage report checks. The public command
  matrix checked ten Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeClassUsing$' -count=1 -v
```
