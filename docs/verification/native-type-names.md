# Native scalar name verification

The [native type naming rules](../native-type-names.md) were checked with
the [Koichiro v0.4.3 installation](koichiro-v0.4.3.md#default-installation)
on Linux x86-64. The release baseline is
`c33e39689b158f3da297089602152d4f5363e67d`. The selected executable reported
0.4.3 with Clang 14 and had SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
The separate checkout at `7896d1da382429ad493f9fc1a14662f1a392178f`
contained changes to move tracking and local IR effects work. Those
changes were outside the selected executable.

Before compiling the frontend, the Koichiro positive control passed.
Ownership, bounds and initialization checks covered 250 translation
units with 894 function-name entries. Koichiro reported 101 modeled
memory functions, 28 verified and zero Red findings.

Both examples in the naming guide and the
[record composition example](../../examples/record-composition.kirsrc)
printed 42 through `pomec run`. Valgrind Memcheck on the frontend
reported zero errors and zero live bytes at exit for the conversion
example and for rejection of a function named `double`. The rejected
declaration produced no KIR.

All 11 native spellings produced the same KIR as their earlier spellings.
All ten numeric types produced identical KIR for function-style and `as`
conversions. Each spelling was rejected as a function name, parameter,
local binding, local alias and module type alias. Named, type-only and
namespace imports also rejected `double` as a local name.

The [numeric fixture](../../internal/cppfrontendtest/testdata/native_scalar_spellings/main.pome)
matched [handwritten C++](../../internal/cppfrontendtest/testdata/native_scalar_spellings/reference.cpp)
on 768 inputs. Clang and GCC agreed. The generated code passed UBSan,
ASan with UBSan, standalone LSan and Valgrind Memcheck. The separate C11
and C++ template integration test matched its C++ reference on 203 inputs.

## Reproduction

```sh
go test -buildvcs=false -count=1 -timeout=25m -v ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeScalar(Spellings|Imports|Differential|Rejections)|InstalledPackageImportAliases|LocalArrowsDifferential|AsCastDifferential|CImportDifferential)$'
```
