# Owned array interval costs and correctness

2026-12-16 · Linux x86-64 · [Baseline](scalar-codegen.md) ·
[Per-function results](scalar-intervals/changes.json)

## What changed

The [range transfer](../../kir/owned_arrays_range_emit.go) checks both
lengths, reserves the destination, moves through source iterators and
reconstructs the erase interval from the checked offsets. This preserves
the source if allocation fails. The [segment emitter](../../kir/owned_arrays_segments_emit.go)
uses a move-iterator vector constructor for both consuming slices and
extraction. Extraction erases the moved slots. Slicing consumes the input.

## Instruction counts

Valgrind 3.18.1 Callgrind collected instructions while each named entry
was active, including calls into the allocator and cleanup routines.
Each entry ran on 2,724 input pairs. Each binary used the same caller,
inputs and C interface within its suite. The harness checks every output
against independent Python calculations and handwritten C++20. These
counts measure executed instructions. Elapsed time depends on additional
factors including instruction costs and cache behavior.

| Compiler and entry | Before | After | Change | Handwritten |
| --- | ---: | ---: | ---: | ---: |
| [Clang 14 O2](scalar-intervals/instructions.json) transferBatch | 2,538,668 | 2,532,721 | −0.23% | 2,905,978 |
| Clang 14 O2 transferEvery | 3,066,916 | 3,066,916 | 0% | 3,585,992 |
| [Clang 14 O2 with builtins disabled](scalar-intervals/retained.json) transferBatch | 2,989,642 | 2,988,499 | −0.04% | 3,333,646 |
| [GCC 11.4 O2](scalar-intervals/gcc.json) transferBatch | 3,138,262 | 3,142,042 | +0.12% | 3,222,182 |
| [Clang 14 O2](scalar-intervals/intervals.json) extractInterval | 2,147,067 | 2,112,840 | −1.59% | 2,349,801 |
| Clang 14 O2 sliceInterval | 2,150,077 | 2,074,639 | −3.51% | 2,319,193 |
| [GCC 11.4 O2](scalar-intervals/intervals-gcc.json) extractInterval | 2,398,548 | 2,367,452 | −1.30% | 2,434,429 |
| GCC 11.4 O2 sliceInterval | 2,382,296 | 2,351,189 | −1.31% | 2,428,291 |

The [two interval workloads](../../examples/scalar-intervals/kernels.pome)
use a [separate reference](../../examples/scalar-intervals/reference.cpp)
and remain outside the fixed 101-function inventory. Their combined GNU
`size` text column fell from 3,294 to 2,641 bytes under Clang and from
3,327 to 2,679 under GCC. The [range suite](scalar-intervals/ranges.json)
fell from 9,332 to 9,316 bytes under Clang and grew from 10,052 to 10,068
under GCC. The primary Clang profile determined the transfer implementation.

## Why the transfer code stays local

A [shared helper experiment](scalar-intervals/shared.json) reduced the Clang
range object to 9,128 bytes. The corresponding instruction counts increased
by 4.48% for batch transfers and 8.26% for whole-array transfers. The final
implementation leaves whole-array transfer unchanged.

[Reusing both iterators for erasure](scalar-intervals/reuse.json) increased
the Clang `-fno-builtin` entry from 1,314 to 1,386 bytes. In the
[disassembly](scalar-intervals/stack.json), the initial stack adjustment
grew from 56 to 72 bytes and instructions mentioning the stack pointer
increased from 43 to 51. Recomputing the erase interval restored the smaller
stack adjustment and produced a 1,298-byte entry. The O2 entry shrank
from 1,199 to 1,183 bytes. This entry still differs from the handwritten
implementation, which calls a separate transfer helper.

## Regression and safety checks

The fixed comparison retained all 81/101 O2 and 73/101 retained-allocation
matches. No measured Clang entry grew. Across 13 suites, all 275,124
results per implementation per profile matched at O0, O2, O2 with
`-fno-builtin`, ASan with UBSan, and standalone LSan. Memcheck passed.
The [native comparison](scalar-intervals/native.json) separately matched
54,480 C++ results and 5,448 C import results per profile.

The [transfer matrix](../../kir/owned_arrays_range_transfer_test.go) covers
88 combinations of offsets, counts and spare capacity. The
[slice matrix](../../kir/owned_arrays_slice_native_test.go) covers 819 calls
with zero, one or two endpoints. Both check payload identity. Five native
suites passed GCC O0, GCC O2, Clang O2, Memcheck, ASan, UBSan and standalone
LSan. The [bounded allocator](../../kir/owned_arrays_growth_test.go) also
passed under Clang and GCC with UBSan.

Koichiro 0.4.4 release revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`
had SHA-256 `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Its coverage reporting changes and local IR
interchange edits were reviewed separately. Verification used the release.
The frontend passed ownership, bounds and initialization checks in 12 groups
of 21 translation units before compilation, with 20/105 modeled functions
verified. Grouping limits cross-unit visibility. The comparison units also
required reference checks and reported zero Red findings and zero unsafe
vouches. Generated units verified 115/119 modeled functions across the fixed
inventory, including 16/16 for ranges. The separate interval fixture verified
7/7 generated and 1/1 handwritten.

## Reproduction

Use the [scalar regression commands](scalar-ranges.md#reproduce) with the
current driver. Set `previous` to the baseline driver and place the current
frontend next to `driver`. Both drivers use that same frontend. Omit
`--before` to compare the current driver with handwritten C++ alone.

```sh
python3 -B scripts/measure-scalar-instructions.py --driver "$driver" \
  --before "$previous" --koichiro "$KIR_KOICHIRO" --suite ranges \
  --kernel transferBatch --kernel transferEvery --report build/instructions.json
python3 -B scripts/measure-scalar-instructions.py --driver "$driver" \
  --before "$previous" --koichiro "$KIR_KOICHIRO" --suite intervals \
  --kernel extractInterval --kernel sliceInterval --report build/intervals.json
go test ./kir -count=1 \
  -run '^TestOwnedArray(GrowthExhaustion|(RangeTransfer|Transfer|Segment|Slice|Insert)NativeSafety)$'
```

Use `--cxx g++` for GCC or `--retain-allocations` for `-fno-builtin`.
