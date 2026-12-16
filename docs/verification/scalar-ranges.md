# Vector storage, transfers and in-place ranges

2026-12-16 · [Source guide](../cpp-owned-arrays.md#direct-vector-operations) ·
[Pomeranian](../../examples/scalar-ranges/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-ranges/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Direct C++ members

`left.swap(right)` exchanges whole vector buffers. `items.empty()` queries
the vector. The [storage fixture](../../examples/scalar-ranges/storage.pome)
takes existing arrays by reference. An [external probe](../../examples/scalar-ranges/storage-probe.cpp)
calls the generated private functions and exposes their optimized bodies for
comparison with [handwritten vector operations](../../examples/scalar-ranges/storage-reference.cpp).
This isolates both operations from constructing and destroying the input arrays.

| Member | Clang 14 generated / reference bytes | GCC generated / reference bytes |
| --- | ---: | ---: |
| `swap` | 29 / 29 | 49 / 49 |
| `empty` | 11 / 11 | 15 / 15 |

All four pairs had [identical O2 machine code](scalar-ranges/probe.json)
on Linux x86-64. The [native test](../../kir/owned_arrays_buffers_test.go)
also checks that capacity and payload identity follow the exchanged buffers.
These results cover the measured toolchains and operations.

## Pomeranian methods

`transfer`, `transferAll`, `transferRange` and `exchange` combine C++
operations. All four method forms emitted the same C++ as their existing
prefixed builtins. The [source checks](scalar-ranges/probe.json) rejected
ten invalid programs including attempts to mutate either read-only operand,
mismatched element types, wrong arity and using a void result as a value.

The [isolated checks](scalar-ranges/gate-change.json) used the updated
frontend with two KIR drivers. The previous driver rejected all ten
functions. All ten now compile while an explicit scalar allocation is live.
In-place ranges include overlap in both directions and signed offsets up to
the limits of int64. A range that extracts a new vector remains outside
this lifetime profile.

## Allocation failure

The [bounded allocator test](../../kir/owned_arrays_growth_test.go) uses
a full one-slot vector and a null upstream memory resource. With exceptions
enabled, all six growth operations returned false under Clang and GCC with
UBSan. Failed transfers left the source owners available and the destination
unchanged. A separately supplied owner for push or insert was consumed.

Five native suites ran with exceptions disabled under GCC O0, GCC O2,
Clang O2, Valgrind and UBSan. All 25 runs passed. These cases cover buffer
exchange, transfer, insertion, segments and payload updates without forcing
allocator failure.

## End-to-end results

The [range suite](scalar-ranges/ranges.json) matched the handwritten reference
and Python calculations for 27,240 results per implementation per profile.
Each of ten functions received 2,724 pairs. Clang ran O0, O2, O2 with
`-fno-builtin`, ASan with UBSan and standalone LSan. Valgrind Memcheck
also checked both binaries built with `-fno-builtin`. No memory errors or
leaks were reported in these runs.

None of the ten complete function bodies matched exactly at O2 or with
`-fno-builtin`. They include allocation, reads, cleanup and library calls.
The handwritten implementation shares a vector factory. The generated
code constructs the arrays inside each function. The handwritten batch
and full transfers also share a transfer helper. Comparing caller sizes
alone excludes work in callees.

| Generated O2 function | Earlier bytes | Updated bytes | Handwritten bytes |
| --- | ---: | ---: | ---: |
| `copyOverlap` | 874 | 730 | 395 |
| `transferBatch` | 1,267 | 1,231 | 352 |
| `growList` | 803 | 747 | 910 |

The [earlier range build](scalar-ranges/before.json) and the updated build
used the same input and reference sources. Clamping offsets and checking
both remaining lengths bounds every iteration. Indexing within those bounds
removed four out-of-range helper references in `copyOverlap` and one in
`transferBatch`. The [previous growth case](scalar-moves/moves.json)
now uses [guarded back access](scalar-ranges/moves.json) for pop.
No elapsed times were measured.

Across 101 functions, 275,124 results matched per implementation per
profile. Exact object matches totaled 78/101 at O2 and 70/101 with
`-fno-builtin`. Reports cover [ranges](scalar-ranges/ranges.json),
[moves](scalar-ranges/moves.json), [borrows](scalar-ranges/borrows.json),
[fields](scalar-ranges/fields.json), [bytes](scalar-ranges/bytes.json),
[overflow](scalar-ranges/overflow.json), [boundaries](scalar-ranges/boundaries.json),
[transforms](scalar-ranges/transforms.json), [bounded inputs](scalar-ranges/bounded.json),
[arithmetic](scalar-ranges/arithmetic.json), [bitwise operations](scalar-ranges/bitwise.json),
[lifetimes](scalar-ranges/lifetimes.json) and [loop exits](scalar-ranges/loop-exits.json).
The [native comparison](scalar-ranges/native.json) separately matched
54,480 C++ results and 5,448 C import results per profile.

## Koichiro scope

The release checker was Koichiro 0.4.4 at
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The sibling checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Its coverage reporting changes and local IR
interchange edits were reviewed separately from the release binary.

The frontend passed ownership, bounds and initialization checks before
compilation in 12 groups of 21 translation units, with 20 of 105 modeled
memory functions verified. The six affected translation units were checked
again before recompilation, with 3 of 15 verified. These counts overlap.
Grouping limits visibility across translation units.

Comparison units also enabled reference checks. The final gates reported
zero Red findings and zero unsafe vouches. In the new suite, the
[generated coverage report](scalar-ranges/checker.json) shows 16 green
memory functions and 6 verified. All ten workload entries depend on
`push_back`, a trusted boundary in this report. The handwritten reference
verified 11 of 11 modeled functions. Its range helper declares distinct
arrays to check iterator validity at call sites. Across all 13 scalar
suites, the counts were 100/119 generated and 103/108 handwritten,
counting each translation unit separately. The isolated storage wrappers
reported zero modeled memory functions.

## Reproduce

Place the matching frontend beside the driver. Standalone LSan requires
thread inspection. The [expanded storage probe](scalar-owner-access.md#isolated-operations)
uses private functions in source order and requires Clang, GCC and x86-64
ELF object tools.

```sh
set -e
driver=build/pomeranian/pomec
export KIR_KOICHIRO="$PWD/build/koichiro-v0.4.4/koichiro"
go test ./kir -count=1 -run '^Test(CPPScalarArrayRangeOperands|OwnedArrayBufferContracts|OwnedArrayGrowthExhaustion)$'
go test ./kir -count=1 \
  -run '^TestOwnedArray(Buffer|Range|Segment|Transfer|Insert)NativeSafety$/^(O0|O2|ClangO2|Valgrind|UBSan)$'
python3 -B scripts/verify-vector-storage.py --driver "$driver" \
  --koichiro "$KIR_KOICHIRO" --report build/storage.json
for suite in ranges moves borrows fields bytes overflow boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py --driver "$driver" \
    --koichiro "$KIR_KOICHIRO" --memory --lsan --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py --driver "$driver" \
  --koichiro "$KIR_KOICHIRO" --memory --lsan --require-native-match --report build/native.json
```
