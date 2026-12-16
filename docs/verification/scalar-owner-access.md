# Reading and reordering boxed arrays

2026-12-16 · Linux x86-64 · [Source guide](../cpp-owned-arrays.md#reading-with-a-default) ·
[Previous measurements](scalar-intervals.md) · [Fixed inventory](scalar-owner-access/changes.json)

## Reading a payload

The [source example](../../examples/scalar-ranges/fallback.pome) exercises
both a temporary and a named array. For a nonempty array, `atOr(-1, d)`
returns the last payload and `readOr(-1, d)` returns the default. The
[trace](scalar-owner-access/probe.json) checks that both calls evaluate
the receiver, index and default once in order. The default runs even on
a hit. A separate check rejects a default that pops the borrowed array.

The [native tests](../../kir/owned_arrays_fallback_test.go) cover 33 lengths
and 69 signed positions each, both integer extremes, false values and
strings that survive replacement of the original payload. The
[move tests](../../kir/owned_arrays_layout_native_test.go) check 1,014
combinations of lengths and endpoints. They track allocation identity
even when values repeat, including invalid moves that must leave storage intact.

## Isolated operations

The [probe](../../examples/scalar-ranges/storage-probe.cpp) receives existing
arrays. It excludes construction and destruction of the input vectors. The
[reference](../../examples/scalar-ranges/storage-reference.cpp) assumes
non-null payloads. A [second reference](../../examples/scalar-ranges/checked-read-reference.cpp)
also checks each selected pointer before dereferencing it.

| Operation | Clang 14 generated / reference bytes | GCC 11.4 generated / reference bytes |
| --- | ---: | ---: |
| Swap buffers | 29 / 29 | 49 / 49 |
| Test for empty | 11 / 11 | 15 / 15 |
| Swap two elements | 51 / 51 | 78 / 66 |
| Exchange across arrays | 60 / 60 | 75 / 75 |
| Read with default | 42 / 35 | 55 / 39 |
| Relative read with default | 50 / 40 | 65 / 54 |
| Read with checked pointer | 42 / 42 | 55 / 49 |
| Relative read with checked pointer | 50 / 47 | 65 / 54 |

The [object hashes](scalar-owner-access/probe.json) match for the first
four operations under Clang and the first two under GCC. The two 75-byte
bodies differ. With the same pointer check, the Clang ordinary read matches
exactly. For negative indices, Clang uses a sign mask and unsigned addition
in the generated code. The checked reference branches on the sign and
checks the adjusted index. GCC relocations into cold sections prevent a
complete comparison of the checked reads. These isolated probes are outside
the fixed 101 functions.

## Reordering cost

The [move emitter](../../kir/owned_arrays_layout_emit.go) checks both
endpoints, saves the start iterator and swaps adjacent ownership handles.
No step resizes the vector or moves the payload. The same handle exchange
supports element swaps, exchanges between arrays and the permutation
step after sorting indices.

Valgrind 3.18.1 Callgrind counted executed instructions over 2,724 calls to
[reorderList](../../examples/scalar-moves/kernels.pome). These counts include
allocation, element removal and cleanup. They do not measure elapsed time.

| O2 profile | Previous | Current | Change | [Handwritten C++](../../examples/scalar-moves/reference.cpp) |
| --- | ---: | ---: | ---: | ---: |
| [Clang](scalar-owner-access/moves-clang.json) | 1,446,127 | 1,440,362 | −0.40% | 1,663,314 |
| [Clang with builtins disabled](scalar-owner-access/moves-retained.json) | 1,877,880 | 1,872,115 | −0.31% | 2,069,190 |
| [GCC](scalar-owner-access/moves-gcc.json) | 2,166,821 | 2,115,288 | −2.38% | 2,344,207 |

An [intermediate implementation](scalar-owner-access/indexed-retained.json)
indexed the vector inside the loop. With `-fno-builtin`, the Clang entry
grew from 422 to 567 bytes and used 1,962,007 instructions. Disassembly
showed vector pointer reloads in the loop and a general erase loop after
the move. Saving the iterator brought the entry down to 397 bytes. The
ordinary O2 entry fell from 352 to 334 bytes. Both profiles still produce
different code from the handwritten function, which uses a separate move
algorithm.

The [Clang](scalar-owner-access/ranges-clang.json) and
[GCC](scalar-owner-access/ranges-gcc.json) counts for `exchangeItem` and
`rotateReverse` were unchanged. GCC still executed 3,543,178 instructions
for `exchangeItem` compared with 3,503,675 in handwritten C++.

## Regression results and verification scope

The fixed [101-function comparison](scalar-owner-access/changes.json)
retained 81 exact matches at O2 and 73 with `-fno-builtin`. None of the
previous matches were lost. References and inputs were held constant.
The [updated frontend](scalar-owner-access/frontend.json) reproduced the
C++ and C headers from the comparison frontend byte for byte across all
13 suites. The isolated probes and the new source example used the updated
frontend directly.

All 275,124 results per implementation per profile matched the handwritten
C++ and independent calculations at O0, O2, O2 with builtins disabled,
ASan with UBSan, and standalone LSan. Memcheck passed. The separate
[native comparison](scalar-owner-access/native.json) covered 54,480 C++
results and 5,448 C import results per profile. The fallback, layout,
sort and transfer suites passed GCC O0, GCC O2, Clang O2, Memcheck,
ASan, UBSan and standalone LSan. The layout suite ran again after the
iterator change.

Koichiro 0.4.4 release revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`
had SHA-256 `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Its coverage reporting and local IR interchange
changes were reviewed separately. Checks used the release binary.

Before native compilation, the comparison frontend passed ownership,
bounds and initialization checks in 12 groups of 21 translation units.
Koichiro verified 20/105 modeled functions in these groups. Rechecking the
two updated units together verified 2/5. Grouping limits cross-unit visibility.
Comparison units additionally enabled reference checks. The final fixed
suites had no Red findings or unsafe vouches. Generated units verified
118/122 modeled functions, including 13/17 in [moves](scalar-owner-access/moves.json)
and 17/17 in [ranges](scalar-owner-access/ranges.json). The isolated
wrapper and ordinary reference each reported zero modeled functions.
The checked reference verified 1/1. Machine-code agreement alone establishes
no memory safety guarantee.

## Reproduction

Use the [scalar regression commands](scalar-ranges.md#reproduce) and set
`previous` to the driver from the previous measurement. Each driver uses
the frontend next to the current driver. The extended storage probe
requires the current frontend.

```sh
go test ./kir -count=1 -run '^TestOwnedArray(Fallback|Layout|Sort|Transfer)NativeSafety$'
python3 -B scripts/measure-scalar-instructions.py --driver "$driver" \
  --before "$previous" --koichiro "$KIR_KOICHIRO" --suite moves \
  --kernel reorderList --report build/moves-clang.json
python3 -B scripts/measure-scalar-instructions.py --driver "$driver" \
  --before "$previous" --koichiro "$KIR_KOICHIRO" --suite ranges \
  --kernel exchangeItem --kernel rotateReverse --report build/ranges-clang.json
```

Use `--cxx g++` for GCC and `--retain-allocations` for the Clang profile
with builtins disabled. Choose a distinct report path for each run.
