# Paired C++ probes

[Measurement index](performance.md) · [Raw reports](probes/2026-12-15) ·
[Measurement script](../../scripts/measure-temporary-members.py) ·
[Timer](../../scripts/benchmarks/temporary_members.cpp)

## 2026-12-15

Each elapsed and CPU time ratio divides the generated duration by the
handwritten C++ duration. Each control divides the duration of one copy
of the current object by that of another copy. The geometric mean gives
equal weight to the four combinations of caller assignment and link order.
The position range spans the four elapsed medians. It is not a confidence
interval. The host had concurrent work during these measurements.

| Workload | Compiler | CPU | Elapsed | Position range | CPU time | Control |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| matrix | clang++ | 10 | 0.999 | 0.964–1.032 | 0.993 | 0.997 |
| matrix | g++ | 10 | 0.995 | 0.908–1.113 | 0.968 | 0.990 |
| scalar-array | clang++ | 10 | 1.021 | 0.816–1.176 | 1.022 | 1.004 |
| scalar-array | g++ | 10 | 1.014 | 0.910–1.131 | 1.013 | 0.999 |
| signed-shift | clang++ | 10 | 1.020 | 0.846–1.312 | 1.025 | 0.986 |
| signed-shift | g++ | 10 | 0.904 | 0.623–1.343 | 0.896 | 1.005 |
| temporary-members | clang++ | 10 | 1.013 | 0.941–1.096 | 1.009 | 0.988 |
| temporary-members | g++ | 10 | 1.017 | 0.930–1.111 | 1.008 | 0.973 |

All eight position ranges include 1. The GCC signed-shift comparison
spans 0.623 to 1.343, so its ratio of 0.904 does not demonstrate a
repeatable speedup. The temporary member workload is slightly slower
than handwritten C++ in both aggregate ratios. Its control also varies
with position. Compare the [earlier index study](temporary-index-order.md)
and [fixed-width study](scalar-cpp20.md) for separate runs with earlier
timer code. The single-array GCC code size difference recorded there
was resolved in the [array field study](array-field-cost.md#isolating-the-difference)
by retaining the array type when the compiler can prove the range.

## Multidimensional scalar access

[Source](../../scripts/benchmarks/matrix/main.pome) ·
[Reference](../../scripts/benchmarks/matrix/reference.cpp) ·
[Clang samples](probes/2026-12-15/matrix-clang.json) ·
[GCC samples](probes/2026-12-15/matrix-gcc.json)

```ts
grid[row][2] ^= x;
grid[1][col] ^= grid[row][2];
```

The compiler validates literal indices against their own dimension.
Runtime checks remain for variable indices. A read from a named matrix
with simple indices produces a scalar value directly. An effectful
subscript or temporary receiver still uses a sequencing scope. Dynamic
write indices retain their original evaluation order.

| Compiler | Previous / C++ | Current / C++ | Current / previous | Bytes previous → current | C++ bytes |
| --- | ---: | ---: | ---: | ---: | ---: |
| Clang 14 | 1.028 | 0.999 | 0.982 | 119 → 119 | 119 |
| GCC 11.4 | 1.147 | 0.995 | 0.898 | 176 → 175 | 180 |

Each time ratio uses a separate comparison. Byte counts cover the O2
probe and its private computation when emitted out of line. The previous
GCC output included a 9-byte entry and a 167-byte function. The current
output inlines the computation. These sizes exclude the unrelated
constant result entry. Equal size alone does not establish byte equality.

## Scope and verification

The runner compares each of 8,192 inputs before timing. It pairs signed
values −32 through 31 with the lowest and highest 64 unsigned 64-bit
inputs. Each timed batch makes 1.5 million calls, generates input and
checks a rolling sum against its pair. Four warm-up pairs precede 12
measured pairs in alternating order. For a ratio B/A the JSON sample
arrays use A for the denominator and B for the numerator regardless of
which side ran first. Each placement reports the median of its paired
ratios. Linux x86-64, Ryzen 5 5600H, C++20, O2, separate objects, no LTO.

The matrix and [temporary member](../../internal/cppfrontendtest/testdata/temporary_members/main.pome)
workloads also ran against an independent arithmetic calculation. The
matrix sweep added 640 cases with signed extremes and other wide values.
For each implementation the 8,832 matrix and 8,192 temporary member
results matched under Clang ASan with UBSan at O1, GCC UBSan at O2 and
Valgrind Memcheck at O2. LeakSanitizer also passed on the Clang ASan
binaries outside the ptrace sandbox. No findings were reported.

The two scalar workloads and the matrix used the prebuilt frontend from
the [scalar study](scalar-cpp20.md). Rebuilding from the current frontend
sources yielded byte-identical KIR for both input files. The temporary
member test required the rebuilt frontend. The frontend check covered
252 translation units with ownership, bounds and initialization enabled,
with 105 memory functions, 26 verified and zero Red findings.

Koichiro v0.4.4 revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`
used binary SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean development checkout at
`54e4a134d3649c9085627cf2dab3eb0fce40be8d` adds per-check reporting.
The release checker ran before compilation. The benchmark translation
units additionally enabled reference checks. The reports include hashes
of the actual drivers, frontend, checker, C++ compiler and translation units.

## Reproduction

Set the three executable paths and select an allowed logical CPU. Use a
new directory for each measurement series. The runner refuses to replace
an existing report. For before/after measurements add
`--previous-driver "$PREVIOUS_DRIVER"` with a compatible emitter.

```sh
mkdir -p results
for workload in matrix scalar-array signed-shift temporary-members; do
  for compiler in clang++ g++; do
    python3 scripts/measure-temporary-members.py \
      --driver "$DRIVER" --frontend "$FRONTEND" --koichiro "$KOICHIRO" \
      --control --workload "$workload" --cxx "$compiler" --cpu 10 \
      --report "results/$workload-$compiler.json"
  done
done
python3 scripts/probe_report.py results/*.json
```
