# LLVM test correspondence for fixed-width bit operations

The first inventory covers 11 libc++ C++20 operations and one Clang file
for shift diagnostics. Each row below has a local executable check. The
[upstream inventory](../../examples/llvm-bit-parity/tests.json) records paths
and SHA-256 values from LLVM tag `llvmorg-14.0.0`. All 12 file hashes were
checked for the [recorded run](llvm-bit-parity.json).

The tests use original [Pomeranian](../../examples/llvm-bit-parity/bits.pome)
and [handwritten C++20](../../examples/llvm-bit-parity/reference.cpp)
programs. The host was Linux x86-64 with Clang 14.0.0 and libstdc++.
LLVM's tests supplied the boundary and rejection criteria. The counts below
describe the local programs. They do not measure passes in LLVM's own test
runner or coverage of the full C++ standard.

## Selected test matrix

Each libc++ row checks runtime values, rejects signed integer and boolean
inputs, and retains the width of the unsigned operand. For counts the
Pomeranian result is `int64_t`, while the standard count operations return
`int`. The tests compare values after widening. The exported C ABI represents
the result of `hasSingleBit` as a byte.

| Upstream test | Pomeranian operation | Local checks per profile |
| --- | --- | ---: |
| [countl_zero.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.count/countl_zero.pass.cpp) | `countLeadingZeros` | 66,272 |
| [countr_zero.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.count/countr_zero.pass.cpp) | `countTrailingZeros` | 66,272 |
| [countl_one.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.count/countl_one.pass.cpp) | `countLeadingOnes` | 66,272 |
| [countr_one.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.count/countr_one.pass.cpp) | `countTrailingOnes` | 66,272 |
| [popcount.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.count/popcount.pass.cpp) | `popcount` | 66,272 |
| [has_single_bit.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bit.pow.two/has_single_bit.pass.cpp) | `hasSingleBit` | 66,272 |
| [bit_floor.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bit.pow.two/bit_floor.pass.cpp) | `bitFloor` | 66,272 |
| [bit_ceil.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bit.pow.two/bit_ceil.pass.cpp) | `bitCeil` | 33,188 |
| [bit_width.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bit.pow.two/bit_width.pass.cpp) | `bitWidth` | 66,272 |
| [rotl.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.rot/rotl.pass.cpp) | `rotateLeft` | 530,176 |
| [rotr.pass.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/libcxx/test/std/numerics/bit/bitops.rot/rotr.pass.cpp) | `rotateRight` | 530,176 |
| [shift.cpp](https://github.com/llvm/llvm-project/blob/llvmorg-14.0.0/clang/test/SemaCXX/shift.cpp) | `<<` and `>>` | 397,632 |
| **Total** | | **2,021,348** |

## Inputs and limits

| Unsigned width | Input rows | Value comparisons per profile |
| ---: | ---: | ---: |
| 8 | 256 | 7,809 |
| 16 | 65,536 | 1,998,849 |
| 32 | 160 | 4,897 |
| 64 | 320 | 9,793 |

The two smaller widths cover every input value. For each bit position
in the larger widths, the driver constructs a power of two, its neighbors,
its complement and a mask with low bits cleared. Some rows repeat values.
Each row checks eight unary operations, both rotations at eight distances
and both shifts at three legal distances. `bitCeil` is checked only when
the next power of two is representable. The same inputs run in each profile.

- Rotation distances include negative counts and magnitudes at and beyond
  the operand width. Ordinary shifts use 0, 1 and width minus one.
- The Clang file tests warnings for invalid shift counts. Pomeranian rejects
  negative constant shifts. Unsigned shifts by the operand width fold to
  zero in Pomeranian. These cases never execute an undefined C++ shift.
- The frontend rejected 22 invalid library arguments and two negative
  constant shifts with the expected diagnostic category.
- A separate check verified 168 KIR constants. Five count operations use
  eight inputs at four widths. Eight more cases cover oversized shifts.
  The count expectations are derived from the binary digits of each input.
- Remaining scope includes 128-bit integers, the full overload and
  invocability matrix, native enum extensions, all C++ diagnostic modes,
  vector shifts, and binary instruction comparisons for these functions.
  The [native code suite](native-parity.md) measures a separate workload.

## Verification

The value checks passed at `-O0` and `-O2`, with ASan and UBSan together,
with standalone LSan, and under Valgrind Memcheck. The latter three profiles
used `-O2`. Each profile performed 2,021,348 comparisons.

Koichiro 0.4.3 release revision
`c33e39689b158f3da297089602152d4f5363e67d`, executable SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
The positive control passed. The frontend reported zero Red findings across
250 translation units and 895 function-name entries. File-scope ownership,
bounds and initialization checks ran before compiling both programs at
each width. All eight reports had zero findings and zero unsafe vouches.
The reports contain no modeled memory functions for these scalar programs.

## Reproduction

Use a matching frontend beside the driver. The normal workflow command
suite runs the value and frontend checks offline. For a standalone run with
the upstream hashes and memory checks, use a checkout of the pinned LLVM
revision and run outside ptrace.

```sh
python3 -B scripts/verify_llvm_bits.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.3/koichiro \
  --llvm-source /path/to/llvm-project \
  --memory --lsan --report build/llvm-bit-parity.json
```

Omit `--llvm-source` to run without an upstream checkout. The report records
whether upstream hashes were checked. A mismatch stops verification.
