# Inherited native C++ methods

The [project fixture](../../internal/cppfrontendtest/testdata/native_inherited_methods/pomeranian.json)
selects methods through a C++ namespace alias for a derived class.
The class has a public virtual base in an inline namespace. Its
[Pomeranian program](../../internal/cppfrontendtest/testdata/native_inherited_methods/main.pome)
constructs an owner, mutates the base through an lvalue reference, observes
it through a const lvalue reference, calls the inherited static method and
consumes the owner through an rvalue-qualified method.

The KIR adapter keeps the derived owner type for the receiver and the
declaring class type for the C++ member pointer. Discovery tests cover
external namespace queries, a transitive base chain and an explicitly
selected overload. They reject ambiguous signatures, inaccessible members,
nonpublic base paths, multiple direct bases, hidden names and class
`using` re-exports outside the profile.

See [multiple-base verification](native-multiple-bases.md) for the expanded
fixture that exercises a virtual diamond and a method on its second branch.

## Checker and toolchain

Verification used Koichiro commit `3c711c5cdf14ad5c5c89a3cb69d95a8ded3e231d`
and tree `b20720e050e28ba20437a24e1278b9c16606def1`. The committed source
was built in release mode with Nim 2.2.10 and checksums 0.2.2. The binary
reports `koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `165043e641f10d65ba43bbe48f06db47b8e2083558bb924787b71ad80d68faae`.

The Linux x86-64 run used Go 1.26.10, Clang 14, GCC 11.4 and Valgrind 3.18.1.
Before frontend compilation, Koichiro reported zero Red findings across
246 frontend translation units and 872 reported function-name entries in the
ownership, bounds and initialization checks. The generated executable
passed with six memory functions verified and zero Red findings.

## Results

- Project `check`, `emit` and `run` passed. The generated program matched
  the [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_inherited_methods/reference.cpp)
  with Clang at `-O0` and `-O2` and with GCC at `-O2`.
  Both printed `42`, `21`, `43`, `0` and `1` on separate lines.
  The final two values count live and released resources after the
  inherited consuming call.
- ASan and UBSan passed at both optimization levels. Valgrind reported zero
  errors and zero bytes in use at exit for both generated builds and the two
  frontend subprocesses used for KIR emission.
- Standalone LSan passed at both optimization levels outside the sandbox.
  The positive control detected its intentional 32-byte leak.
- The frontend rejected use of the derived owner after the inherited
  `&&` call. Eighteen frontend regression groups passed along with the
  binding, source and project configuration, native build, targeted KIR
  and coverage report tests. The public command matrix checked ten
  Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeInheritedMethods$' -count=1 -v
```
