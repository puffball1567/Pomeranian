# Checked integer results across scalar deletion

2026-12-16 · [Pomeranian](../../examples/scalar-boundaries/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-boundaries/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Copying a result before release

```ts
export c function alignedSize(x: uint64_t, y: uint64_t): uint64_t {
  const size: CppPtr<uint64_t> = new uint64_t(x);
  const result = tryAlignUp(size[0], y);
  delete size;
  return result.ok ? result.value : 1;
}
```

`tryAlignUp` copies a success flag and a value. Both fields remain valid
after the allocation is released. This example returns 1 for an invalid
alignment or an overflow. The caller chooses the fallback.

KIR permits flat local records of scalar copies while a scalar owner is
live. Nested records, aliases and fields that carry ownership remain
excluded. The same control-flow checks require release on every exit.

The [isolated gate results](scalar-boundaries/gate-change.json) compare
two driver builds using the same frontend and Koichiro. The earlier driver
rejected four local records in KIR. For the other five functions Koichiro
reported `LEAK` on code containing immediately invoked lambdas. Compilation
stopped before execution, so these diagnostics give no runtime leak count.
All nine functions now pass with explicit allocation and deletion.

## Code generation

The emitter calls integer operations directly for single arguments and
pairs of stable operands. It saves operands in order when evaluation can
have side effects. For ordinary local reads it can initialize the flag
and value together, avoiding the register packing and unpacking observed
when a helper returned the record. Checked reads and calls retain their
single evaluation. Saturating casts compare only against bounds that
fit the source type.

The first version that passed the checker produced the expected values
for all nine functions. Four function bodies matched the handwritten
reference. The [five differences](scalar-boundaries/checked-results.json)
below show the sizes in bytes before and after adjusting code generation.
The handwritten object was unchanged in each profile.

| Function | Initial O2 | Final O2 | Initial retained | Final retained |
| --- | ---: | ---: | ---: | ---: |
| `checkedSigned` | 44 | 20 | 88 | 70 |
| `roundedCapacity` | 81 | 51 | 127 | 105 |
| `alignedSize` | 52 | 48 | 102 | 97 |
| `magnitude` | 39 | 35 | 86 | 83 |
| `clampByte` | 26 | 29 | 75 | 76 |

All nine final bodies matched the reference, including `clampByte`,
which grew slightly. These comparisons use Clang 14 on Linux x86-64
and include unlinked function bytes, relative relocation records and
decoded vector constants where present. Retained builds use
`-O2 -fno-builtin` to preserve allocation and release calls.
No elapsed times were measured.

## Verification

Each function received 2,724 input pairs. The generated and handwritten
implementations each matched 103,512 expected results per profile across
the seven suites. All passed O0, O2, retained O2, ASan with UBSan,
standalone LSan and Valgrind Memcheck with full leak checking.

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Integer boundaries](scalar-boundaries/boundaries.json) | 24,516 | 9/9 | 9/9 |
| [Transforms](scalar-boundaries/transforms.json) | 16,344 | 6/6 | 6/6 |
| [Bounded operands](scalar-boundaries/bounded.json) | 16,344 | 6/6 | 6/6 |
| [Arithmetic](scalar-boundaries/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Bitwise operations](scalar-boundaries/bitwise.json) | 8,172 | 3/3 | 3/3 |
| [Scalar lifetimes](scalar-boundaries/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-boundaries/loop-exits.json) | 8,172 | 3/3 | 3/3 |

Koichiro checked ownership, bounds, initialization and references before
native compilation. It verified all 38 modeled memory functions in each
implementation. The harness also rejected 16 invalid lifetime cases.
The separate frontend check covered 252 translation units in 12 groups
of 21. It reported zero Red findings and verified 20 of 105 modeled
memory functions. Group boundaries limit cross-unit visibility.

The checker was Koichiro 0.4.4 from release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Its changes to per-axis coverage and interchange
accounting were reviewed separately. All results use the release executable.

The [native suite](scalar-boundaries/native.json) matched 54,480 C++ and
5,448 C import results per profile. All 20 C++ entries matched at O2,
including the referenced constants for `oddSum`.

The [width tests](../../kir/emit_cpp_integer_local_test.go) ran with UBSan
under Clang and GCC. They cover 64 ordered type pairs, all 8-bit and
16-bit values, wider integer boundaries and invalid alignments.
The local cases adapted from LLVM 14 passed the following checks.

| Cases | Runtime checks per profile | Folded constants | Rejected inputs |
| --- | ---: | ---: | ---: |
| [Integers](scalar-boundaries/llvm-integers.json) | 3,256,352 | 182 | 42 |
| [Bits](scalar-boundaries/llvm-bits.json) | 2,021,348 | 168 | 24 |

## Reproduce

Place the matching frontend alongside the driver. The transforms reference
uses Clang intrinsics. Standalone LSan requires thread inspection.

```sh
set -e
driver=build/pomeranian/pomec
checker=build/koichiro-v0.4.4/koichiro
for suite in boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --require-object-match --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver "$driver" --koichiro "$checker" --memory --lsan \
  --require-native-match --report build/native.json
for kind in bits integers; do
  python3 -B "scripts/verify_llvm_$kind.py" \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --report "build/llvm-$kind.json"
done
```
