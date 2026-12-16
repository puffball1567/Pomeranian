# Native parity by implementation language

The [20 scalar functions](../../examples/native-parity/kernels.pome) have
two handwritten C++20 implementations with separate roles.

- [reference.cpp](../../examples/native-parity/reference.cpp) follows the same
  operations, operand order and loop structure as the Pomeranian source.
  Only this file supplies the reference for machine-code comparisons.
- [expected.cpp](../../examples/native-parity/expected.cpp) supplies the
  expected values. It can use alternative algorithms and standard-library
  operations. Each result must agree across all three programs.

The `export c` declarations give the caller a stable ABI. Only tests that
actually import C implementations use a C reference.

## Results

The [verification report](native-paired-cpp.json) records the compiler,
frontend, checker, sources, inputs and output digests for each suite. The
`resultBaseline` and `machineCodeReference` fields identify the files
used for each comparison. The two suites use the
same 2,724 input rows, consisting of all pairs of 26 boundary values and 2,048
seeded pseudorandom pairs. Distinct counts account for argument widths and arity.

| Reference | Functions | Matching results per profile | Distinct function and argument combinations |
| --- | ---: | ---: | ---: |
| C++20 | 20 | 54,480 / 54,480 | 48,718 |
| C17 imports | 2 | 5,448 / 5,448 | 5,256 |

Each suite uses its handwritten result baseline at `-O0`. A cell counts
once regardless of how many implementations agree on that result.
The handwritten and generated code passed at `-O0` and `-O2`, with ASan
and UBSan together, and with standalone LSan. Valgrind 3.18.1 checked both
generated programs at `-O2` with full leak checking. The profiles reuse the
same inputs. The run used Linux x86-64 and Clang 14.0.0.

### Bit positions

At `-O2`, a separate check runs `firstBit` and `trailingBit` in each of
the three programs. For each index from 0 through 31 it sets only that
bit in one operand, then swaps the operands. Both functions must return
the index. Two zero operands must return 32. These 65 inputs are separate
from the counts in the table.

### C imports

The [C boundary fixture](../../examples/native-parity/c-imports.pome) imports
two functions with [explicit C linkage](../../examples/native-parity/c-bindings.json).
Clang compiles the [implementation](../../examples/native-parity/reference.c)
as C17. Only the generated program links that object. The runner verifies that
its generated object references the unmangled symbols `blend` and `wideMix`
at `-O2`. The [independent C program](../../examples/native-parity/c-expected.c)
calculates the expected values directly. This exercises 32-bit argument
reordering, 64-bit arithmetic and unsigned wraparound. The other functions
in the C translation unit do not count toward coverage.

The C suite compares results across the call boundary. It does not compare
the instructions of an external call with arithmetic inside a function.

## C++ machine code at `-O2`

| Comparison with C++20 | Equal | Different | Inconclusive |
| --- | ---: | ---: | ---: |
| Raw public entry | 19 | 0 | 1 |
| Raw implementation | 19 | 0 | 1 |
| Public entry including supported constant references | 20 | 0 | 0 |

Each raw comparison reads the complete ELF function range in `.text`.
The implementation check may follow a single two-byte or five-byte direct
relative jump occupying the entire entry and targeting an exact function
start. A relocation makes the raw comparison inconclusive.

For `oddSum`, the separate constant check compares all 187 bytes and the
targets of two RIP-relative `movdqa` loads. The relocation fields at offsets
55 and 63 refer to the 32-bit lanes `[0, 1, 2, 3]` and `[4, 4, 4, 4]`.
Only `R_X86_64_PC32` with addend −4 and aligned local symbols in a read-only,
relocation-free `.rodata.cst16` section qualify. Unsupported references
remain inconclusive.

The [previous C++ comparison](native-cpp-reference.json) used the same
file for both checks and found 15 matching entries. That file is preserved
byte for byte as `expected.cpp`. Comparing its object code again reproduced
the same five differences below. The compiler, generated C++, workload and
result hashes are unchanged. The change in match count comes from pairing
the same algorithms.

| Function | Paired implementation | Independent result implementation |
| --- | --- | --- |
| `cap` | Conditional expression | `std::min` |
| `distance` | Test `x > y` first | Test `x < y` first |
| `countDigits` | Increment before division | Increment after division |
| `firstBit` | Scan from the least significant bit and break on a difference | `std::countr_zero` |
| `wideAverage` | Bitwise average | Ordered arguments to `std::midpoint` |

The pairing also covers functions whose instructions already matched,
including `rotateWord` (two shifts and OR), `reverseBytesLoop` (four
iterations) and `oddSum` (one masked upper bound). The separate
`trailingBit` function pairs `countTrailingZeros` with `std::countr_zero`.
Both loop implementations of `firstBit` occupy 80 bytes. Both implementations
of `trailingBit` occupy 14 bytes.

The `accumulate` entry matches all 310 bytes of the C++ reference.
The [original record](native-parity.json) and [loop timings](native-for.md)
predate removal of a two-byte jump. The compiler retains private
implementations for boolean transport, internal calls, function references
and declared callback targets. Namespace wrappers that call public C
exports are subject to platform symbol interposition rules.

Code size and byte equality alone cannot establish runtime performance.

## Reproduction

Use a current build with the matching frontend beside `pomec`, Python 3,
Clang, GNU nm, objdump and objcopy. Run LSan outside ptrace.

```sh
python3 -B scripts/test_native_parity.py
python3 -B scripts/verify-native-parity.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.3/koichiro \
  --memory --lsan --require-native-match \
  --require-body accumulate --require-entry accumulate \
  --report build/native-parity.json
```

The standard workflow runs both suites at both optimization levels.
A missing function, input row, result column, C import or differing result
fails the run. Each suite links the same generated caller separately with
each implementation without LTO.

On a pinned toolchain, repeat `--require-body` and `--require-entry` for
selected C++ comparisons. Both reject inconclusive raw comparisons.
`--require-native-match` checks every C++ entry including supported vector
loads. Neither C nor the alternative result implementation can satisfy it.
The runner writes the requested report before enforcing these optional checks.

## Checker identity

Koichiro 0.4.3 release revision
`c33e39689b158f3da297089602152d4f5363e67d`, SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
The positive control passed and 250 frontend translation units had zero Red
findings. Before compilation, file-scope ownership, bounds and initialization
checks covered both generated programs, both callers, both C++ references,
the C result reference and the imported C implementation. All eight reports
had zero findings and zero unsafe vouches.
