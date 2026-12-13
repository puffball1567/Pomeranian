# Reviewed C++ imports in project files

The [project fixture](../../internal/cppfrontendtest/testdata/native_namespace_classes/pomeranian.json)
registers a constructor, mutable and const methods, a static factory, a
consuming call and a nested scoped enumerator in `cppHeaders[].selections`.
The [.pome source](../../internal/cppfrontendtest/testdata/native_namespace_classes/main.pome)
imports the named operations and uses automatic native ownership. The same
source also runs with a catalog generated from the
[standalone plan](../../internal/cppfrontendtest/testdata/native_namespace_classes/selections.json).

The binding tests cover exact overload selection, ordinary enum discovery
alongside reviewed operations, and an unrequested name absent from the header.
They also cover explicit catalog precedence, duplicate selection names and
rejection of a missing operation-level trust reason or non-retention promise.

## Checker and toolchain

Verification used Koichiro commit `3c711c5cdf14ad5c5c89a3cb69d95a8ded3e231d`,
tree `b20720e050e28ba20437a24e1278b9c16606def1`. This merge has the same
source tree as the previous verified revision `7c64d6fe4c7586cb7f23a8289a0b559e33f96a75`.
The release build with Nim 2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `07c8a452afcc6a5781527e56104174abca4d6f35c0d10194738c199122f315c1`.

The verification host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4
and Valgrind 3.18.1. Before frontend compilation, Koichiro reported zero Red
findings across 246 frontend translation units and 872 reported function-name
entries in the ownership, bounds and initialization checks. The generated
program passed with six memory functions verified and zero Red findings.

## Results

- `pomec check`, `emit`, `build` and `run` passed using the project file.
  The project selection and standalone catalog produced byte-identical C++.
  The generated program matched the
  [handwritten reference](../../internal/cppfrontendtest/testdata/native_namespace_classes/reference.cpp)
  with Clang at `-O0` and `-O2`, and GCC at `-O2`. Both printed
  `42`, `7`, `44`, `0` and `2` on separate lines. The last two
  values count live and released owners after scope exit.
- ASan and UBSan passed at both optimization levels. Valgrind reported zero
  errors and zero bytes in use at exit for the generated programs and the
  two frontend subprocesses used for project KIR emission.
- Standalone LSan passed at both optimization levels outside the sandbox.
  Its positive control detected the intentional 32-byte leak.
- An unlisted import and a method selection missing `noEscape` both
  rejected emission and preserved the previously generated output file.
- Ten frontend regression groups passed, along with the binding, project
  configuration, source compiler, native build and CLI package tests,
  Go vet and the coverage report tests. The public CLI matrix checked ten
  Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeNamespaceAliasClasses$' -count=1 -v
```
