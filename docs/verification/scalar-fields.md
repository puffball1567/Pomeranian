# Nested values across scalar deletion

2026-12-16 · [Pomeranian](../../examples/scalar-fields/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-fields/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Updating a row

```ts
export c function rowField(x: uint64_t, y: uint64_t): uint64_t {
  const word: CppPtr<uint64_t> = new uint64_t(x);
  let rows = [{value: word[0]}, {value: y}];
  const index = y & 1;
  rows[index].value += word[0];
  delete word;
  return rows[0].value ^ rows[1].value;
}
```

The [lifetime validator](../../kir/cpp_scalar_values.go) checks each
field of the root and each expression used to select or update a field.
The [KIR tests](../../kir/cpp_scalar_values_test.go) cover invalid
indices, calls that could throw during selection, foreign calls, local
aliases, missing release and use after release.

The [isolated builds](scalar-fields/gate-change.json) used the same
frontend and checker. The previous driver rejected all ten functions
during KIR validation. After enabling nested values, Koichiro reported
`LEAK` on the immediately invoked lambda used to copy a row in `copyRow`.
The diagnostic stopped compilation before execution. The emitter now
copies plain values directly for simple reads. Variable indices still
use checked access. Calls with observable effects retain ordered
evaluation. All ten functions passed the compilation gate.

The [evaluation order example](../../examples/scalar-fields/order.pome)
prints the row index, column index and assigned value once each, followed
by the result. It also modifies a row after taking a copy. [Clang and
GCC](scalar-fields/order.json) printed 1, 0, 37 and 42 at O0 and O2.
Koichiro verified 9 of 10 modeled memory functions in this standalone
program with zero Red findings.

## Comparisons

Clang 14 on Linux x86-64 compiled both implementations. Every function
received 2,724 input pairs. Each implementation matched all 185,232
expected results per profile. Profiles covered O0, O2, O2 with
`-fno-builtin`, ASan with UBSan, standalone LSan and Valgrind Memcheck
with full leak checking. The latter three also used `-fno-builtin`.
No memory errors or leaks were reported.

| Suite | Results per implementation per profile | O2 matches | O2 retaining allocations |
| --- | ---: | ---: | ---: |
| [Nested values](scalar-fields/fields.json) | 27,240 | 10/10 | 10/10 |
| [Byte order](scalar-fields/bytes.json) | 27,240 | 10/10 | 10/10 |
| [Overflow](scalar-fields/overflow.json) | 27,240 | 10/10 | 10/10 |
| [Integer boundaries](scalar-fields/boundaries.json) | 24,516 | 9/9 | 9/9 |
| [Transforms](scalar-fields/transforms.json) | 16,344 | 6/6 | 6/6 |
| [Bounded operands](scalar-fields/bounded.json) | 16,344 | 6/6 | 6/6 |
| [Arithmetic](scalar-fields/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Bitwise operations](scalar-fields/bitwise.json) | 8,172 | 3/3 | 3/3 |
| [Scalar lifetimes](scalar-fields/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-fields/loop-exits.json) | 8,172 | 3/3 | 3/3 |

Object comparisons cover unlinked function bytes, relocation records
and referenced constants. All ten new functions retained calls to
`operator new` and `operator delete` with `-fno-builtin`. No elapsed
times were measured.

The separate [native suite](scalar-fields/native.json) matched 54,480
C++ results and 5,448 C import results per profile. All 20 C++ entries
matched at O2 with the referenced constants included for `oddSum`.

## Checker scope

Koichiro checked ownership, bounds, initialization and references before
native compilation. It verified all 68 modeled memory functions in each
scalar implementation. The driver rejected 16 invalid lifetime cases
before emitting C++. The frontend check covered 252 translation units
in 12 groups of 21, with 20 of 105 modeled memory functions verified and
zero Red findings. Group boundaries limit cross-unit visibility.

Verification used Koichiro 0.4.4, release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Changes to per-axis coverage and local IR
interchange reader work were reviewed separately from the release build.

## Reproduce

Place the matching frontend beside the driver. Standalone LSan requires
thread inspection.

```sh
set -e
driver=build/pomeranian/pomec
checker="$PWD/build/koichiro-v0.4.4/koichiro"
KIR_KOICHIRO="$checker" go test ./kir -run '^TestCPPScalar' -count=1
for compiler in clang++ g++; do
  for level in 0 2; do
    "$driver" run -koichiro "$checker" -cxx "$compiler" -O "$level" \
      examples/scalar-fields/order.pome
  done
done
for suite in fields bytes overflow boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --require-object-match --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver "$driver" --koichiro "$checker" --memory --lsan \
  --require-native-match --report build/native.json
```
