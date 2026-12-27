# Koichiro v0.5.2 verification

Verified on Linux x86-64 with Clang 14, libstdc++, Go 1.26.10 and the
[official release](https://github.com/puffball1567/koichiro/releases/tag/v0.5.2).
The annotated tag resolves to commit
`e4a105bd9106d72494cb11da174cb71cbab6d902`. The source build used a clean
archive of this commit, Nim 2.2.10, checksums 0.2.2 and `-d:release`.
Both binaries reported `koichiro 0.5.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.

| Artifact | SHA-256 |
| --- | --- |
| Linux x86-64 release archive | `a59e220bf0aa10f2dc3af8be89b652cb202956e36d587c9dd0977b34be4d5907` |
| Extracted release executable | `df5f1cae18b8c5d8bf17f2b376ae7460ae22947b0e13200c4039daaf8c38e234` |
| Locally built release executable | `5cf9206c5e4ad9d32830bdc1521ca8cb6b341217536ae4be75cc6c35599f84c4` |

The installer verifies the first two hashes. The bootstrap records the hash
of the specific executable used for its checks. An existing installation
retains its original checker until the bundle is rebuilt.

## Changes from v0.4.4

The version 1 JSON report includes function counts, per-check coverage
and `nothingLeftUnchecked`. These metrics do not replace the checks for
findings, Red functions, missing reports, analysis scope or unsafe vouches.
In particular, a violated return contract can produce an error even when
the memory-function Red counter is zero.

The checker now examines the implementation of `@owns(ret)`. Both binaries
accepted an allocated result and rejected static storage with
`CONTRACT_NOT_HONORED` and an undeclared external factory result with
`OWNED_RETURN_UNPROVEN`. These controls use static analysis only.
Additional RAII checks cover missing or defaulted destructors and
allocations in member initializers. Reference and locking checks were
also revised. The [directive inventory](../koichiro-annotation-progress.md)
tracks 59 native names, including five additional concurrency directives.
52 have direct Pomeranian source forms.

The checks below cover the C and C++ source paths. They do not enable
configured effects profiles or verify separately supplied cross-language IR.
See [configured safety](../koichiro-configured-safety.md).

## Results

The development build used the locally built executable. After the
static controls passed, all 256 frontend translation units reported
file-wide ownership, bounds and initialization checks. The report listed
937 function-name entries, 110 memory functions, 26 verified and zero Red.
These counts describe the checker's model and do not imply a proof for
every function. A separate rebuild of the published Pomeranian v0.3.2
sources with the official binary passed its 252-unit frontend gate.
The installed driver selected v0.5.2 without an environment override and
the quickstart printed `42`.

The public command matrix passed all ten Red rejection cases. The review
suite rejected twelve invalid cases, including missing evidence and unsafe
vouches. The relocated bundle passed 18 runs across three examples, two
optimization levels and the ordinary, ASan/UBSan and Valgrind profiles.
Ownership, RAII, reference contracts, returned borrows and unique native
imports passed their positive and rejection tests, including separate
LSan runs.

The C import implementation tests covered an owning factory with two
invalid return paths. The static-storage and unknown-factory cases failed
with the expected diagnostic codes before native execution. Across 203
inputs, the C11 and C++ template integration fixture matched handwritten
C++ under O0, O2, ASan/UBSan, LSan and Valgrind.

## Reproduction

Build the [versioned bundle](../getting-started.md#select-a-fixed-koichiro-release)
and use the matching clean source checkout for the inventory check.

```sh
# Point POMEC_TEST_KOICHIRO_ARCHIVE at the official Linux tar.gz to
# exercise download verification, extraction and reuse without networking.
go test -count=1 ./internal/toolchain -run TestOfficialChecker
checker="$PWD/build/koichiro-v0.5.2/koichiro"
bundle="$PWD/build/pomeranian-koichiro-v0.5.2"
python3 scripts/check-koichiro-annotation-inventory.py \
  --koichiro-source build/koichiro-v0.5.2 --koichiro "$checker"
python3 scripts/verify-compiler-commands.py --driver "$bundle/pomec" \
  --bindings "$bundle/pomeranian-bindings" --koichiro "$checker" --report commands.json
python3 scripts/verify-bootstrap.py --bundle "$bundle" \
  --koichiro "$checker" --report smoke.json
for suite in review-note owns raii reference-contracts returns-into unique-import
do
  python3 "scripts/verify-koichiro-$suite.py" --driver "$bundle/pomec" \
    --koichiro "$checker" --report "$suite.json"
done
```
