# Koichiro v0.4.3 integration

The [v0.4.3 release](https://github.com/puffball1567/koichiro/releases/tag/v0.4.3)
was checked against Pomeranian on Linux x86_64 with Go 1.26.10, C++20,
Clang 14.0.0, GCC 11.4 and Valgrind 3.18.1. The test set covers the
compiler gate, selected CLI paths and scoped class destruction.

## Checker identity

| Input | Identity |
| --- | --- |
| Release commit | `c33e39689b158f3da297089602152d4f5363e67d` |
| Clean development checkout | `cde468df5460f4be1e9fcc75e49eac550a94c596` |
| Git tree shared by both revisions | `231d5aaac0d14ccd8d84171b31b8b9837dd85ad0` |
| Version | `koichiro 0.4.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)` |
| Release archive build, Nim 2.2.10, checksums 0.2.2, `-d:release` | SHA-256 `70555ecc14d8b32dea0188e543c66721a8e67cbb241f848b1a337f65413f3cc6` |
| Existing checkout executable | SHA-256 `1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008` |

The release archive build ran the matrix below. The existing executable
separately passed the annotation inventory and `pomec check` for the
destructor fixture. Matching version strings do not establish binary identity.

## Default installation

The [development installation](../getting-started.md#select-a-fixed-koichiro-release)
uses a dedicated copy of the checkout executable with SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
The digest matches the compiler bundle's `toolSHA256.koichiro` entry.
With `KIR_KOICHIRO` unset, no checker on PATH and no checker flag,
`pomec doctor` reported 0.4.3 at the versioned location. The quickstart
printed `42`. The scoped destructor example passed `check` and `run` with
eight verified memory functions and zero Red. The KIR suite used the same
installation for its shared ownership and scalar borrow checks.
The frontend suite also selected the versioned checker with the environment
variable unset. It passed the positive control, the 248-unit check and the
failure-path tests. The default selection rejects a different version at
the versioned path.

The [CLI report](koichiro-v0.4.3-commands.json) records ten rejected Red
responses with this binary. The [bundle smoke report](koichiro-v0.4.3-smoke.json)
records 18 native executions across three examples, including six ASan runs
and six Valgrind runs. All outputs matched the handwritten C++ reference.
Each Valgrind run reported zero errors and zero bytes in use at exit.

## Changes and results

- Relative to the [0.4.2 regression baseline](control-ownership.md#checker-and-toolchain),
  move analysis now follows additional nontrivial classes. The report envelope,
  C++ target selection and native borrow contract interface remain compatible.
  The separate interchange import checks require an interchange description.
  Pomeranian checks generated C++ directly.
- The [inventory](../koichiro-annotation-progress.md) covers 54 directive
  names. The native `@valid_after_move` control accepts a move constructor
  that clears the source string. Removing the marker yields `USE_AFTER_MOVE`.
  Leaving the marker and removing the reset also yields
  `VALID_AFTER_MOVE_NOT_ESTABLISHED`. The controls use static analysis only.
  Pomeranian does not automatically annotate shared structural record types.
- The gate rejects nonempty `unsafeVouches` from older reports and from
  0.4.3. The diagnostic includes the suppressed code, function and line when
  supplied. Bootstrap tests check that the compiler never runs after rejection.
- The frontend passed the positive control before compilation. Koichiro
  checked ownership, bounds and initialization in 248 translation units
  with 885 reported function-name entries. It counted 100 memory functions,
  28 verified and zero Red. The remaining functions are not counted as verified.
- The [destructor fixture](../cpp-class-destructors.md) enabled all three axes
  plus references. Koichiro reported 78 function-name entries, eight memory
  functions, eight verified and zero Red. The generated C++ passed UBSan
  with Clang and GCC, ASan with UBSan at O0 and O2, LSan at O2 and Valgrind
  Memcheck at O0 and O2. A separate frontend Memcheck run on a default
  constructor and two guarded locals reported 2,549 allocations, 2,549
  frees and zero errors. The KIR bytes matched the ordinary run.
- The CLI matrix passed quickstart, modules, native strings, library and
  target checks. All ten simulated Red responses prevented publication.
  The review-note matrix passed its twelve rejection cases. The selected
  frontend suite also covered class and constructor rejection, ordinary
  defer rejection, local aliases, console output and gate failure paths.

## Single inheritance follow-up

The [local base view tests](../cpp-class-inheritance.md) used the checkout
executable listed above, SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
The checkout at `cde468df5460f4be1e9fcc75e49eac550a94c596` shared the
release tag's source tree. The frontend gate passed its positive control
and covered ownership, bounds and initialization for all 250 translation
units. Koichiro reported 894 function-name entries, 101 memory functions,
28 verified and zero Red. The generated inheritance program also enabled
reference checking, with 88 function-name entries, eight memory functions,
eight verified and zero Red.

- Clang and GCC produced the same reference trace for all 64 inputs from
  −32 to 31. The generated program matched each result and the full order
  of observable cleanup, including the 96 base destructor calls. All 23
  invalid source programs failed before KIR output.
- The generated inheritance and standalone destructor programs passed
  UBSan with Clang at O0 and O2 and GCC at O2, ASan plus UBSan at O0 and
  O2, and Valgrind Memcheck at O0 and O2. A separate run outside the
  sandbox passed LSan at O2 for both programs. Each positive control
  detected its expected 32-byte leak before the comparison ran.
- Standalone Memcheck runs on the frontend accepted the example returning
  `42` and rejected the same example reading `view.factor`. Both reported
  zero bytes in use at exit and zero errors. The rejected program emitted
  no KIR.
- The targeted regression suite also covered class syntax, class aliases,
  read-only fields, local reference errors and failure of the checker gate.
  The sandbox prevented the LSan positive control from running. The three
  local class alias LSan subtests were skipped and provide no leak evidence.

Reproduce the core comparisons with the executable above selected via
`KIR_KOICHIRO` on a Linux host with working LSan and Valgrind runtimes.

```sh
go test -buildvcs=false ./internal/cppfrontendtest -count=1 -timeout=25m -v \
  -run '^TestCPPFrontend(ClassInherit.*|ClassDestructor.*|GateFailures|Koichiro)$'
```

## Known limitation

The release binary reproduced [issue #42](koichiro-class-loop.md) on the
valid reassignment example, reporting `DOUBLE_MOVE` at line 14 and
`USE_AFTER_MOVE` at line 17. This can block builds. The compiler keeps
the gate enabled. The current development baseline is v0.4.3. Version 0.4.2
is retained for historical comparisons only.

## Reproduction

Set `checker` to the executable built from the tag and `bundle` to a freshly
built [compiler bundle](../getting-started.md). The registry check expects
a sibling checkout named `koichiro`.

```sh
python3 scripts/check-koichiro-annotation-inventory.py \
  --koichiro-source ../koichiro --koichiro "$checker"
python3 scripts/verify-compiler-commands.py --driver "$bundle/pomec" \
  --bindings "$bundle/pomeranian-bindings" --koichiro "$checker" --report commands.json
python3 scripts/verify-koichiro-review-note.py --driver "$bundle/pomec" \
  --koichiro "$checker" --report review.json
KIR_KOICHIRO="$checker" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ClassDestructor.*|ClassesLowering|ClassesRejections|ClassConstructorsRejections|DeferredCallsRejections|GateFailures|Koichiro|LocalAliasGate|StandardConsole|StandardConsoleRejections)$' \
  -count=1 -timeout=25m -v
```
