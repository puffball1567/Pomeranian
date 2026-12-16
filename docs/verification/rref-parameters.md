# C++ rvalue reference parameters

## Scope

The [source fixture](../../internal/cppfrontendtest/testdata/rref_parameters/main.pome)
and [handwritten C++20 implementation](../../internal/cppfrontendtest/testdata/rref_parameters/reference.cpp)
cover explicit conversion of named storage, nested struct and pointer
projections, const access, value returns, and temporary arguments.

The `Pair` calls distinguish an alias from a computed value. In the first
call both arguments designate one field. The write through the second
parameter is visible through the first parameter. In the second call,
the computed first argument must be evaluated before the second argument
increments the field. The reference implementation saves this value
before the call to avoid relying on C++ argument evaluation order.

## Checker and environment

Linux x86_64, Go 1.26.10, Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1.
The selected [Koichiro v0.4.4](koichiro-v0.4.4.md) executable was built
from `c7d83e383290f446916c45ff8b383e33d7d84fb3`. Its SHA-256 was
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean development checkout at `720c49b6be520c99b484e0e1761caaab55c7880a`
had the same source tree.

The static positive control passed before frontend compilation. Koichiro
checked 251 translation units for ownership, bounds and initialization,
reporting 906 function-name entries, 104 memory functions, 26 verified
and zero Red. The generated fixture and reference probe also enabled
file-wide reference checks. They reported 29 and 8 function-name entries
respectively and zero Red. Neither probe contributed to the memory-function
count.

## Differential and memory checks

The handwritten Clang and GCC builds agreed on all 768 inputs, formed
from 64 signed inputs and 12 bit patterns. Each generated profile matched
every result. All eight profiles ran without skips.

| Profile | Optimization | Result |
| --- | --- | --- |
| Clang UBSan | O0 and O2 | Pass |
| GCC UBSan | O2 | Pass |
| Clang ASan and UBSan | O0 and O2 | Pass |
| Clang LSan | O2 | Pass |
| Valgrind Memcheck, full leak check | O0 and O2 | Pass |

The [negative tests](../../internal/cppfrontendtest/rref_parameters_test.go)
rejected 19 programs before emitting KIR. These include a named rvalue
parameter forwarded without `move`, const writes, invalid storage paths,
width mismatches, owners and public signatures. The driver refused to
emit the fixture without Koichiro.

## Frontend and KIR checks

The [documented example](../cpp-local-aliases.md#rvalue-reference-parameters)
and the full fixture both printed `42` through `pomec run`. All 28 selected
KIR tests passed, including the native LSan argument evaluation check.
Separate frontend Memcheck runs produced the following results.

| Input | Allocations | Frees | Bytes at exit | Errors |
| --- | ---: | ---: | ---: | ---: |
| Full fixture | 6,967 | 6,967 | 0 | 0 |
| `Forward(alias, step)` without `move` | 4,811 | 4,811 | 0 | 0 |

The first run produced the same KIR as the ordinary run. The second
returned status 1 with a diagnostic and no KIR output.

## Struct value return

The following standalone input reproduces a diagnostic on the release
checker with `koichiro --format=json input.cpp -- -std=c++20`.

```cpp
// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
struct Cell { int count; };
Cell copy(Cell&& cell) {
  return cell;
}
```

The checker reports `REF_RETURN_UNDECLARED` even though the function
returns an independent object with only an integer field. An explicit
`return Cell{cell.count};` passes. The handwritten fixture uses that form.
The emitter keeps the [explicit value copy](struct-aliases.md#value-return-checks)
for plain struct returns. No borrow annotation or checker exclusion was added.

## Optimized code

Both probes use the [same entry point](struct-aliases.md#optimized-code-comparison)
and `-std=c++20 -O2` on x86_64. The comparison uses only instruction
bytes for the `probe` symbol after Koichiro checks on each source.

| Compiler | Generated | Handwritten | Result |
| --- | ---: | ---: | --- |
| Clang | 65 bytes | 65 bytes | Identical instructions |
| GCC | 74 bytes | 73 bytes | Different instructions |

These measurements describe one optimized function. They do not measure
elapsed time or establish general performance parity.

## Reproduction

Use the [versioned checker](../getting-started.md#select-a-fixed-koichiro-release)
on a Linux host with LSan and Valgrind. Inspect verbose output for skips.

```sh
go test -buildvcs=false ./kir -count=1 -v \
  -run '^Test(CPP.*Alias.*|NativeStruct.*|.*ArrayIndex.*)$'
go test -buildvcs=false ./internal/cppfrontendtest -count=1 -v -timeout=25m \
  -run '^TestCPPFrontend(RRefParameter.*|ArrayElementAlias.*|StructAlias.*|StructFieldAliases|LocalAlias.*|LocalReferences|LocalPointers|AliasParameter.*|NativeStructArrayValue.*|GateFailures|Koichiro)$'
```
