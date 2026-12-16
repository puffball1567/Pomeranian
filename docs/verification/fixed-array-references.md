# Whole fixed array references

## What the comparisons exercise

- [Whole arrays and rows](../../internal/cppfrontendtest/testdata/fixed_array_references/main.pome)
  and the [C++20 reference](../../internal/cppfrontendtest/testdata/fixed_array_references/reference.cpp)
  use a pointer and a const view of the same row, return a snapshot, update
  a row through an rvalue reference, and mutate a struct in an array.
  The inputs include both array literals and results returned by value.
- [Row lifetime](../../internal/cppfrontendtest/testdata/fixed_array_lifetime/main.pome)
  and the [C++20 reference](../../internal/cppfrontendtest/testdata/fixed_array_lifetime/reference.cpp)
  bind a row through a pointer, replace the entire matrix, then write
  through the existing reference. A separate copy retains its original
  value. The code also passes a zero-length array by const reference.

The [source syntax](../cpp-local-aliases.md#whole-fixed-arrays-and-rows)
keeps the extent in the type. An inline C array in a native struct
cannot be used as a whole `std::array` object. The [source rejection
tests](../../internal/cppfrontendtest/fixed_array_references_test.go)
cover both whole members and partial rows.

## Environment and static checks

The verification used Linux x86_64, Go 1.26.10, Clang 14.0.0,
GCC 11.4.0, Valgrind 3.18.1 and the [Koichiro v0.4.4 release build](koichiro-v0.4.4.md).
The release commit was `c7d83e383290f446916c45ff8b383e33d7d84fb3`
and the checker SHA-256 was
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The comparison checkout at `720c49b6be520c99b484e0e1761caaab55c7880a`
had the same committed tree. Unreleased changes to coverage reporting
were excluded from the executable.

The static positive control passed before C++ compilation. All 251
frontend translation units reported file-wide ownership, bounds and
initialization checks, with 906 function-name entries, 104 memory
functions, 26 verified and zero Red findings. The generated fixtures
also enabled file-wide reference checks. The two generated probes
reported 29 and 25 function-name entries respectively and zero Red.
Neither probe contributed to the memory-function count.

The hosted emitter adds `@invalidates()` to the fixed-array access helpers
and eligible leaf functions. This permits element writes while checking
that the call does not release or relocate the storage. Removing only
the annotation above the generated `Replace` definition in the row
lifetime example produced `REF_UNPROVEN` and status 1. That control
was analyzed without compiling or executing it.

## Differential and memory checks

Both fixtures used the same 768 input pairs, combining 64 signed inputs
with 12 bit patterns. For each fixture the handwritten C++20 outputs
agreed under Clang and GCC. The generated programs matched those outputs
in every profile below. All 17 invalid source programs were rejected
before KIR output.

| Profile | Optimization | Whole arrays and rows | Row lifetime |
| --- | --- | --- | --- |
| Clang UBSan | O0 and O2 | Pass | Pass |
| GCC UBSan | O2 | Pass | Pass |
| Clang ASan and UBSan | O0 and O2 | Pass | Pass |
| Clang LSan | O2 | Pass | Pass |
| Valgrind Memcheck, full leak check | O0 and O2 | Pass | Pass |

## Static regression checks

All 41 selected KIR tests passed. The [array reference tests](../../kir/cpp_fixed_array_reference_test.go)
exercise round trips for six parameter modes, direct row selection, and
rejection of const writes and inline array reinterpretation. The contract
test checks that a direct call, indirect call or managed value prevents
the automatic storage declaration. The other tests cover array reads,
writes, indexing, layout, native structs and reference effects.

## Frontend memory checks

Each fixture printed `42` via `pomec run`. Memcheck on the frontend
produced byte-identical KIR to the ordinary run. Changing the documented
example to `Increment(grid[2])` produced a bounds diagnostic and no KIR.

| Input | Allocations | Frees | Live bytes at exit | Errors |
| --- | ---: | ---: | ---: | ---: |
| Whole arrays and rows | 7,623 | 7,623 | 0 | 0 |
| Row lifetime | 2,996 | 2,996 | 0 | 0 |
| Out-of-range row | 685 | 685 | 0 | 0 |

## Optimized code

Each compiler used `-std=c++20 -O2` on both versions of the
[same probe](struct-aliases.md#optimized-code-comparison). The table
counts only the instruction bytes of the `probe` symbol.

| Example | Compiler | Generated | Handwritten | Identical bytes |
| --- | --- | ---: | ---: | --- |
| Whole arrays and rows | Clang | 54 | 54 | Yes |
| Whole arrays and rows | GCC | 44 | 69 | No |
| Row lifetime | Clang | 12 | 12 | Yes |
| Row lifetime | GCC | 13 | 13 | Yes |

Instruction size alone does not establish execution speed.

## Reproduction

Use the [versioned checker](../getting-started.md#select-a-fixed-koichiro-release)
on a host with working LSan and Valgrind. Inspect the logs for skipped modes.

```sh
go test -buildvcs=false ./kir -count=1 -v \
  -run '^Test(CPP.*Alias.*|NativeStruct.*|.*ArrayIndex.*)$'
go test -buildvcs=false ./kir -count=1 -v \
  -run '^Test(CPPArrayRead.*|ArrayUpdateRoundtripAndTargets|ArrayUpdateValidationBoundaries|GenericFixedArrayTypes|FixedArrayLayoutOffset|NestedArrayWrite.*|SourceReferenceEffects)$'
go test -buildvcs=false ./internal/cppfrontendtest -count=1 -v -timeout=25m \
  -run '^TestCPPFrontend(FixedArrayReference.*|RRefParameter.*|ArrayElementAlias.*|StructAlias.*|StructFieldAliases|LocalAlias.*|LocalReferences|LocalPointers|AliasParameter.*|NativeStructArrayValue.*|GateFailures|Koichiro)$'
```
