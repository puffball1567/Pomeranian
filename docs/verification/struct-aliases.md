# Native struct reference and pointer verification

## Scope

The [struct parameter fixture](../../internal/cppfrontendtest/testdata/struct_aliases/main.pome)
and its [C++20 reference](../../internal/cppfrontendtest/testdata/struct_aliases/reference.cpp)
pass the same object through mutable and read-only parameters. The test
updates nested fields and an inline array, passes a field to another
function, and restores a member from an independent by-value copy.

The [field alias fixture](../../internal/cppfrontendtest/testdata/struct_field_aliases/main.pome)
and its [C++20 reference](../../internal/cppfrontendtest/testdata/struct_field_aliases/reference.cpp)
bind local aliases to an inner struct and its scalar fields. A read-only
reference observes updates made through a pointer to the same field.

## Environment and checker

Linux x86_64, C++20, Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10.
The checker was the existing executable in the
[Koichiro v0.4.3 verification record](koichiro-v0.4.3.md).
The release revision is `c33e39689b158f3da297089602152d4f5363e67d`.
The executable SHA-256 is
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.

The frontend passed the positive control and file-wide ownership, bounds
and initialization checks. Generated code also required file-wide reference
checking. The source compiler rejected delivery without a checker.

| Checked input | Reported function-name entries | Memory functions | Verified | Red |
| --- | ---: | ---: | ---: | ---: |
| Frontend, 251 translation units | 904 | 104 | 27 | 0 |
| Generated struct parameter fixture | 28 | 0 | 0 | 0 |
| Generated field alias fixture | 22 | 0 | 0 | 0 |

Neither generated fixture contributes to the memory-function metric. These
checks do not establish general lifetime safety.

## Differential and memory tests

Each fixture matched the Clang and GCC reference outputs for every
combination of 64 signed inputs and 12 unsigned bit patterns. This gives
1,536 comparisons across the two fixtures. Repeated optimization and
instrumentation modes do not increase that count.

- Clang UBSan at O0 and O2, GCC UBSan at O2, Clang ASan with UBSan at O0
  and O2, standalone LSan and Valgrind Memcheck at O0 and O2 passed.
  LSan ran on a host outside the ptrace-restricted environment.
- Memcheck found no errors or live heap blocks at frontend exit for either
  fixture. It counted 7,687 allocations and frees for the parameter fixture
  and 4,479 of each for the field alias fixture.
- Both CLI entry examples returned `42`. The frontend rejected 18 invalid
  programs including temporaries, incompatible nominal types, nonzero
  pointer offsets and writes through read-only roots.
- The [KIR tests](../../kir/cpp_struct_alias_test.go) independently exercise
  field writes, forwarding, local bindings, serialization and value returns.
  For both a const pointer and a const reference, the returned copy retains
  its original field after the caller resets the source object.

## Value-return checks

In a minimal C++20 example with a single integer field, Koichiro 0.4.3
reported `REF_RETURN_UNDECLARED` for `Cell snapshot(const Cell& cell)`
with a body of `return cell;`. The declared result is an independent
`Cell`. The emitter makes this copy explicit with `return Cell{cell};`
when returning borrowed plain struct storage. Both Clang and GCC passed
the snapshot test with UBSan. No return-borrow annotation or checker
exclusion was added.

The same diagnostic affected the by-value string parameter of the byte
erasure helper in a translation unit with file-wide reference checks.
The helper now explicitly moves its owned buffer into the returned string.
A CLI program combining a struct field reference with string replacement
retained the input and correctly handled empty output and embedded zero bytes.

The inheritance regression matched 64 handwritten C++ construction,
mutation and destruction traces after this change. Its UBSan, ASan with
UBSan and Valgrind runs passed. The final sandboxed rerun skipped LSan
under ptrace. Both new struct fixtures had already passed standalone LSan
outside the sandbox, and their generated C++ remained byte-identical.
The inheritance rerun provides no standalone LSan result.

## Optimized code comparison

For each implementation, append an identical external probe to its own
translation unit. Replace `EVALUATE` with `evaluate` for the reference and
the KIR symbol of `Evaluate` for the generated source.

```cpp
extern "C" std::int64_t probe(std::int64_t x, std::uint64_t bits) noexcept {
  return EVALUATE(x, bits);
}
```

After checking each translation unit with Koichiro, compile with
`clang++ -std=c++20 -O2 -c`. Compare the instruction bytes of the
`probe` symbol using `objdump -d --disassemble=probe`.

| Fixture | Generated | Handwritten | Instruction bytes |
| --- | ---: | ---: | --- |
| Struct parameters | 30 bytes | 30 bytes | Identical |
| Local field aliases | 23 bytes | 23 bytes | Identical |

This comparison covers the two optimized functions on the stated toolchain.
It measures neither whole-program speed nor the cost of other workloads.

## Reproduction

Set `KIR_KOICHIRO` to the verified executable's absolute path. Run on a
host that supports LSan and inspect the verbose output for skipped modes.

```sh
go test -buildvcs=false ./kir -run '^TestCPPStructAlias' -count=1 -v
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontend(StructAlias.*|StructFieldAliases|LocalAliasGate|ClassInheritance.*)$' -count=1 -timeout 22m -v
```
