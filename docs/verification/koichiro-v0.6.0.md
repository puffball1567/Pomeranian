# Koichiro v0.6.0 verification

[Koichiro v0.6.0](https://github.com/puffball1567/koichiro/releases/tag/v0.6.0)
resolves to `d352c22bc9d5500e44f5f4ff8036988d6b33297d`. The Linux x86-64
archive matches the SHA-256 published in `SHA256SUMS` and in the GitHub
release metadata. Both executables report that revision in their Go build
metadata. The host used Go 1.26.10, Clang and libclang 14.0.0, and libstdc++.

| Artifact | SHA-256 |
| --- | --- |
| Official Linux x86-64 archive | `bd993fea97817389e7ebf9759dca9a130310173b13195009061a2028955f3401` |
| Official `koichiro` | `c3cae4429b2ad6666c7594d640ce21d8eaa61c836cdec5769263bdfab715bdc8` |
| Official `koichiro-c` | `79807034559642799bba81b0f506bd3781e96e9fd870f30b8bbe9b680b4f3567` |
| `koichiro-c` rebuilt from the tag | `1f6713f3a4807a0fd3e52165339e1cd66890289bb2adefe70cf94b0ee630f664` |

The local rebuild used Go 1.26.10 with `-trimpath` and CGO enabled for
`koichiro-c`. Its `koichiro` matched the official hash. `go test ./...`
passed in the tagged checkout. Pomeranian's checks below used both official
executables unless otherwise stated.

## Pomeranian verification

- Koichiro passed the static controls and checked ownership, bounds and
  initialization across 256 frontend translation units. It reported
  111 modeled memory functions, 33 verified functions and zero Red findings.
- The bootstrap smoke matrix matched the handwritten C++ reference and
  passed O0 and O2 runs with ASan/UBSan and full Valgrind on all three examples.
- The compiler command and verification-axis suites passed. The CLI tests
  rejected Red findings, and the axis suite rejected incomplete reports and
  unsafe overrides.
- All four C import fixtures matched the handwritten C result of `42`.
  ASan, UBSan, LSan and Valgrind passed on these fixtures. The bit-field
  fixture also matched native C and C++ layout, size and alignment.
- The project workflow passed cache invalidation, previous-executable
  preservation and full Valgrind checks. The Box RAII example matched the
  handwritten C++ result with ASan/UBSan and Valgrind. LSan was exercised
  with the four C import fixtures.
- The annotation inventory matched 59 native directive names and 52 direct
  source forms. The generated C++ report envelope remains schema version 1.
- The offline installer test accepted the official archive and rejected a
  modified `koichiro-c`. The checked-object cache reused an unchanged pair,
  reran verification after only `koichiro-c` changed, and stopped when the
  helper was removed. Build manifests record both hashes. The local source
  candidate passed the archive gate and its SHA-256 check.
- Focused KIR record and native-reference regression tests passed. The Go
  integration suite passed for 11 Pomeranian packages.

## Previously rejected C++ examples

The three reduced inputs in the [v0.5.4 verification](koichiro-v0.5.4.md)
were analyzed with both the official and locally rebuilt v0.6.0. The two
v0.6.0 builds returned identical JSON for all three inputs.

| Case | Koichiro v0.5.4 | Koichiro v0.6.0 |
| --- | --- | --- |
| Adopt a pointer through a temporary `std::unique_ptr` | `CONTRACT_NOT_HONORED`, `LEAK_ON_THROW` | Accepted |
| Jump forward within a block to a terminal label | `UNSTRUCTURED_GOTO` | Accepted |
| Call a terminal function through parentheses | `CONTRACT_NOT_HONORED` | Accepted |
