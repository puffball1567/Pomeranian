# Multiple scalar allocations and conditional release

2026-12-15 · [Pomeranian](../../examples/scalar-lifetimes/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-lifetimes/reference.cpp) ·
[Raw results](scalar-lifetimes.json)

## Results

Clang 14 on Linux x86-64 produced matching results for 2,724 input pairs
per kernel, including unsigned boundary values, equality and both orderings.
The [runner](../../examples/scalar-lifetimes/runner.cpp) used the same inputs
for both implementations. Independent Python calculations checked each
column with 64-bit wrapping. All 8,172 results per implementation matched
in each of five profiles.

| Kernel | Path exercised | O2 bytes each | O2 with allocations retained, bytes each |
| --- | --- | ---: | ---: |
| `releasePair` | Allocate from a live scalar, borrow and release in either order | 28 | 146 |
| `releaseEarly` | Return after cleanup or allocate a third scalar in a nested block | 21 | 173 |
| `releasePartial` | Release one pointer in both arms and keep using the other | 18 | 123 |

At O2 the function bytes matched the C++ reference. At O2 with
`-fno-builtin`, both the unlinked function bytes and the function-relative
relocation records matched, including calls to allocation and deallocation.
This study measures object code and behavior. It makes no timing claim.
See the [single-owner measurements](scalar-ownership.md) for timings.

## Lifetime checks

The driver rejected six invalid inputs before emitting C++. They cover
one-sided release, different surviving owners, an early return with a live
allocation, repeated deletion, a read after both branches deleted the
pointer and a missing release in a nested block.

A later throwing `new` can unwind past earlier raw allocations. Generated
handlers release the remaining scalars in reverse acquisition order and
terminate under the enclosing nonthrowing contract. Koichiro reported
four `LEAK_ON_THROW` errors in a checker-only copy with the four cleanup
handlers removed. The negative control was never compiled or run.
[Emitter tests](../../kir/cpp_scalar_flow_test.go) also check the cleanup
list following branches and nested releases. No runtime allocation failure
or termination was triggered.

Before native compilation, Koichiro 0.4.4 checked ownership, bounds,
initialization and references across the generated code, reference and
runner. It verified all three modeled memory functions in each
implementation. The runner had none. There were no findings or unsafe
vouches. The host frontend passed the positive controls and the mandatory
ownership, bounds and initialization checks in 12 groups of 21 translation
units. Across those groups there were zero Red findings and 19 of 105
memory functions were classified as verified. Independent groups have
different visibility into dependencies from a single whole-project run.

The checker used release commit `c7d83e383290f446916c45ff8b383e33d7d84fb3`
and executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The reviewed clean checkout at `54e4a134d3649c9085627cf2dab3eb0fce40be8d`
also included per-axis coverage reporting.

O0, O2, O2 with `-fno-builtin`, ASan with UBSan, and standalone LSan
passed. Valgrind Memcheck passed with full leak checking. The memory
checks used `-fno-builtin` to retain allocation calls in this experiment.

## Reproduce

The current fixture includes four more functions in the
[loop comparison](scalar-loops.md). The totals above refer to the original
three functions. Use a matching frontend beside the driver. Run LSan where it can inspect
threads.

```sh
python3 -B scripts/verify-scalar-lifetimes.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.4/koichiro \
  --memory --lsan --report build/scalar-lifetimes.json
```
