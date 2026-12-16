# Cost of integer bounds and a scoped Box

[Recorded run](api-cost.json) · [Matched Box and scalar new/delete pairs](scalar-ownership.md)

This historical run used a raw C++ pointer as the Box reference.
The current fixture separates the ownership mechanisms. The original
source hashes are in the recorded run.

In this workload Clang eliminated the heap allocation and cleanup of a local
`Box<uint64_t>`. Its optimized function body matched direct value addition.
The two bounds functions occupied the same number of bytes as their C++
references but had different instruction encodings. The observed timing
differences were smaller than the run-to-run variation.

## Workloads and results

The bounds functions accept reversed limits. The reference normalizes them
with `std::minmax` before applying `std::clamp` or the inclusive range test.
Both additions wrap at 64 bits. The Box version allocates a counter, updates
it twice through a mutable borrow, reads the value and passes the owner to
a consuming release function. The reference uses `new`, references and
`delete`. The separate value addition is a lower-cost baseline for the
same arithmetic result. Allocation failure is outside this experiment.

| Operation | Pomeranian ns/call | C++ ns/call | Paired ratio | Ratio MAD | Body bytes each |
| --- | ---: | ---: | ---: | ---: | ---: |
| `clamp` | 3.135 | 3.131 | 1.0035 | 0.0068 | 29 |
| `inRange` | 3.992 | 3.983 | 0.9994 | 0.0061 | 29 |
| `valueTotal` | 2.753 | 2.758 | 1.0013 | 0.0089 | 8 |
| `boxTotal` | 2.766 | 2.758 | 1.0000 | 0.0032 | 8 |

Each time is the median batch duration divided by 16,777,216 calls.
It includes the common loop, input reads, function call and checksum.
It measures throughput, not the isolated latency of one instruction.
The ratio is the median of 20 paired Pomeranian/C++ durations, calculated
before rounding. MAD is the median absolute deviation of those ratios.
Raw timings are in the JSON report. Timing differences do not determine
whether the automated checks pass.

### Heap and generated code

Valgrind DHAT measured two process runs with identical warmup and either
one or two batches. Subtracting counts and bytes estimates the cost of
4,096 additional calls. The report retains both original totals.

| Additional batch | `-O0` blocks / bytes | `-O2` blocks / bytes |
| --- | ---: | ---: |
| Box addition, both languages | 4,096 / 32,768 | 0 / 0 |
| Direct addition and both bounds operations, each language | 0 / 0 | 0 / 0 |

Whole-process peak live heap was 80,896 bytes in all profiles. No bytes
remained at exit. These totals include the runtime and I/O. A per-batch
delta alone cannot detect a one-time allocation. Here the optimized Box
and value functions also have identical eight-byte bodies and no entry
jumps. The `sameEntryCost` field compares entry jump lengths only.

The control build establishes that the heap profiler can see the Box
allocation. The release comparison demonstrates elimination in this
specific nonescaping case. It does not establish a source-level speedup,
a general cost for Box storage, or the behavior of escaping owners, large
payloads or containers.

## Method

- Linux x86-64, AMD Ryzen 5 5600H, CPU 3, Clang 14.0.0 with libstdc++,
  C++20, Valgrind 3.18.1. The runner was compiled separately and linked
  unchanged to each implementation. Release flags included `-O2 -DNDEBUG`
  without LTO. The benchmark uses non-PIE binaries.
- The runner generates 512 boundary triples and 3,584 deterministic
  pseudorandom triples. Each profile checks 16,384 results per implementation
  against Python integer expectations. Both programs must have the same
  full verification output. Each timed run warms up for one pass, then
  processes 4,096 passes. The first implementation alternates between pairs.
  The runner uses a steady clock and returns both checksums.
- Koichiro 0.4.3 at release commit `c33e39689b158f3da297089602152d4f5363e67d`,
  SHA-256 `1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`,
  ran before native compilation. The frontend positive control passed and
  all 251 translation units had file-scope ownership, bounds and initialization
  checks with zero Red findings. Generated C++, handwritten C++ and the
  runner passed all three axes with no findings or unsafe vouches. Koichiro
  verified 15 of 15 modeled memory functions in generated code and 2 of 2 in
  the reference. The runner had no modeled memory functions.
- ASan with UBSan, standalone LSan and Valgrind Memcheck passed on the
  verification inputs. Only unsanitized binaries ran in the timed section.

## Current benchmark

The [matched ownership comparison](scalar-ownership.md#reproduce) gives
the command for the current sources. The [review policy](../api-performance.md)
describes how to select comparable implementations.
