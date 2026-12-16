# Checked array fields and record initialization

[Measurement index](performance.md) · [Raw samples](probes/2026-12-15-fields) ·
[Runner and sample format](paired-probes.md#reproduction)

## 2026-12-15

Both programs read and update a 2 × 3 matrix inside a nested value.
The [native struct](../../scripts/benchmarks/array-fields/main.pome) uses
a C++ array member and the [record](../../scripts/benchmarks/record-fields/main.pome)
uses nested `std::array` values. Each has a separate handwritten C++20
reference for that layout.

```ts
packet.data.cells[row][2] ^= x;
packet.data.cells[1][col] = x;
packet.data.cells[0][col] += 7;
```

The compiler checks literal indices against the declared dimension.
Simple scalar reads use the selected storage once. Named native fields
can use built-in assignment and matching integer bitwise updates.
The addition still uses the fixed-width arithmetic helper. Calls in
indices and temporary receivers retain their evaluation and lifetime
scopes. Ordinary record writes snapshot variable indices before the RHS.

## Elapsed time

Each entry divides elapsed time by that of the matching handwritten
implementation. The range covers four caller and link positions. Control
compares two copies of the current object. Each row uses an independent
measurement, so the previous version was also timed again in each pair.

| Step | Compiler | Previous / C++ | Revised / C++ | Position range for revised | Revised / previous | Control |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| [Native fields](probes/2026-12-15-fields/native-clang.json) | Clang | 0.964 | 1.004 | 0.953–1.088 | 1.014 | 0.972 |
| [Native fields](probes/2026-12-15-fields/native-gcc.json) | GCC | 1.124 | 1.044 | 0.987–1.112 | 0.835 | 0.992 |
| [Record indices](probes/2026-12-15-fields/paths-clang.json) | Clang | 0.974 | 1.026 | 0.946–1.150 | 1.037 | 0.980 |
| [Record indices](probes/2026-12-15-fields/paths-gcc.json) | GCC | 1.117 | 1.158 | 1.032–1.448 | 1.065 | 0.997 |
| [Direct initialization](probes/2026-12-15-fields/init-clang.json) | Clang | 1.043 | 1.063 | 0.974–1.130 | 1.010 | 1.024 |
| [Direct initialization](probes/2026-12-15-fields/init-gcc.json) | GCC | 1.258 | 1.171 | 1.030–1.314 | 1.038 | 1.124 |
| [Proven range](probes/2026-12-15-fields/range-clang.json) | Clang | 0.977 | 1.001 | 0.893–1.056 | 1.009 | 1.031 |
| [Proven range](probes/2026-12-15-fields/range-gcc.json) | GCC | 1.176 | 0.971 | 0.815–1.178 | 0.846 | 1.016 |

Clang and GCC both have final ranges spanning 1. The loaded host and
position sensitivity limit conclusions from single ratios. The final
GCC comparison against the previous emitter measured 15.4% less elapsed
time. This observation applies to this workload and host.

## Isolating the difference

- **Native fields.** The [C++ reference](../../scripts/benchmarks/array-fields/reference.cpp)
  keeps the column extent in a reference to a three-element row. The
  generated function went from five lambdas to one. The O2 Clang probe
  occupied 115 bytes versus 116 in the reference. GCC used 178 bytes
  including its private callee versus 176 for the reference.
- **Record indices and initialization.** The [record reference](../../scripts/benchmarks/record-fields/reference.cpp)
  uses checked dynamic accesses. The generated record went from five
  lambdas to two after index simplification and then to zero with aggregate
  initialization. This is limited to plain integer and Boolean fields,
  arrays and nested records in declaration order. The O2 objects before
  and after the initialization change matched byte for byte on both compilers.
  The initialization change did not explain the GCC timing gap.
- **Proven range.** GCC reloaded a stored element after the matrix was
  accessed through a pointer. For hosted targets supporting the GNU built-in,
  the emitter uses `std::array::at` when the compiler can establish that
  `slot < N` is constant and true. Unknown or invalid indices retain the
  checked buffer path. Freestanding output uses only the buffer path.
  This reduced the GCC record probe from 187 to 176 bytes. Its bytes and
  relocation matched the handwritten version. The Clang probe remained
  115 bytes. The [earlier scalar array comparison](scalar-cpp20.md) also
  moved from 135 to 129 bytes on GCC and stayed at 79 on Clang. Both
  scalar probes matched their references including relocations.

## Checks and reproduction

The [runner](../../scripts/measure-temporary-members.py) supports
`--workload array-fields` and `--workload record-fields`. Use the
[paired commands](paired-probes.md#reproduction) with those names. Linux
x86-64, Ryzen 5 5600H, logical CPU 10, Clang 14.0.0 and GCC 11.4.0,
C++20 at O2 without LTO. Each configuration used four warm-up pairs
and twelve measured pairs of 1.5 million calls per side. Reports store
the times and the hashes of inputs, tools and actual probe sources.

For each layout, 69 signed values were paired with the lowest and highest
64 unsigned values. The 8,832 pairs included both signed extremes and
overlapping writes. The [native](../../scripts/benchmarks/array-fields/main.pome)
and [record](../../scripts/benchmarks/record-fields/main.pome) results
matched independent arithmetic and handwritten C++ for every pair.
Clang ASan with UBSan at O1, GCC UBSan at O2, Valgrind Memcheck at O2
and LSan on the ASan binaries reported no errors. LSan ran outside the
ptrace sandbox.

The C++ probes passed Koichiro with ownership, bounds, initialization and
reference checking enabled before compilation. A checker-only control
rejected a widened bound. The checker was Koichiro 0.4.4, release commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, binary SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The separately reviewed clean checkout
`54e4a134d3649c9085627cf2dab3eb0fce40be8d` adds coverage reporting.
These emitter comparisons reused the prebuilt frontend with SHA-256
`b2132a2a90aaf37b1e2a28aceca954522cf668a38b0df211c6d7c5514c6b6f34`.
