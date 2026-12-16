# Bit and byte reversal with scalar allocations

2026-12-16 · [Pomeranian](../../examples/scalar-transforms/kernels.pome) ·
[Handwritten Clang C++20](../../examples/scalar-transforms/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Generated operations

```ts
export c function flipWord(x: uint64_t, y: uint64_t): uint64_t {
  const word: CppPtr<uint32_t> = new uint32_t((x ^ y) as uint32_t);
  const result = reverseBits(word[0]);
  delete word;
  return result as uint64_t;
}
```

For a fixed unsigned width, the generated C++ checks for the corresponding
bit reversal or byte swap intrinsic with `__has_builtin`. A byte swap on
an 8-bit value just evaluates the input once. Generic words and compilers
without the intrinsic use [C++20 mask and shift operations](../../kir/runtime_bit_reversal_cpp.go).
This implementation swaps adjacent groups in at most six stages.

`rotateLeft` and `rotateRight` use `std::rotl` and `std::rotr`. Both
reduce the count modulo the word width before converting it to `int`.
For example, a negative count rotates in the opposite direction. If the
count expression can change the input, the emitter saves the value first.
`bitFloor`, `bitWidth` and `hasSingleBit` use direct standard library calls.
`bitCeil` retains the overflow check before calling `std::bit_ceil`.

## Allocation lifetime and checker results

The [isolated emission checks](scalar-transforms/gate-change.json) passed
each exported function separately to two driver builds with the same
frontend and Koichiro. The earlier driver emitted immediately invoked
lambdas inside the allocation lifetime. Koichiro reported `LEAK` in all
six cases and blocked emission. Those cases never ran with the earlier
driver, so the diagnostic alone establishes no runtime leak.

The revised driver passed all six cases with the original `new` and
`delete` locations. The complete scalar suites enabled ownership,
bounds, initialization and reference checks before native compilation.
Koichiro verified all 29 modeled memory functions in each implementation.
The harness also rejected 16 invalid lifetime cases.

The frontend check covered 252 translation units in 12 groups. It reported
zero Red findings and classified 20 of 105 modeled memory functions as
verified. Group boundaries limit visibility across translation units.

Koichiro 0.4.4 came from release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean comparison checkout at `753a633fb86b90f8a18309693a18238fa058f076`
also reports 0.4.4. Its changes to per-axis coverage and interchange
reporting were reviewed separately. All measurements use the release binary.

## Object comparison

Clang 14 on Linux x86-64 matched the handwritten reference at O2 with
both the portable implementation and direct intrinsic calls. With
`-fno-builtin` retaining allocation and release calls, four bodies differed.
The [controlled comparisons](scalar-transforms/retained-controls.json)
record the unlinked text digests, relocations and sizes in bytes.

| Function | Portable C++20 | Intrinsic in template | Direct intrinsic | Handwritten |
| --- | ---: | ---: | ---: | ---: |
| `flipWord` | 115 | 115 | 109 | 109 |
| `flipWide` | 139 | 139 | 136 | 136 |
| `swapHalf` | 57 | 57 | 57 | 57 |
| `swapWide` | 56 | 56 | 56 | 56 |

For `swapWide`, the compiler scheduled the byte swap before the delete
call in the portable case and after it in the handwritten reference.
Both occupied 56 bytes. The direct intrinsic matched the reference
including the relocation offset. No elapsed times were measured.

## Regression results

Each function received 2,724 input pairs. The comparison includes
function-relative relocations and decoded vector constants.

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Transforms](scalar-transforms/transforms.json) | 16,344 | 6/6 | 6/6 |
| [Bounded operands](scalar-transforms/bounded.json) | 16,344 | 6/6 | 6/6 |
| [Arithmetic](scalar-transforms/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Bitwise operations](scalar-transforms/bitwise.json) | 8,172 | 3/3 | 3/3 |
| [Scalar lifetimes](scalar-transforms/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-transforms/loop-exits.json) | 8,172 | 3/3 | 3/3 |

All 78,996 scalar results matched per profile. The six suites passed O0,
O2, retained O2, ASan with UBSan, standalone LSan and Valgrind Memcheck
with full leak checking. The [native comparison](scalar-transforms/native.json)
matched 54,480 C++ and 5,448 C import results per profile and all 20 C++
entries at O2, including the constants used by `oddSum`.

Clang and GCC passed the [reversal tests](../../kir/bit_reversal_cpp_test.go)
with UBSan. The selected implementation and portable template were both
compared with independent loops over every 8-bit and 16-bit word, plus
single bits, their complements and 4,096 generated values per wider type.
The [adapted LLVM cases](llvm-bit-parity.md) passed
[2,021,348 checks per profile](scalar-transforms/llvm-bits.json), with
168 constant evaluations and 24 rejected inputs.

## Reproduce

Place the matching frontend alongside the driver. The handwritten reference
uses Clang reversal intrinsics. Standalone LSan requires thread inspection.

```sh
set -e
driver=build/pomeranian/pomec
checker=build/koichiro-v0.4.4/koichiro
for suite in transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --require-object-match --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver "$driver" --koichiro "$checker" --memory --lsan \
  --require-native-match --report build/native.json
python3 -B scripts/verify_llvm_bits.py \
  --driver "$driver" --koichiro "$checker" --memory --lsan \
  --report build/llvm-bits.json
```
