# Native class discovery through C++ namespace aliases

The [selection plan](../../internal/cppfrontendtest/testdata/native_namespace_classes/selections.json)
uses a namespace alias chain, an inline namespace and a public class alias
to reach the same native owner. The [Pomeranian program](../../internal/cppfrontendtest/testdata/native_namespace_classes/main.pome)
constructs an owner, mutates and reads it, creates a second owner through a
static factory, consumes that owner and reads a nested scoped enumerator.
The fixture checks that scope exit releases both owners.

The discovery regression also compares catalogs byte for byte against
canonical selections. It checks namespace reopenings, a duplicate short
namespace name in an unrelated scope, two classes with the same printed name
across an inline namespace and rejection of inaccessible class selections.

## Checker and toolchain

Verification used Koichiro commit `7c64d6fe4c7586cb7f23a8289a0b559e33f96a75`,
tree `b20720e050e28ba20437a24e1278b9c16606def1`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `fbc2d8cd59a12339a86d7c2a533c5b3b27f7be75b36ff743bedd02fb1791dd7a`.
This revision extends the Koichiro IR interchange format and adds an
export/import round-trip check. Pomeranian still uses the C++ checker path.

The Linux x86-64 run used Go 1.26.10, Clang 14, GCC 11.4 and Valgrind 3.18.1.
Before frontend compilation, Koichiro reported zero Red findings across
246 frontend translation units and 872 reported function-name entries in the
ownership, bounds and initialization checks. The generated executable passed
with six memory functions verified and zero Red findings.

## Results

- The generated executable matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/native_namespace_classes/reference.cpp)
  with Clang at `-O0` and `-O2` and with GCC at `-O2`. The programs printed
  `42`, `7`, `44`, `0` and `2` on separate lines. The last two values
  count live and released native owners after the work function returns.
- ASan and UBSan passed at both optimization levels. Valgrind reported zero
  errors and zero bytes in use at exit for both builds of the generated
  program and for the frontend during KIR emission.
- Standalone LSan passed at both optimization levels outside the sandbox,
  where the runtime can inspect the process. The positive control detected
  its intentional 32-byte leak.
- The new frontend test and thirteen related regression groups passed.
  Binding discovery, source compilation, native build, CLI packages,
  targeted KIR checks and the coverage reports also passed.
- The public compiler command matrix passed, including ten tests that check
  rejection of Koichiro Red findings.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeNamespaceAliasClasses$' -count=1 -v
```
