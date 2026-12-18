# KIR performance on the SDL test

Measured on 2026-12-18 on Linux x86-64 with Go 1.23.5 and Clang 14.
The test was `tests/sdl.pome` in Clay Board Style System (CBSS).
The optimized CLI was built from this checkout with version 0.3.1.
Both CLI runs used the same v0.3.1 frontend. The SDL driver was `dummy`,
the build used `-O 0` and `-no-cache`, and `GOMAXPROCS` was 2.

## Validation and code generation

A profiling driver loaded one frontend result of 48,769,052 bytes
containing 553 functions. The timings below start after decoding the
outer module JSON. The SHA-256 of that input was
`a59d5c8ed5084f8d95d28fe0548f18ac3e84c66ff509cdb13d79a32e2e48ce32`.

| Measurement | Before | Optimized |
| --- | ---: | ---: |
| One `kir.Validate` call | 34.49 s | 0.69 s |
| Allocations during validation | 72,498,109 | 2,344,939 |
| Total bytes allocated during validation | 7,593,911,256 | 212,975,240 |

The original profiling process reached its 180-second deadline while
emitting C++. The optimized call to `kir.EmitCPP` took 1.18 seconds,
including its validation. The generated 4,780,017 bytes had the same
SHA-256 across the intermediate and final optimized builds
(`e66831e17cae0a858eb61ea2583deef9d08a6e717412be3b5d7c4db3edca95b1`).

Concrete types now bypass type-argument substitution. Record shape parsing,
field validation and ownership classification reuse bounded immutable
metadata. Each module-wide type query visits a distinct type once, including
types reachable through unused declarations. Storage traversals keep their
original depth and field checks.

## End to end

The v0.3.1 baseline exceeded a 240-second command timeout. The optimized
CLI passed the SDL test in 33.40 seconds. The times below are from that
successful run.

| Stage | Wall time |
| --- | ---: |
| Frontend | 5.23 s |
| From frontend exit to first Koichiro invocation | 3.86 s |
| Koichiro checks, including the positive control | 14.85 s |
| Clang compile and link | 7.94 s |
| Whole test command | 33.40 s |

Koichiro reported Red 0 and 32 verified memory functions out of 77 modeled.
The geometry test also passed, and its emitted C++ matched the v0.3.1
baseline byte for byte.
Focused KIR regression tests and a race check for the record cache passed.

The frontend SHA-256 was
`a0fd74ada4509329cf860fe3238a9512a921547003f20c514f81d613d0d151fa`.
The optimized CLI SHA-256 was
`b8b38ee011a7976c3d1f8715dc5c0637d67923f61aea6eed3b850070aefac42a`.
The checker was the official Koichiro 0.4.4 build from commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, SHA-256
`8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.
The development checkout at `6ad5259df5cbccf4a309ab687491b37d20b8b694`
had later coverage and loop-handling changes, plus local C lock-analysis
and IR changes. The measurements used the pinned release binary.

To reproduce the full run from the CBSS checkout, use the optimized CLI
and build the CBSS native dependencies first.

```sh
GOMAXPROCS=2 SDL_VIDEODRIVER=dummy \
  LD_LIBRARY_PATH=build/rust/debug:vendor/sdl3/linux-x86_64 \
  "$pomec" test -O 0 -no-cache -timeout 5m -project pomec.json \
  -L vendor/sdl3/linux-x86_64 -l cbss_window -l SDL3 tests/sdl.pome
```
