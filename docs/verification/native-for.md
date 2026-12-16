# Native C++ generation for ordinary for loops

## Behavioral checks

The [source fixture](../../internal/cppfrontendtest/testdata/native_for/main.pome)
and [independent C++ implementation](../../internal/cppfrontendtest/testdata/native_for/reference.cpp)
cover a fixed-trip bit count, zero-trip loops, ordered updates, indexed
writes, shadowing, early exit and labeled control flow. The reference
uses `std::popcount` and computes the nested loop's contribution directly.

On Linux x86-64, `TestCPPFrontendNativeForDifferential` matched the reference
for all 768 input pairs (64 signed values × 12 bit patterns). Clang 14.0.0
and GCC 11.4.0 agreed on the reference. Generated code passed Clang at
`-O0` and `-O2`, GCC at `-O2`, ASan with UBSan at both Clang optimization
levels, and Valgrind 3.18.1 with full leak checking at both levels.
The sandbox blocked the LSan positive control under ptrace. A separate
unrestricted run detected the control's 32-byte leak and passed all 768
inputs of this fixture without a leak report. Other sandboxed LSan skips
are excluded from these results.

`TestCPPFrontendNativeForShape` checks that the KIR contains a scoped
initializer and a `for` with separate condition, updates and body. The
generated loop has no first-entry flag. Separate tests cover ownership
restoration on the update path, active union members across a continue,
call-depth checks inside updates, and freestanding iteration limits.
A condition that declares a binding uses a [separate lowering](for-decision.md).

## Static analysis

Koichiro 0.4.3, release revision
`c33e39689b158f3da297089602152d4f5363e67d`, executable SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
The positive control passed. File-scope ownership, bounds and initialization
checks covered 250 frontend translation units with 894 reported function-name
entries. The checker reported 103 memory functions, 26 verified, and zero Red.
The generated program and handwritten reference passed their pre-compilation
checks. These results apply to the tested code and checker configuration.

## Fixed-trip timing sample

The measured library function was compiled separately from the caller.

```ts
export c function accumulate(input: uint32): uint32 {
    let x = input;
    let total: uint32 = 0;
    for (let i: uint32 = 0; i < 32; i++) {
        total += x & 1;
        x >>= 1;
    }
    return total;
}
```

The C17 and C++20 references used the same shift-and-add loop on
`uint32_t`. Clang 14 compiled all variants at `-O2` without LTO. Each
sample accumulated the results of 3,000,000 calls into a 64-bit sum with
input `i * 2654435761u` for unsigned 32-bit indices starting at zero.
Variants ran in shuffled order on one logical CPU. The first round was
discarded. All variants returned the checksum 47,999,999.

| Variant | Median of 11 runs | Observed range |
| --- | ---: | ---: |
| Pomeranian v0.2.0 | 70.13 ms | 69.04–80.45 ms |
| Pomeranian with native for | 23.66 ms | 23.12–25.93 ms |
| C17 | 24.18 ms | 23.50–25.76 ms |
| C++20 | 23.82 ms | 23.25–24.50 ms |

The measured C ABI entry contained a two-byte jump to an internal function.
The [direct-entry verification](native-parity.md) covers its subsequent removal.
Its 310-byte implementation matched the C and C++ loop implementations
byte for byte in the object files. This measurement describes one workload
and toolchain. The regression tests check behavior and loop structure
without timing thresholds.
