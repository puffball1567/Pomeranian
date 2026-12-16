# Borrowing storage during explicit scalar allocation

2026-12-16 · [Language guide](../cpp-local-aliases.md#borrowing-existing-storage) ·
[Pomeranian](../../examples/scalar-borrows/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-borrows/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Source behavior

The [isolated builds](scalar-borrows/gate-change.json) used one frontend
and checker with two driver builds. The earlier KIR validator rejected
all 13 examples. The updated driver accepted them individually and together.

```ts
export c function sampleOr(x: uint64_t, y: uint64_t): uint64_t {
  const samples: Array<uint64_t> = [x, y];
  const word: CppPtr<uint64_t> = new uint64_t(y & 3);
  const value = samples.readOr(word[0], x ^ y);
  delete word;
  return value;
}
```

The receiver stays in place. The expression returns a scalar copy, so
`delete` cannot invalidate it. A failed boxed write leaves both elements
unchanged. The [evaluation order example](../../examples/scalar-borrows/order.pome)
checks a successful read with an observable fallback, packed booleans,
negative indices, capacity and length. [Clang and GCC](scalar-borrows/order.json)
printed 10, 20, 1, 99 and 42 at O0 and O2. Both the index and fallback
ran once in source order.

The [original rejections](scalar-borrows/negative.json) included moving an owner,
copying or growing a vector, replacing an owning field, a temporary vector,
access after deletion and a missing release. Each failed before C++ output in that build. See the later
[owner transfer checks](scalar-moves.md) for supported moves and growth.
The common comparison harness checks 20 invalid lifetimes, including
read, write and borrow after deletion. These sets overlap.

## Execution and memory checks

Each of the 13 functions received 2,724 pairs of 64-bit inputs. The
[Clang 14 runs](scalar-borrows/borrows.json) matched all 35,412 expected
values per implementation and profile at O0, O2, O2 with `-fno-builtin`,
ASan with UBSan, standalone LSan and Valgrind Memcheck. The last three
profiles kept allocation and release calls with `-fno-builtin`.
No memory errors or leaks were reported. [GCC 11.4](scalar-borrows/gcc.json)
matched the same results at O0, O2 and O2 with `-fno-builtin`.

The [bounds tests](../../kir/dynamic_literal_cpp_test.go) check all signed
and unsigned 8-bit indices and 64-bit extremes at lengths 0 through 65.
[Boxed array tests](../../kir/owned_arrays_value_access_native_test.go)
also check that reads preserve payloads, capacity and element identity.

## Object comparisons

On Linux x86-64, the comparison covers unlinked Clang function bodies,
relocation targets and referenced constants. The retained profile uses
O2 with `-fno-builtin`. An exact match requires the relocation records
to agree as well as the instructions. Function sizes exclude callees.

| Function | O2 bytes, generated / C++ | Retained bytes, generated / C++ | Exact match |
| --- | ---: | ---: | --- |
| `addBox` | 5 / 5 | 117 / 117 | O2 |
| `updateCounter` | 14 / 14 | 122 / 122 | O2 |
| `copySibling` | 8 / 8 | 130 / 130 | O2 |
| `countSamples` | 58 / 58 | 100 / 100 | Both |
| `readSample` | 83 / 74 | 135 / 116 | Neither |
| `readSigned` | 80 / 70 | 132 / 112 | Neither |
| `readField` | 63 / 63 | 137 / 105 | O2 |
| `readBoxed` | 267 / 143 | 325 / 192 | Neither |
| `writeBoxed` | 291 / 176 | 376 / 243 | Neither |
| `writeField` | 253 / 171 | 327 / 221 | Neither |
| `sampleOr` | 74 / 74 | 116 / 116 | Both |
| `relativeSample` | 81 / 81 | 123 / 123 | Neither |
| `relativeBoxed` | 278 / 159 | 336 / 208 | Neither |

- The retained `addBox` text bytes match. Exceptional cleanup targets
  the generated box destructor and the C++ unique pointer destructor,
  respectively. The two record cases also have distinct cleanup targets.
- `readSample` and `readSigned` carry a checked result across deletion.
  The C++ reference selects the fallback before deletion. The generated
  O2 code for `readSample` still has an extra comparison and conditional
  move. `sampleOr` expresses the selection at the read site and matches
  in both profiles.
- The retained `readField` materializes record storage on the stack.
  The boxed array comparisons include a shared `counters` factory in
  handwritten C++. Clang inlined the corresponding generated construction
  into each caller. Comparing caller sizes alone omits the factory cost.
- The [earlier relative-index calculation](scalar-borrows/before-relative.json)
  and [shared calculation](scalar-borrows/borrows.json) use identical
  example and reference sources. Unsigned addition handles the full
  signed index range. O2 body sizes fell from 102 to 81 bytes for
  `relativeSample` and from 296 to 278 for `relativeBoxed`. The generated
  signed-index adjustment uses a shift and address calculation where the
  reference uses a sign test and conditional move.

No elapsed times were measured.

## Regression scope

The prior 68 functions retained exact matches under both optimization
profiles. Their reports cover [nested fields](scalar-borrows/fields.json),
[byte order](scalar-borrows/bytes.json), [overflow](scalar-borrows/overflow.json),
[boundaries](scalar-borrows/boundaries.json), [transforms](scalar-borrows/transforms.json),
[bounded inputs](scalar-borrows/bounded.json), [arithmetic](scalar-borrows/arithmetic.json),
[bitwise operations](scalar-borrows/bitwise.json), [lifetimes](scalar-borrows/lifetimes.json)
and [loop exits](scalar-borrows/loop-exits.json). Across all 81 functions,
220,644 values matched per implementation per profile. Exact object
matches totaled 74/81 at O2 and 70/81 with allocations retained.

The [native comparison](scalar-borrows/native.json) matched 54,480 C++
results and 5,448 C import results per profile. All 20 native C++ entries
matched at O2, including the constants referenced by `oddSum`.

## Koichiro scope

The verification used Koichiro 0.4.4 from release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. The changes to coverage reporting and local
IR interchange work were reviewed separately from the release executable.

The frontend passed ownership, bounds and initialization checks before
compilation in 12 groups of 21 translation units. The changed group
was checked again before recompilation. The checker verified 20 of 105
modeled memory functions. Group boundaries limit cross-unit visibility.

The comparison units also enabled reference checks. The new suite had
16/19 modeled memory functions verified in generated C++ and 14/15
in handwritten C++. Totals across 11 suites were 84/87 and 82/83,
respectively, counting functions per translation unit. Zero Red findings
and zero unsafe vouches passed the gate. Verification counts include
support code and leave some functions unverified.

## Reproduce

Place the matching frontend beside the driver. Standalone LSan requires
thread inspection.

```sh
set -e
driver=build/pomeranian/pomec
checker="$PWD/build/koichiro-v0.4.4/koichiro"
KIR_KOICHIRO="$checker" go test ./kir -count=1 \
  -run '^Test(CPPScalarBorrow|CPPDynamic|DynamicArrayStaging|SequenceAccess)'
for compiler in clang++ g++; do
  for level in 0 2; do
    "$driver" run -koichiro "$checker" -cxx "$compiler" -O "$level" \
      examples/scalar-borrows/order.pome
  done
done
python3 -B scripts/verify-scalar-lifetimes.py --driver "$driver" \
  --koichiro "$checker" --memory --lsan --suite borrows --report build/borrows.json
for suite in fields bytes overflow boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --require-object-match --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py --driver "$driver" \
  --koichiro "$checker" --memory --lsan --require-native-match --report build/native.json
```
