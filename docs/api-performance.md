# Zero-cost abstraction and measurement policy

See the [measurement records](verification/performance.md) for timings,
allocation counts and comparisons with handwritten C++.

A high-level API should cost no more than the low-level implementation a
programmer would write to deliver the same behavior. Code that never uses
the API should pay no initialization, storage or dispatch cost for it. These
are design goals. Demonstrating them requires evidence for a stated workload,
toolchain and target.

## Design before measuring

1. Define the behavior, including failure paths, ownership, borrowing,
   evaluation order and observable copies. Identify the low-level operations
   implementing it. Follow the [memory policy](memory-management.md) and
   keep Koichiro verification on both layers.
2. Write a C++ reference with the same observable contract, algorithm,
   input representation and allocation policy. Match the ownership mechanism,
   failure behavior and release point. Compare hosted scalar Box storage
   with `std::unique_ptr` and explicit scalar allocation with `new` and
   `delete`. Use C for actual C imports.
   If a simpler native implementation can meet the same contract, measure
   it as an additional baseline. Keep the two comparisons separate.
3. State the expected costs before optimizing. Include complexity, heap
   requests, copied bytes, moves, lifetime checks and dispatch where relevant.
   Prefer values, direct calls, borrows, moves and compile-time specialization
   when they preserve the contract. Check the unused path when adding global
   state or runtime support.
4. When a guarantee requires extra work, document the cost, its trigger and
   the available lower-level operation. Preserve bounds checks, cleanup and
   error handling. A faster implementation with different results or weaker
   guarantees fails the comparison.

## Review an implementation

- **Correctness first.** Gate generated C++, the native reference and the
  harness with Koichiro before native compilation. Compare outputs and effects
  for normal inputs, boundaries and meaningful workload sizes. Run relevant
  memory checks separately from timing.
- **Measure the shipped configuration.** Record versions, binary identities,
  target, optimization flags, input generation and sample count. Compare
  unsanitized release builds with the same flags and call boundaries.
  Keep setup, compilation and I/O out of timed regions. Warm up, alternate
  run order and consume outputs. Report samples and dispersion alongside
  the median. Distinguish batch throughput from individual request latency.
- **Identify the cost.** Inspect machine code, call sites and object size.
  Measure heap blocks, allocated bytes and peak live bytes independently.
  Track copies, moves and payload sizes for data-heavy APIs. For an expected
  elimination include a positive control that makes the cost observable.
  Constant-size examples do not establish scaling for collections.
- **Close the loop.** When a regression appears, isolate the difference,
  change the implementation, repeat the same measurements and retain the
  before/after records. Check unaffected paths. For a new API, the first run
  establishes a baseline. A comparison of optimization flags alone does not
  demonstrate an improvement to the source.
- **Retain evidence.** Record unresolved overhead and any intentional tradeoff.
  Add deterministic regression checks for stable invariants where possible.
  Require repeatable timing evidence on a controlled host before setting
  latency thresholds. Keep results inconclusive when noise dominates.

The [API cost example](verification/api-cost.md) applies this procedure to
integer bounds and scoped Box storage. The [text API comparison](verification/text-cost.md)
tracks heap requests and throughput for ASCII case conversion and splitting
and joining byte strings at three input sizes. Use a separate workload for
concurrent behavior.

When comparing close results, run a pair in both orders within each block.
Randomize which order starts each block, record all samples and repeat
with the same binary on both sides. Use the [text order study](verification/text-order.md)
for an example that also compares public functions after linking and tests
a handwritten implementation that can avoid an intermediate container.
