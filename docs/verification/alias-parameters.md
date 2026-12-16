# Scalar reference and pointer parameters

The [source fixture](../../internal/cppfrontendtest/testdata/alias_parameters/main.pome)
and [handwritten C++20 implementation](../../internal/cppfrontendtest/testdata/alias_parameters/reference.cpp)
exercise private calls over signed and unsigned scalar storage. The cases
cover two arguments designating the same object, read-only observation
after mutation, forwarding a pointer, projecting a pointee into a reference,
nested updates and a void function that toggles bits.

## Environment and gate

Linux x86_64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1.
The checker was the existing executable recorded for
[Koichiro v0.4.3](koichiro-v0.4.3.md), with release revision
`c33e39689b158f3da297089602152d4f5363e67d` and executable SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.

Koichiro ran before native compilation. The frontend gate included a
positive control. Ownership, bounds and initialization checks ran at file
scope. Both comparison programs also enabled reference checks.

| Checked input | Reported function-name entries | Memory functions | Verified | Red |
| --- | ---: | ---: | ---: | ---: |
| Frontend, 251 translation units | 902 | 103 | 26 | 0 |
| Generated program with comparison driver | 26 | 0 | 0 | 0 |
| Handwritten program with comparison driver | 7 | 0 | 0 | 0 |

The memory-function metric counts neither scalar program. The gate also
checks scope coverage. These results apply to the tested profiles and do
not establish general lifetime safety.

## Results

- Clang and GCC agreed on all 768 reference results, using 64 signed inputs
  from −32 through 31 and 12 unsigned bit patterns. Generated output matched
  all 768 under each tested mode.
- UBSan passed with Clang at O0 and O2 and GCC at O2. Clang ASan with UBSan
  passed at O0 and O2. Memcheck reported zero errors and zero bytes in use at
  exit at both optimization levels. The frontend also produced identical KIR
  under Memcheck with 3,945 allocations, 3,945 frees and zero errors.
- The sandbox blocked LSan under ptrace. A standalone Clang O2 LSan run
  outside the sandbox matched all 768 results and reported no leaks. The
  KIR evaluation-order LSan test also passed outside the sandbox.
- The source frontend rejected 21 invalid calls or signatures. The source
  compiler blocked C++ delivery when the checker was missing. The CLI
  returned `42` for the entry example.
- Existing local reference and pointer fixtures each matched 768 results.
  Their LSan subtests were skipped under ptrace in this run.

The [KIR tests](../../kir/cpp_alias_parameters_test.go) exercise serialization,
invalid alias metadata, the mandatory reference gate, read-only propagation
and evaluation order. The evaluation test snapshots the first value before
a second argument mutates the same object, then observes an update through
another parameter.

## Reproduction

Set `KIR_KOICHIRO` to the verified executable's absolute path. Use a host
where LSan can run and inspect the verbose output for skipped modes.

```sh
go test -buildvcs=false ./kir -run '^TestCPP(AliasParameter|LocalAlias)' -count=1 -v
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontend(Local(References|Pointers|Alias.*)|AliasParameter.*)$' -count=1 -timeout 24m -v
```
