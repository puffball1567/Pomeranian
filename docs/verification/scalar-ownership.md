# Matched scalar ownership benchmarks

[Measurement index](performance.md) · [Raw samples, object data and source hashes](scalar-ownership.json)

## 2026-12-15

Clang 14 emitted the same function bytes for each matched pair.
At O2 each function reduced to the same eight bytes as value addition.
With allocations retained, the Box pair occupied 62 bytes each and the
explicit allocation pair occupied 58 bytes each. The unlinked function
bytes and function-relative relocation records match within each pair.
This comparison does not inspect allocator internals or equate entire binaries.

Linux x86-64, AMD Ryzen 5 5600H, logical CPU 10, C++20 with libstdc++.
Each row summarizes 20 paired batches of 4,194,304 calls per side.
The host was busy. Process CPU time excludes time waiting to run.
Elapsed time includes that wait. The ratios divide Pomeranian time by
handwritten C++ time within each pair. The median of those ratios can
differ from the ratio of the two individual medians. MAD denotes the median
absolute deviation of the paired ratios.

### Process CPU time

| Profile | Pomeranian | Handwritten C++ | Pomeranian ns/call | C++ ns/call | Paired ratio | Ratio MAD |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| O2 | `Box` | `unique_ptr` | 6.360 | 6.310 | 1.0119 | 0.0589 |
| O2 | `new/delete` | `new/delete` | 4.141 | 4.304 | 1.0004 | 0.0423 |
| O2 -fno-builtin | `Box` | `unique_ptr` | 57.008 | 56.828 | 1.0020 | 0.1417 |
| O2 -fno-builtin | `new/delete` | `new/delete` | 51.693 | 53.399 | 0.9897 | 0.0458 |

### Elapsed time

| Profile | Pomeranian | Handwritten C++ | Pomeranian ns/call | C++ ns/call | Paired ratio | Ratio MAD |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| O2 | `Box` | `unique_ptr` | 6.560 | 6.623 | 1.0361 | 0.0593 |
| O2 | `new/delete` | `new/delete` | 4.356 | 4.647 | 0.9968 | 0.0726 |
| O2 -fno-builtin | `Box` | `unique_ptr` | 57.034 | 57.559 | 1.0142 | 0.1551 |
| O2 -fno-builtin | `new/delete` | `new/delete` | 51.999 | 53.398 | 0.9932 | 0.0676 |

The identical code and the variation between samples do not support
a general speed ranking. These small functions hold one scalar locally
and do not measure escaping allocations or container growth.

## Verification

- All 20,480 results per implementation and profile matched the independent
  expectations. Each retained ownership kernel allocated 32,768 additional
  bytes in 4,096 blocks for the extra batch. Valgrind DHAT recorded zero live
  bytes at process exit. At O2 the measured allocation delta was zero.
- Before native compilation, Koichiro enabled file-wide ownership, bounds,
  initialization and reference checks on the generated translation unit,
  handwritten implementation and shared runner. It verified 16/16 modeled
  memory functions in the generated unit and 4/4 in the reference. The
  runner had none. No findings or unsafe vouches were reported.
- The frontend passed the checker positive control and all 252 units
  passed ownership, bounds and initialization checks with zero Red findings.
  The checker classified 26 of 105 memory functions as verified.
- Koichiro 0.4.4 release commit `c7d83e383290f446916c45ff8b383e33d7d84fb3`,
  SHA-256 `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
  The separately reviewed checkout at `54e4a134d3649c9085627cf2dab3eb0fce40be8d`
  included additional reporting by analysis axis.
- Valgrind Memcheck ran at O2 and with allocation retention. ASan with
  UBSan and standalone LSan ran separately with `-O2 -fno-builtin`.
  All checks passed. Timing used uninstrumented executables. The frontend
  was built at O0 for this run and was outside every timed region.

## What each pair measures

The [Pomeranian kernels](../../examples/api-cost/kernels.pome) and
[handwritten C++20](../../examples/api-cost/reference.cpp) each compute
`(x + a + b) mod 2^64`. Each allocation has a corresponding release
before the function returns. The two rows have different failure contracts.

| Kernel | Pomeranian | Handwritten C++ | Allocation failure |
| --- | --- | --- | --- |
| `boxTotal` | `box(x)`, two mutable borrows, a read and a consuming `@frees` call | `std::unique_ptr<uint64_t>` with `new (std::nothrow)`, two mutable borrows, a read, move into a helper and delete the released pointer | Check for null and trap |
| `rawTotal` | `new uint64_t(x)`, two calls borrowing `counter[0]`, a read and `delete counter` | `new uint64_t(x)`, two calls borrowing `*counter`, a read and `delete counter` | An exception escaping the nonthrowing function terminates the process |

Only successful allocations are exercised. See the
[explicit allocation profile](../cpp-local-aliases.md#explicit-scalar-allocation)
for the lifetime restrictions. The [earlier benchmark](api-cost.md)
compared a Box against a raw allocation, so its timing serves a different purpose.

## Measurement conditions

The [common runner](../../examples/api-cost/runner.cpp) checks 512 boundary
triples and 3,584 deterministic pseudorandom triples. All five operations
are compared with independent Python calculations for every input.
Each batch warms up once and checks both the warm-up and timed checksums.
Timing includes reading inputs, calling the kernel and accumulating the
result. The implementation that runs first alternates within each workload.

Both implementations use the same Clang 14 C++20 flags, non-PIE linking
and no LTO. The second profile adds `-fno-builtin` to `-O2 -DNDEBUG`.
This diagnostic flag can affect other optimizations. Compare implementations
within a profile. The time difference across profiles cannot isolate the
cost of an allocator.

DHAT compares two independent runs differing by 4,096 calls, including
both process totals in the [data](scalar-ownership.json). A retained
sample requires 4,096 extra blocks and 32,768 bytes in each ownership
kernel, zero extra allocations for the value controls and zero live bytes
at exit. The release elision check separately requires visible allocations
at O0, no extra allocations at O2 and matching optimized code for direct
addition and the two allocation kernels within each implementation.

## Reproduce

Use a driver and matching frontend from the same source tree. Select a
CPU available to the current process. Standalone LSan requires an environment
where it can inspect threads.


```sh
python3 -B scripts/measure-api-cost.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.4/koichiro \
  --cpu 10 --samples 20 --repeats 1024 \
  --require-elision --retained --memory --lsan \
  --report build/scalar-ownership.json
```
