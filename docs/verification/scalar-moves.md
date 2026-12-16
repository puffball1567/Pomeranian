# Moving owners during explicit scalar allocation

2026-12-16 · [Language guide](../cpp-local-aliases.md#moving-existing-owners) ·
[Pomeranian](../../examples/scalar-moves/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-moves/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

The [isolated builds](scalar-moves/gate-change.json) used the same frontend
and Koichiro executable. The previous driver rejected all ten functions.
The updated driver accepted them individually and together. The compiler
still rejected [12 invalid programs](scalar-moves/negative.json) before
writing C++, including reuse after a failed replacement, consumption on
one branch, moving a field out of a record and missing deletion.

## Allocation failure

The [exhaustion test](../../kir/owned_arrays_growth_test.go) executes the
generated reserve, push and insert expressions against a C++20 vector
backed by a one-element buffer and a null upstream resource. With the
buffer full, all three valid growth requests return false. Each incoming
owner is consumed. The vector retains its original capacity, length and
payload. Clang and GCC passed at O2 with UBSan. The probe exercises the
exception handlers without exhausting system memory.

A separate matrix compiled insertion, layout, transfer and value access
with exceptions disabled. All 20 runs passed across GCC O0, GCC O2,
Clang O2, Valgrind and UBSan. Those runs exercise ordinary operations
and bounds checks. They do not force allocation failure.

## Results and generated code

The [ten functions](scalar-moves/moves.json) matched handwritten C++20
and independent integer calculations for 2,724 input pairs each, giving
27,240 results per implementation per profile. Clang 14 ran O0, O2,
O2 with `-fno-builtin`, ASan with UBSan and standalone LSan. Valgrind
3.18.1 checked both binaries built with `-fno-builtin`. No sanitizer or
Memcheck errors were reported.

The table shows unlinked function sizes in bytes, generated / handwritten.
The retained build uses `-O2 -DNDEBUG -fno-builtin`. An exact match requires
equal code bytes and relocation records.

| Function | O2 | Retained | Exact match |
| --- | ---: | ---: | --- |
| `moveBox` | 5 / 5 | 117 / 117 | O2 |
| `assignBox` | 8 / 8 | 173 / 173 | O2 |
| `replaceField` | 11 / 11 | 188 / 188 | O2 |
| `movePage` | 8 / 8 | 130 / 130 | O2 |
| `moveList` | 245 / 250 | 303 / 285 | Neither |
| `replaceItem` | 337 / 220 | 400 / 314 | Neither |
| `growList` | 803 / 910 | 883 / 982 | Neither |
| `insertItem` | 565 / 422 | 656 / 523 | Neither |
| `reorderList` | 407 / 1788 | 453 / 1856 | Neither |
| `drainList` | 366 / 565 | 449 / 615 | Neither |

- In the [staged initializer build](scalar-moves/before-initializer.json)
  the generated O2 `replaceField` retained two box allocations and
  occupied 108 bytes. Initializing fresh boxes directly in declaration
  order allowed Clang to eliminate both allocations. The input program
  and handwritten reference were unchanged.
- For the first four retained functions the text hashes agree. Cleanup
  relocations name different box or record destructors.
- The six vector cases differ in their instruction streams. For example,
  generated `reorderList` calls an out-of-line rotation implementation,
  while the handwritten caller contains the rotation. The generated
  `growList` retains an out-of-range helper. Caller sizes exclude callees.
  No elapsed times were measured.

## Regression scope

Across 91 functions, 247,884 values matched per implementation per
profile. Exact object matches totaled 78/91 at O2 and 70/91 in the retained
build. The [borrowing suite](scalar-moves/borrows.json) contributed 6/13
and 2/13 respectively. All 68 other functions matched in both profiles
across [fields](scalar-moves/fields.json), [bytes](scalar-moves/bytes.json),
[overflow](scalar-moves/overflow.json), [boundaries](scalar-moves/boundaries.json),
[transforms](scalar-moves/transforms.json), [bounded inputs](scalar-moves/bounded.json),
[arithmetic](scalar-moves/arithmetic.json), [bitwise operations](scalar-moves/bitwise.json),
[lifetimes](scalar-moves/lifetimes.json) and [loop exits](scalar-moves/loop-exits.json).
Each suite checked the same 20 invalid programs.

The separate [native suite](scalar-moves/native.json) matched 54,480 C++
results and 5,448 C import results per profile. All 20 native C++ entries
matched at O2 including the constants referenced by `oddSum`.

## Koichiro scope

The checks used Koichiro 0.4.4, release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
also reported 0.4.4. Its coverage reporting changes and local IR interchange
changes were reviewed separately from the release build.

Ownership, bounds and initialization checks preceded frontend compilation
in 12 groups of 21 translation units. The checker verified 20 of 105 modeled
memory functions. Group boundaries limit cross-unit visibility.

The comparison units also enabled reference checks. The new suite verified
10/16 modeled memory functions in generated C++ and 10/14 in handwritten
C++. Across the 12 scalar suites the counts were 94/103 and 92/97,
respectively, counting each translation unit separately. The final gates
reported zero Red findings and zero unsafe vouches. Some modeled functions
remain unverified.

## Reproduce

Place the matching frontend beside the driver. Standalone LSan requires
thread inspection.

```sh
set -e
driver=build/pomeranian/pomec
export KIR_KOICHIRO="$PWD/build/koichiro-v0.4.4/koichiro"
go test ./kir -count=1 -run '^Test(CPPScalar|OwnedArrayGrowthExhaustion)'
go test ./kir -count=1 \
  -run '^TestOwnedArray(Insert|Layout|Transfer|ValueAccess)NativeSafety$/^(O0|O2|ClangO2|Valgrind|UBSan)$'
for suite in moves borrows fields bytes overflow boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py --driver "$driver" \
    --koichiro "$KIR_KOICHIRO" --memory --lsan --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py --driver "$driver" \
  --koichiro "$KIR_KOICHIRO" --memory --lsan --require-native-match --report build/native.json
```
