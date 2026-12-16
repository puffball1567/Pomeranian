# Overflow arithmetic with explicit allocation and release

2026-12-16 · [Pomeranian](../../examples/scalar-overflow/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-overflow/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Checked and saturating results

```ts
export c function allocationSize(x: uint64_t, y: uint64_t): uint64_t {
  const count: CppPtr<uint64_t> = new uint64_t(x);
  const bytes = checkedMul(count[0], y);
  const total = checkedAdd(bytes.value, 64);
  delete count;
  return bytes.overflow || total.overflow ? 0 : total.value;
}
```

Both operations return a wrapped value and an overflow flag. The function
uses the two flags after releasing the input and returns zero if either
operation overflowed. The other checked examples encode the flag one bit
above the payload so both fields can be compared in one result. Six more
functions exercise signed and unsigned saturating addition, subtraction and
multiplication.

The [isolated compilation checks](scalar-overflow/gate-change.json) used
the same frontend and checker with two driver builds. The previous driver
emitted immediately invoked lambdas inside the allocation lifetime.
Koichiro reported `LEAK` and blocked all ten functions before execution.
These diagnostics alone do not establish a runtime leak.

The current driver initializes local checked results with a native
overflow intrinsic and a separate scalar for the wrapped value. Unsigned
saturation uses the same intrinsic and selects zero or the type maximum
on overflow. A shared template handles signed saturation, generic types
and nested expressions. A single braced argument copies operands in source
order. The [observable call sequence](../../examples/scalar-overflow/order.pome)
matched [under Clang and GCC at O0 and O2](scalar-overflow/order.json).

## Investigating differences

An initial handwritten `allocationSize` used the `int` literal `64` as
the second argument to `__builtin_add_overflow`. Pomeranian inferred
`uint64_t` from the first operand. Using `uint64_t{64}` in C++ preserved
the expected values and reduced the reference from 44 to 26 bytes at O2
and from 95 to 77 bytes with allocation calls retained.

With operand types aligned, a version using a helper call for every
operation matched all ten reference bodies at O2. Five differed with
`-O2 -fno-builtin`. The [object comparison](scalar-overflow/lowering.json)
records these byte counts and function-relative relocations.

| Retained function | Helper call | Final | Handwritten |
| --- | ---: | ---: | ---: |
| `addByte` | 68 | 68 | 68 |
| `subtractHalf` | 70 | 70 | 70 |
| `addLimit` | 63 | 61 | 61 |
| `subtractLimit` | 59 | 56 | 56 |
| `multiplyLimit` | 69 | 64 | 64 |

Equal size alone does not imply equal code. For example, the helper
version of `addByte` extended the byte before calling `delete`. The
reference extended it after the call. Direct local initialization and
typed constant bounds matched the reference in both profiles. This
comparison uses Clang 14 on Linux x86-64. It measures no elapsed times.

## Regression coverage

The [width tests](../../kir/emit_cpp_overflow_test.go) use an independent
[128-bit calculation](../../kir/testdata/overflow_cpp20.cpp) and run with
UBSan under Clang and GCC. Each 8-bit type covers all 65,536 input pairs.
Each wider type covers 49 pairs. Unsigned subtraction uses a signed
intermediate to detect underflow. Unsigned multiplication uses the full
unsigned 128-bit range.

Each scalar function received 2,724 pairs. Both implementations matched
130,752 expected values per profile across the eight suites. All passed O0,
O2, retained O2, ASan with UBSan, standalone LSan and Valgrind Memcheck
with full leak checking. The last three retain allocation and release calls.

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Overflow arithmetic](scalar-overflow/overflow.json) | 27,240 | 10/10 | 10/10 |
| [Integer boundaries](scalar-overflow/boundaries.json) | 24,516 | 9/9 | 9/9 |
| [Transforms](scalar-overflow/transforms.json) | 16,344 | 6/6 | 6/6 |
| [Bounded operands](scalar-overflow/bounded.json) | 16,344 | 6/6 | 6/6 |
| [Arithmetic](scalar-overflow/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Bitwise operations](scalar-overflow/bitwise.json) | 8,172 | 3/3 | 3/3 |
| [Scalar lifetimes](scalar-overflow/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-overflow/loop-exits.json) | 8,172 | 3/3 | 3/3 |

The [native comparison](scalar-overflow/native.json) matched 54,480 C++
and 5,448 C import results per profile. All 20 C++ entries matched at O2
when including the referenced constants used by `oddSum`.

## Checker scope

Before native compilation, Koichiro checked ownership, bounds, initialization
and references. It verified all 48 modeled memory functions in each scalar
implementation. The harness also rejected 16 invalid lifetime cases.
The separate frontend gate checked 252 translation units in 12 groups of
21, with zero Red findings and 20 of 105 modeled memory functions verified.
Group boundaries limit cross-unit visibility.

The release checker was Koichiro 0.4.4 at
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Changes to per-axis coverage and interchange
accounting were reviewed separately. All comparisons used the release binary.

## Reproduce

Place the matching frontend beside the driver. Standalone LSan requires
thread inspection. The call sequence should print 50, 5, 1, 3, 48, 2, 4,
7 and 42 on separate lines.

```sh
set -e
driver=build/pomeranian/pomec
checker="$PWD/build/koichiro-v0.4.4/koichiro"
KIR_KOICHIRO="$checker" go test ./kir -run '^TestCPPOverflow' -count=1
for compiler in clang++ g++; do
  for level in 0 2; do
    "$driver" run -koichiro "$checker" -cxx "$compiler" -O "$level" \
      examples/scalar-overflow/order.pome
  done
done
for suite in overflow boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --require-object-match --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver "$driver" --koichiro "$checker" --memory --lsan \
  --require-native-match --report build/native.json
```
