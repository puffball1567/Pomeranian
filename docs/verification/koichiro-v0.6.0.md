# Koichiro v0.6.0 verification

Pomeranian v0.3.7 uses [Koichiro v0.6.0](https://github.com/puffball1567/koichiro/releases/tag/v0.6.0)
at revision `d352c22bc9d5500e44f5f4ff8036988d6b33297d`. This release was
checked on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0, and
libstdc++.

| Official Linux x86-64 artifact | SHA-256 |
| --- | --- |
| Compressed archive | `bd993fea97817389e7ebf9759dca9a130310173b13195009061a2028955f3401` |
| `koichiro` | `c3cae4429b2ad6666c7594d640ce21d8eaa61c836cdec5769263bdfab715bdc8` |
| `koichiro-c` | `79807034559642799bba81b0f506bd3781e96e9fd870f30b8bbe9b680b4f3567` |

The archive hash matches the upstream release record. Both executables
report the tag revision and Go 1.26.10 in their build metadata. The source
installer verifies the archive and both executables. The offline installer
test also rejects a modified `koichiro-c`.

The checker passed the static controls before the C++ build. The report
covered ownership, bounds and initialization across 253 frontend translation
units. It listed 105 modeled memory functions, 33 verified functions and
zero Red findings. The annotation inventory matched 59 native directives,
including the 52 forms supported directly in Pomeranian source.

The isolated source install selected pomec 0.3.7 and Koichiro 0.6.0 without
a checker override. The quickstart returned `42`. The native bootstrap
smoke matrix passed the quickstart, modules, and native string examples at
O0 and O2, including ASan/UBSan and full Valgrind. Its report binds both
Koichiro executables to the build manifest. The focused KIR record and
reference regression tests also passed.
