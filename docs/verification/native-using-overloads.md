# C++ namespace re-export overload verification

The [discovery plan](../../internal/cppfrontendtest/testdata/automatic_using_functions/overloads.json)
selects six signatures through C++ `using` declarations. It covers pairs
of integer overloads, a set with both a direct and a re-exported declaration,
and scoped enum parameters passed by value and by `const` reference.
The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/automatic_using_functions/overloads.pome)
calls all six selections. The C++ adapter uses the public namespace and
checks the exact nonthrowing function pointer.

The rejection cases cover an overload declared after the re-export, ambiguous
parameter passing, and a borrowed selection without a `noEscape` promise.
Automatic discovery still requires a unique declaration. Clang identifies
the visible declarations before Pomeranian applies the discovery plan.

## Checker and toolchain

Verification used Koichiro commit `205b0804536fd9f7e577fe6e20af6be9c0a41361`,
tree `fdf2f0820f4917f86db003752e2c95d90facd5f5`. The release build with Nim
2.2.10 and checksums 0.2.2 reports
`koichiro 0.4.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
Its SHA-256 is `6d03326e26c54c68f89f08785ca5671ebb80e2394ce4e5d2c3d954b9a5a946af`.

The Linux x86-64 run used Go 1.26.10, Clang 14, GCC 11.4 and Valgrind 3.18.1.
Koichiro reported zero Red findings across 246 frontend translation units
and 872 function-name entries for ownership, bounds and initialization.
The generated fixture passed with six memory functions verified.

## Results

- The generated program matched the
  [handwritten C++ reference](../../internal/cppfrontendtest/testdata/automatic_using_functions/reference_overloads.cpp)
  with Clang at `-O0` and `-O2` and with GCC at `-O2`. The output was `15`,
  `25`, `6`, `35`, `8` and `9` on separate lines.
- ASan, UBSan, standalone LSan and Valgrind passed at both optimization
  levels. The standalone LSan positive control detected the intentional
  32-byte leak. Valgrind reported zero errors and zero bytes in use at exit
  for both the generated program and the frontend subprocesses.
- Thirteen frontend regression groups passed, along with binding discovery,
  source compilation, native build, targeted KIR checks, the coverage report
  tests and Go vet. The public CLI matrix passed ten Koichiro Red rejections.

## Reproduce

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(UsingOverloads|AutomaticUsingFunctions)' -count=1 -v
```
