# Shifts, division and remainder with bounded operands

2026-12-16 · [Pomeranian](../../examples/scalar-bounded/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-bounded/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Direct operators

The emitter checks the operand range before selecting a C++ operator.
These examples use unsigned 32-bit inputs.

```ts
const high = x >> (y & 31);
const window = (x >> (y % 29)) & 15;
const quotient = x / (y | 1);
const remainder = x % 7;
```

A constant shift count must be nonnegative and smaller than the operand
width. An AND mask can bound a signed or unsigned count. A remainder can
bound an unsigned count when its constant divisor is positive and at most
the width. Signed remainder can be negative. The checked shift helpers
handle counts outside these cases, including oversized counts.

Direct division and remainder require a nonzero literal representable at
the operand width, or an unsigned divisor with at least one bit forced
by a nonzero OR mask. Signed division and remainder by `-1` retain the
minimum-value handling. The [emitter tests](../../kir/emit_cpp_bounded_test.go)
check both paths, including literals that narrow to zero or `-1`.

## Two differences with allocation calls retained

The [object records](scalar-bounded/retained-changes.json) include the
initial expressions, function sizes, text digests and relocations.

* In `packByte`, Clang emitted a shift, AND and OR in a 59-byte function.
  Removing the intermediate cast on the AND allowed an AND and a scaled
  address calculation in 56 bytes. Removing only the shift cast left the
  difference in place.
* Applying the same rule to signed operations widened the instructions in
  `signedMask` to 64 bits because of a `255LL` literal. The function grew
  from 65 to 66 bytes. Preserving the signed intermediate restored the
  32-bit instructions and the original 65 bytes.

The emitter now defers the intermediate cast only between same-width
unsigned `&`, `|` and `^` operations. The outer expression restores the
declared width. Ordered calls retain their staging.

## Results

Clang 14 on Linux x86-64 produced identical unlinked function bodies for
all 23 functions at O2 and at O2 with `-fno-builtin` to retain allocation
and release calls. Comparisons include relocation targets, offsets and
decoded vector constants. No elapsed times were measured.

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Bounded operands](scalar-bounded/bounded.json) | 16,344 | 6/6 | 6/6 |
| [Arithmetic](scalar-bounded/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Bitwise operations](scalar-bounded/bitwise.json) | 8,172 | 3/3 | 3/3 |
| [Scalar lifetimes](scalar-bounded/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-bounded/loop-exits.json) | 8,172 | 3/3 | 3/3 |

All 62,652 results matched for each profile, using 2,724 input pairs per
function. The [separate native comparison](scalar-bounded/native.json)
matched 54,480 C++ results and 5,448 C import results per profile. All 20
C++ entries matched at O2 including the vector constants in `oddSum`.

Clang and GCC also passed the UBSan expression checks across all signed
and unsigned 8-bit input pairs and a seven-by-seven input matrix for each
wider type. These checks include expression types before assignment.

## Safety checks

Koichiro 0.4.4 ran before native compilation. The scalar suites enabled
ownership, bounds, initialization and reference checks. Each implementation
had 23 of 23 modeled memory functions verified. The harness confirmed
rejection of 16 invalid lifetime cases. The separate frontend check covered
252 translation units in 12 groups, with zero Red findings and 20 of 105
modeled memory functions verified. Group boundaries limit visibility across
translation units.

The release binary came from `c7d83e383290f446916c45ff8b383e33d7d84fb3`,
executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean checkout at `753a633fb86b90f8a18309693a18238fa058f076` also
reports 0.4.4. Its per-axis coverage and interchange reporting changes
were reviewed separately. All results here use the release binary.

The scalar suites passed O0, O2, retained O2, ASan with UBSan, standalone
LSan and Valgrind Memcheck with full leak checking. The native suite also
passed its sanitizer and Memcheck profiles.

## Reproduce

Place the matching frontend alongside the driver on a host that permits
standalone LSan to inspect threads.

```sh
set -e
for suite in bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver build/pomeranian/pomec --koichiro build/koichiro-v0.4.4/koichiro \
    --memory --lsan --require-object-match --suite "$suite" \
    --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver build/pomeranian/pomec --koichiro build/koichiro-v0.4.4/koichiro \
  --memory --lsan --require-native-match --report build/native.json
```
