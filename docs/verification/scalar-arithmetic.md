# Fixed-width arithmetic and scalar lifetimes

2026-12-15 · [Pomeranian](../../examples/scalar-arithmetic/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-arithmetic/reference.cpp) ·
[Independent arithmetic](../../scripts/scalar_lifetime_cases.py)

## Integer promotions

The emitter uses C++ operators for fixed-width integer addition, subtraction,
multiplication and negation. It converts operands to an unsigned working type
at least as wide as `unsigned int` and restores the declared result type
before the next operation. Generic arithmetic retains its helpers. Division,
remainder and shifts retain their checks.

For example, `word[0] *= y as uint16_t` can multiply two values of 65,535.
On this target C++ promotes two 16-bit operands to signed `int`. The product
exceeds its range. Performing the multiplication in the unsigned working type
and narrowing to 16 bits gives 1. Signed negation uses unsigned subtraction
from zero, including when the operand is the minimum signed value.

The [expression tests](../../kir/emit_cpp_arithmetic_test.go) check result
types before assignment and compare values with independent unsigned 64-bit
calculations. Clang and GCC passed with UBSan for every pair of 8-bit inputs
and a seven-by-seven matrix of boundary values and bit patterns for each
wider type. Separate tests check single evaluation and ordering of calls.

## Handwritten comparisons

Clang 14 on Linux x86-64 produced the same unlinked function bodies for
both implementations. The comparison includes relocation offsets, targets
and decoded vector constants. The retained build uses `-O2 -fno-builtin`
to keep allocation and release calls. Sizes in bytes are shown for both
implementations together.

| [Arithmetic cases](scalar-arithmetic/arithmetic.json) | Operation | O2 | Retained |
| --- | --- | ---: | ---: |
| `narrowProduct` | Unsigned 16-bit multiplication | 7 | 54 |
| `signedDelta` | Signed byte subtraction followed by widening | 10 | 57 |
| `reverseBalance` | Signed 64-bit addition and negation | 8 | 56 |
| `accumulateWords` | Multiply and add four words into a 32-bit accumulator | 59 | 111 |

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Arithmetic](scalar-arithmetic/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Scalar lifetimes](scalar-arithmetic/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-arithmetic/loop-exits.json) | 8,172 | 3/3 | 3/3 |
| [Bitwise operations](scalar-arithmetic/bitwise.json) | 8,172 | 3/3 | 3/3 |

All 46,308 results matched for each profile, with 2,724 input pairs
per function. The 13 functions from the [previous run](scalar-bitwise.md)
kept their body sizes in both optimized builds. These are object comparisons.
Elapsed time and final link addresses were outside the measurement.

The [native parity run](scalar-arithmetic/native.json) matched 54,480 C++
and 5,448 C import results per profile. At O2, 19 entries matched directly.
The byte-only check leaves `oddSum` unclassified because it references two
vectors at instruction offsets 55 and 63. Both 187-byte bodies, their
relocations and the two loaded constants matched. Including these constants
gave 20 matching entries, zero differences and zero unclassified entries.

## Safety checks

Koichiro 0.4.4 ran before native compilation. Ownership, bounds,
initialization and reference checks covered the scalar suites. Koichiro
verified all 17 modeled memory functions in each implementation. The suites
also rejected 16 invalid lifetime cases. The frontend check ran separately
in 12 groups covering 252 translation units, with zero Red findings and
20 of 105 modeled memory functions verified. Group boundaries limit visibility
across translation units.

The verified release revision was `c7d83e383290f446916c45ff8b383e33d7d84fb3`,
with executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean comparison checkout at `753a633fb86b90f8a18309693a18238fa058f076`
also reported 0.4.4. Its per-axis coverage and interchange reporting changes
were reviewed separately. The measurements use the release binary.

The four scalar suites passed O0, O2, retained O2, ASan with UBSan,
standalone LSan and Valgrind Memcheck with full leak checking. The native
parity suite passed its O0, O2, sanitizer and Memcheck profiles.

## Reproduce

Use a matching frontend alongside the driver on a host that allows
standalone LSan to inspect threads.

```sh
set -e
for suite in arithmetic lifetimes loop-exits bitwise; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver build/pomeranian/pomec --koichiro build/koichiro-v0.4.4/koichiro \
    --memory --lsan --require-object-match --suite "$suite" \
    --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver build/pomeranian/pomec --koichiro build/koichiro-v0.4.4/koichiro \
  --memory --lsan --require-native-match --report build/native.json
```
