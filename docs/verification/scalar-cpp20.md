# Fixed-width C++20 emission

The [Pomeranian workload](../../scripts/benchmarks/scalar/main.pome) and
[handwritten C++20](../../scripts/benchmarks/scalar/reference.cpp) exercise
a signed shift, narrowing and widening calls, and a checked update.

```ts
function Shift(x: int64_t, count: uint64_t): int64_t {
    return x >> count;
}
```

For signed operands the emitter caps the count at the last bit position
before applying the C++20 arithmetic right shift. Counts at least as large
as the width therefore produce -1 for negative values and 0 otherwise.
Unsigned right shifts and left shifts produce 0 for oversized counts.
Negative signed counts still take the failure path. Add, subtract,
multiply, negate and left shift use an unsigned working type at least as
wide as unsigned int to preserve wrapping and avoid signed overflow.

See [bitwise operations and integer conversions](scalar-bitwise.md) for
fixed-width result types and object comparisons with allocations retained.
The [arithmetic comparison](scalar-arithmetic.md) covers direct C++ addition,
subtraction, multiplication and negation across all eight fixed-width types.
The [bounded operand tests](scalar-bounded.md) show when the emitter can
use shifts, division and remainder directly and where checks remain necessary.
The [bit transform comparison](scalar-transforms.md) covers bit reversal,
byte order, rotation counts and the portable C++20 implementation.
The [integer boundary comparison](scalar-boundaries.md) covers checked
results copied from a scalar allocation and used after `delete`.

A scalar call can forward its only argument directly when that argument is
a scalar call with no throwing or reference-parameter requirements. Sibling
calls retain their evaluation order. Both hosted and freestanding fixed
arrays use the same checked access. Reads with a named array and index
return the scalar by value without a lambda. Constant indices still require
validation and temporary arrays retain their lifetime handling.

## Verification on Linux x86-64

The compiler driver was rebuilt for each emitter revision. The scalar runs
used the same prebuilt frontend (SHA256
`b2132a2a90aaf37b1e2a28aceca954522cf668a38b0df211c6d7c5514c6b6f34`).
This frontend predates the temporary member reference syntax. These runs
do not cover that separate workload.

Koichiro 0.4.4, revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`,
Ubuntu Clang 14, binary SHA256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`
checked the native probes before compilation. The local checkout at
`54e4a134d3649c9085627cf2dab3eb0fce40be8d` includes additional per-axis
reporting and was reviewed separately. The four probe axes reported no
findings or unsafe vouches. A [checker-only control](../../kir/fixed_array_access_cpp_test.go)
changed the upper bound from `<` to `<=`. Koichiro rejected it with
`INAPPROPRIATE_BOUND`. This control was never compiled or executed.

- [Fixed-width tests](../../kir/testdata/scalar_cpp20.cpp) passed with
  Clang 14 and GCC 11.4 at O2 with UBSan for signed and unsigned 8, 16,
  32 and 64-bit operations.
- Both functions matched the independent arithmetic expectations and
  handwritten implementation on 18,673 input pairs before and after the
  changes. The sweep paired 263 signed values with counts 0 through 65,
  127, 255, 2^32, 2^63 and 2^64 - 1. Clang used O1 with ASan and UBSan.
  GCC used O2 with UBSan.
- The [native comparison](native-parity.md) matched 54,480 C++20 and
  5,448 imported C17 results per profile at O0, O2, ASan with UBSan,
  standalone LSan and Valgrind 3.18.1. All 20 C++ entry comparisons passed,
  including one requiring relocation of constants. The three array
  differential suites also passed standalone LSan outside the ptrace
  sandbox. No sanitizer errors or Memcheck leaks were reported.

## Optimized code and timing

Sizes in bytes from O2 object symbols on an AMD Ryzen 5 5600H. The combined
operation includes the array update and a read of the updated element.

| Compiler | Function | Previous | Revised | Handwritten |
| --- | --- | ---: | ---: | ---: |
| Clang 14 | Signed shift | 44 | 19 | 19 |
| Clang 14 | Shift with count masked to 63 | 39 | 10 | 10 |
| Clang 14 | Combined operation | 103 | 79 | 79 |
| GCC 11.4 | Signed shift | 68 | 26 | 26 |
| GCC 11.4 | Shift with count masked to 63 | 46 | 17 | 17 |
| GCC 11.4 | Combined operation | 178 | 135 | 129 |

The revised shift bodies matched the handwritten bytes with both compilers.
Clang also matched the combined operation. GCC eliminated a store followed
by a reload after removing the read lambda. Its register moves and instruction
order still differ. Size alone does not measure execution time.

For in-range signed shifts the median revised/previous elapsed time ratio
was 0.316 with Clang (range 0.275–0.373) and 0.366 with GCC (0.283–0.460).
Each set included four combinations of caller and link order on each of
logical CPUs 10 and 11. Each combination used 12 measured pairs after four
warmups, alternating which implementation ran first. Each sample included
1.5 million calls and input generation. The checksum had to agree for each
pair. The range describes observed medians, not a confidence interval.

```sh
python3 scripts/measure-temporary-members.py --workload signed-shift --control \
  --driver "$DRIVER" --previous-driver "$PREVIOUS_DRIVER" \
  --frontend "$FRONTEND" --koichiro "$KOICHIRO" --cxx clang++ --cpu 10
```

Use `--workload scalar-array` to include array operations and shift counts
from 0 to 127. The report retains each position and gives the geometric
mean across the four positions for each comparison. The optional control
links two copies of the same object to expose timing bias from placement.

A separate Clang run on CPU 10 with the control enabled yielded these
elapsed-time ratios. Each column compares a separately timed pair.

| Workload | Previous / handwritten | Revised / handwritten | Revised / previous | Same object / itself |
| --- | ---: | ---: | ---: | ---: |
| Signed shift | 3.011 | 0.998 | 0.344 | 1.027 |
| Scalar array | 1.674 | 1.000 | 0.579 | 1.059 |

In the shift control the individual position ratios ranged from 0.808
to 1.209. Both copies used the same object. Small differences from the
handwritten version are within the observed measurement variation. These
results apply only to these probes on this host.
