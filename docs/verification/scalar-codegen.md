# Scalar code generation against handwritten C++20

2026-12-16 · Linux x86-64 · Clang 14 · [Previous run](scalar-ranges.md) ·
[Per-function comparison](scalar-codegen/changes.json)

## Exact object matches

The [91-function run](scalar-moves.md) and the [101-function run](scalar-ranges.md)
had the same set of matches on their common functions. The ten new range
workloads all differed from the C++ reference. That increased the denominator
while the O2 match count stayed at 78.

For the following comparison both runs use the same 101 functions, sources,
handwritten references, inputs, compiler, frontend, checker and flags.
The [comparison tool](../../scripts/scalar_object_diff.py) checks those
conditions and exits with a failure if any previous exact match is lost,
even if other functions gain matches.

| Profile | Before | After | Gained | Lost | Different text | Same text with different references |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| O2 | 78 | 81 | 3 | 0 | 20 | 0 |
| O2 with `-fno-builtin` | 70 | 73 | 3 | 0 | 23 | 5 |

The [object comparison](../../scripts/native_parity_code.py) includes referenced
constants and relocations where applicable. For example, the retained
`addBox` bodies have the same instruction bytes but call different destructor
symbols during cleanup. They remain separate in the match count.

## Changes in the generated code

* [Checked reads](../../kir/sequence_fallback_cpp.go) can lower
  `entry.ok ? entry.value : fallback` directly to a scalar result. The read
  stays before cleanup. Calls, aliases and potentially trapping fallbacks
  keep conditional evaluation. This removed the intermediate record in
  [readSample and readSigned](scalar-codegen/borrows.json). Both now match.
  The third gain, `relativeSample`, already used `atOr`. Its generated
  function source stayed the same. Clang selected a different instruction
  sequence when compiling the changed translation unit.
* [Owned array literals](../../kir/owned_arrays_literal_emit.go) evaluate
  elements in order and construct a vector from a move range. This removes
  repeated insertion paths. The [side-effect fixture](../../examples/scalar-borrows/fallback.pome)
  printed 11 and 22 in order on each call and printed 99 only on the
  out-of-range call under [Clang and GCC at O0 and O2](scalar-codegen/fallback.json).
* In `copyOverlap`, exposing the array length let Clang unroll both copy
  directions. The O2 body grew from 730 to 767 bytes in the intermediate
  build. The [single loop](../../kir/owned_arrays_ranges_emit.go) selects the
  index according to overlap and reduced the body to 645 bytes.

## Remaining differences

All 20 remaining O2 differences involve arrays of owned values. Each generated
entry shrank. Their combined entry sizes fell from 10,358 to 9,190 bytes.
The [isolated vector operations](scalar-codegen/probe.json) still match in
all four comparisons of `swap` and `empty` with Clang and GCC. The enclosing
workloads include allocation, ownership checks, transfers and cleanup.

The handwritten [range implementation](../../examples/scalar-ranges/reference.cpp)
uses vectors of unique pointers. Clang emitted separate 249-byte `counters`
and 951-byte `transferRange` helpers. The generated code uses checked
`kir_owned_scalar` wrappers and inlines more work into individual entries.
For example, the 352-byte reference entry for `transferBatch` calls shared
code, while the generated entry occupies 1,199 bytes.

The [GNU size text column](scalar-codegen/objects.json) covers the whole
relocatable object, including shared helpers and read-only data. These
measurements do not establish runtime speed.

| Suite | Generated before | Generated after | Handwritten |
| --- | ---: | ---: | ---: |
| [Borrows](scalar-codegen/borrows.json) | 3,836 | 3,456 | 2,462 |
| [Moves](scalar-codegen/moves.json) | 5,958 | 5,628 | 6,654 |
| [Ranges](scalar-codegen/ranges.json) | 9,940 | 9,332 | 8,536 |

## Results and checker scope

All 13 scalar suites matched the reference and independent calculations
on 2,724 pairs per function, or 275,124 results per implementation per
profile. Profiles covered O0, O2, O2 with builtins disabled, ASan with
UBSan, and standalone LSan. Valgrind Memcheck passed. Each suite also
checked the same 20 rejected programs. The [native comparison](scalar-codegen/native.json)
matched 54,480 C++ and 5,448 C import results per profile. Six owned-array
native suites passed all 30 runs across GCC O0, GCC O2, Clang O2,
Valgrind and UBSan.

Koichiro 0.4.4 release revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`
had SHA-256 `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The sibling checkout at `753a633fb86b90f8a18309693a18238fa058f076` reported
the same version. Its coverage reporting changes and local IR interchange
edits were reviewed separately. All checks used the release binary.

Before compilation, the frontend passed ownership, bounds and initialization
checks in 12 groups of 21 translation units, with 20 of 105 modeled functions
verified. Grouping limits cross-unit visibility. Comparison units added
reference checks. The gates reported zero Red findings and zero unsafe
vouches. Across 13 suites, verified counts rose from 100/119 to 115/119
for generated units and stayed at 103/108 for handwritten units.

The [affected units](scalar-codegen/checker.json) verified 19/19 for borrows,
12/16 for moves and 16/16 for ranges. The [previous range report](scalar-ranges/checker.json)
had 6/16 verified, with ten entries depending on `push_back`. The remaining
unverified entries are `growList` for `push_back`, `insertItem` for `insert`,
and `replaceField` and `replaceItem` for assignment.

## Reproduction

Run the [same build and verification commands](scalar-ranges.md#reproduce)
with the updated driver. Include `ValueAccess` in the native test alternation.
The recorded comparison can also be checked directly from the JSON files.

```sh
python3 -B scripts/scalar_object_diff.py --before docs/verification/scalar-ranges \
  --after docs/verification/scalar-codegen --report build/changes.json
python3 -B -m unittest discover -s scripts -p test_scalar_object_diff.py
```
