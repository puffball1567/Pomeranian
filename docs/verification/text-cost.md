# Standard text API costs

[Raw measurements](text-cost.json) · [Pomeranian kernels](../../examples/text-cost/kernels.pome) ·
[Handwritten C++20](../../examples/text-cost/reference.cpp) ·
[Shared runner](../../examples/text-cost/runner.cpp)

All four kernels matched handwritten C++ for heap blocks and requested bytes
at all three input sizes on this host. At 8 KiB, ASCII case conversion used
one allocation per call, down from fourteen. Splitting and rejoining with a
two-byte separator still took about 7% longer than the reference in the
paired samples. These measurements describe one build and workload.

The [follow-up study](text-order.md) reuses this generated C++ as its
baseline and measures a compiler that can elide the intermediate vector.

## Operations

Each exported function takes an owning byte string by value and returns an
independent string. The caller supplies an lvalue and keeps the original.
The C++ caller and public header are identical across implementations.

- `lower` and `upper` convert only ASCII letters. The earlier implementation
  sliced and appended bytes. The new converter updates the private parameter
  buffer in place when it can be transferred at the return.
- `rejoin` splits on commas and joins the resulting fields with `"::"`.
  `compact` omits the join separator. Both implementations materialize a
  vector of owning strings. A direct replacement or filter could avoid the
  vector but would measure a different algorithm.
- Plain wrappers now use the underlying text operations for eligible
  read-only arguments. The split helper uses single-byte search when
  possible. Join checks the total size before reserving output storage.
  The handwritten reference uses a known delimiter and separator on
  bounded inputs. The generated join supports runtime separators and
  retains size checks. Timing does not isolate their individual costs.

## Throughput

| Kernel | Input bytes | Before ns | After ns | C++ ns | Speedup | After / C++ | Ratio MAD |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `lower` | 32 | 254.9 | 40.6 | 40.0 | 6.20× | 1.020 | 0.029 |
| `lower` | 1024 | 4,965.0 | 647.2 | 638.9 | 7.63× | 0.977 | 0.037 |
| `lower` | 8192 | 44,236.8 | 5,458.4 | 5,026.1 | 8.23× | 1.040 | 0.101 |
| `upper` | 32 | 296.8 | 51.8 | 49.1 | 5.88× | 1.065 | 0.135 |
| `upper` | 1024 | 5,300.7 | 681.7 | 670.2 | 7.74× | 1.001 | 0.097 |
| `upper` | 8192 | 43,530.9 | 5,142.8 | 5,096.4 | 8.48× | 1.004 | 0.028 |
| `rejoin` | 32 | 322.6 | 131.2 | 121.2 | 2.48× | 1.070 | 0.015 |
| `rejoin` | 1024 | 6,227.3 | 1,500.8 | 1,424.9 | 4.19× | 1.066 | 0.083 |
| `rejoin` | 8192 | 53,725.0 | 19,924.4 | 18,539.5 | 2.69× | 1.071 | 0.032 |
| `compact` | 32 | 359.4 | 131.1 | 125.8 | 2.79× | 1.035 | 0.030 |
| `compact` | 1024 | 7,440.0 | 1,376.2 | 1,307.8 | 5.39× | 1.065 | 0.045 |
| `compact` | 8192 | 64,082.8 | 18,446.7 | 18,338.7 | 3.48× | 1.022 | 0.045 |

Times are median batch durations divided by calls per batch. Each sample
includes the input copy, the operation, output consumption and destruction,
and loop overhead. After one warmup call the runner processes 2 MiB per
case-conversion batch or 256 KiB per split/join batch. It uses a steady
clock and verifies the output length and a rolling selection of bytes
outside the timed region. The order rotates over 12 rounds on CPU 3.
Speedup is the median of paired before/after times. The C++ ratio and its
median absolute deviation use paired after/C++ times. Small differences
within the observed variation are inconclusive.

## Heap per call

