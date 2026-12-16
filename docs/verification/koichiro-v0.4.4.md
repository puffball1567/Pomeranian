# Koichiro v0.4.4 verification

## Source and executable

The development bundle uses [Koichiro v0.4.4](https://github.com/puffball1567/koichiro/releases/tag/v0.4.4)
at commit `c7d83e383290f446916c45ff8b383e33d7d84fb3`.
The clean checkout at `720c49b6be520c99b484e0e1761caaab55c7880a` and
the release commit have the same Git tree,
`0d39ad80db456a4daa0a1ea9e8be909b0de5e78a`. The executable was built
from an archive of the release tag on Linux x86_64 with Nim 2.2.10
in release mode and checksums 0.2.2.

- Reported version `koichiro 0.4.4 (Ubuntu clang version 14.0.0-1ubuntu1.1)`
- Executable SHA-256 `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`

The [installation guide](../getting-started.md#select-a-fixed-koichiro-release)
uses the same versioned checker path as the frontend and KIR tests.
With `KIR_KOICHIRO` unset, the frontend gate selected this installation,
`pomec doctor` reported 0.4.4 and the quickstart returned `42`.

## Changes since v0.4.3

- The [loop reassignment case](koichiro-class-loop.md) now exits with
  status 0. Removing the assignment produces `DOUBLE_MOVE` and
  `USE_AFTER_MOVE` and exits with status 1. Both controls were analyzed
  without executing either program.
- The checker also changed its safety analysis of imported IR effects,
  including deallocator mismatch diagnostics. The checks below exercise
  Pomeranian's C++ source path. They establish no coverage for cross-language
  analysis of separately supplied `.koir.json` files.
- The directive inventory still has 54 names. The [source coverage table](../koichiro-annotation-progress.md)
  records 52 with source examples and two pending. The inventory check
  validates names and coverage records.

## Verification results

The static positive control passed before native compilation. All 251
frontend translation units reported file-wide ownership, bounds and
initialization checks. Koichiro reported 904 function-name entries, 104
memory functions, 26 verified and zero Red. The verified count is a
checker-specific metric. It does not establish safety of every function.

The command matrix checked KIR and C++ output for quickstart, modules and
native strings. All ten Red rejection paths passed, including build, run,
test and check. The review-note suite rejected all twelve invalid cases,
including omitted diagnostics, Red results and unsafe vouches.
The review-note example also passed ASan with UBSan and Valgrind at O0
and O2. The sandbox blocked LSan under ptrace. A separate host run
passed LSan at O2 and printed `42`.
The relocated bundle passed all 18 executions across the three examples
at O0 and O2 in the ordinary, sanitizer and Valgrind profiles.

See [fixed array aliases](array-aliases.md) for generated C++ reference
checks and comparisons with handwritten C++.

## Reproduction

Build the [versioned bundle](../getting-started.md#select-a-fixed-koichiro-release)
and point the sibling checkout at the release tag. Reports are written
to the paths supplied on the command line.

```sh
checker="$PWD/build/koichiro-v0.4.4/koichiro"
bundle="$PWD/build/pomeranian-koichiro-v0.4.4"
python3 scripts/check-koichiro-annotation-inventory.py \
  --koichiro-source ../koichiro --koichiro "$checker"
python3 scripts/verify-compiler-commands.py --driver "$bundle/pomec" \
  --bindings "$bundle/pomeranian-bindings" --koichiro "$checker" --report commands.json
python3 scripts/verify-koichiro-review-note.py --driver "$bundle/pomec" \
  --koichiro "$checker" --report review.json
python3 scripts/verify-bootstrap.py --bundle "$bundle" \
  --koichiro "$checker" --report smoke.json
```