| Kernel | Input bytes | Before blocks | After blocks | C++ blocks | Before bytes | After bytes | C++ bytes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `lower` | 32 | 6 | 1 | 1 | 218 | 33 | 33 |
| `lower` | 1024 | 11 | 1 | 1 | 6,919 | 1,025 | 1,025 |
| `lower` | 8192 | 14 | 1 | 1 | 55,306 | 8,193 | 8,193 |
| `upper` | 32 | 6 | 1 | 1 | 218 | 33 | 33 |
| `upper` | 1024 | 11 | 1 | 1 | 6,919 | 1,025 | 1,025 |
| `upper` | 8192 | 14 | 1 | 1 | 55,306 | 8,193 | 8,193 |
| `rejoin` | 32 | 13 | 5 | 5 | 517 | 195 | 195 |
| `rejoin` | 1024 | 158 | 37 | 37 | 16,535 | 7,114 | 7,114 |
| `rejoin` | 8192 | 1,148 | 236 | 236 | 116,522 | 40,933 | 40,933 |
| `compact` | 32 | 15 | 5 | 5 | 611 | 193 | 193 |
| `compact` | 1024 | 187 | 37 | 37 | 18,433 | 7,050 | 7,050 |
| `compact` | 8192 | 1,374 | 236 | 236 | 131,570 | 40,427 | 40,427 |

Valgrind DHAT profiled release binaries with one and nine measured calls
after the same warmup. Differences divided by eight estimate allocations
per additional call, including the caller's input copy. The JSON retains
whole-process counts and peak live bytes. Every profile ended with zero
live heap bytes. This method cannot detect a one-time cost in the delta.
Allocation counts do not measure all byte copies or prove zero overhead.

## Verification

- Linux x86-64, AMD Ryzen 5 5600H, Clang 14.0.0 with libstdc++, C++20,
  Valgrind 3.18.1. Each implementation links separately to the same runner
  object per profile. Timing uses `-O2 -DNDEBUG` without LTO, PIE or
  sanitizers. The baseline was built from the working tree immediately
  before the changes. The report identifies both compiler pairs and
  emitted translation units by SHA-256.
- The input generator places a comma at each index divisible by 37 and
  uses `(37 * i + 13) % 256` elsewhere. Verification compares all output
  bytes against independent Python byte operations for 14 inputs per
  kernel, including empty strings, lengths 15–17, embedded NUL, high
  bytes and consecutive delimiters. All 56 results matched for all three
  implementations at `-O0`, `-O2`, under ASan with UBSan, standalone LSan
  and Valgrind Memcheck. Memcheck treated every leak kind as an error.
- Koichiro 0.4.3, release revision `c33e39689b158f3da297089602152d4f5363e67d`,
  binary SHA-256 `1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`,
  checked ownership, bounds and initialization before native compilation.
  The frontend positive control passed. Its 251 translation units reported
  zero Red findings, with 26 of 103 modeled memory functions verified.
  Generated C++ had 14 of 14 modeled functions verified after the change
  and 11 of 13 before it. The reference and runner had no modeled memory
  functions. All four translation units passed the file-scope checks.
- The separate frontend suites exercised standard text, builders, transforms
  and UTF-8 splitting. Their sandboxed LSan subtests were unavailable under
  ptrace. Standalone LSan evidence above covers the four kernels only.

## Reproduce

Place each matching frontend beside its driver. Choose a CPU in the
available affinity mask and run LSan outside ptrace. Omit `--baseline`
to compare the current compiler with C++ alone.

```sh
python3 -B scripts/measure-text-cost.py \
  --driver build/pomeranian/pomec --baseline build/before/pomec \
  --koichiro build/koichiro-v0.4.3/koichiro --cpu 3 \
  --memory --lsan --heap --report build/text-cost.json
```

The [measurement policy](../api-performance.md) describes how to interpret
the results. Timings are observations and do not set CI thresholds.
