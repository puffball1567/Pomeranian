# Ownership transfers in control expressions

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/loop_guard_ownership/main.pome)
and its [handwritten C++ counterpart](../../internal/cppfrontendtest/testdata/loop_guard_ownership/reference.cpp)
move unique owners into functions called by `while` conditions and a `switch`
subject. Scalar owners and owning records take independent paths through zero
and repeated iterations, early exits, resumed loop conditions, short-circuit
evaluation and case fallthrough. A separate counter exposes how often the
consuming calls execute. The comparison uses 64 signed seeds and 12 bit inputs.

Loop bodies and false exits observe the condition's ownership effects. Before
repeating the condition, normal and `continue` paths must restore every owner
available at its entry. Switch labels, direct case entry and the no-match exit
start after subject evaluation. Case bodies join direct and fallthrough paths
before reading any owner. Case labels preserve outer ownership.

The rejection tests cover missing restoration on normal and `continue`
backedges, reads of moved values, live reference conflicts, nonmatching switch
paths, direct dispatch into a fallthrough target, and consuming case labels.
The [KIR transport test](../../kir/loop_joins_test.go) exercises accepted and
rejected modules independently of the parser.

## Checker and toolchain

Koichiro was built in release mode with Nim 2.2.10 from the archived commit
`197d549d7e42098ebeb5349c57f3660f65d02d44` and tree
`ed79506c806fc9d9707b1159c51b93f61e808bcc`. This is the checker source used in
the previous development verification. Local checker changes for moved-from
class values and `@valid_after_move` were outside this run. The executable
reports `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and has
SHA-256 `3e9f253da28f0a07f1da1b4cc586b88a8623f78c4a8a8f8e224721cefa9f2990`.
The host used Linux x86-64, Go 1.26.10, Clang 14, GCC 11.4 and Valgrind 3.18.1.

## Results

| Verification | Result |
| --- | --- |
| Frontend gate | Koichiro reported zero Red findings across 246 translation units and 876 function-name entries before native compilation. Ownership, bounds and initialization were enabled file-wide. |
| Handwritten C++ comparison | All 768 outputs matched with Clang at `-O0` and `-O2` and GCC at `-O2`. All twelve invalid source cases were rejected without C++ output. |
| ASan, UBSan and Valgrind | The generated control-expression workload passed at both optimization levels. Valgrind reported zero errors and zero live bytes when the frontend emitted KIR. |
| Standalone LSan | All 768 outputs matched with no leak report at both optimization levels outside the sandbox. The positive control found a 32-byte leak. Sandboxed LSan subtests encountered the ptrace restriction. |
| Public commands | `pomec check`, `emit` and `run` passed with nine verified memory functions, zero Red findings and output `1809`. The CLI matrix rejected ten Red reports. |
| Regression suite | Borrowing loops, loop joins, terminal switches, native controls, for declarations, all bounded scalar payload widths and checker-gate failures passed. Compiler ASan/UBSan and Valgrind subtests passed. Bounded-loop and loop-join cases each exercised 1,550 inputs per capacity with zero slots left occupied. |

The broader bounded-loop regression exposed an undeclared storage effect for
`has()` and a dependent `memcpy` width that Koichiro could not validate. The
generated bounded pool now declares `has()` as non-invalidating and copies
payloads through fixed-size, compile-time-indexed byte arrays. The slot size
and alignment match the previous layout on the verification host. An object
symbol audit found no allocation or lock fallback. The bounded CLI workload
passed with bounds checks enabled and zero Red findings. A separate bounded
payload check preserved binary32 negative zero and binary32/binary64 NaN
payloads through construction, reads and writes under ASan/UBSan and standalone
LSan at both optimization levels.

## Reproduce

```sh
go test -buildvcs=false ./kir -run '^TestLoopJoinsConsumingCondition$' -count=1
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendLoopGuardOwnership' -count=1 -v -timeout=30m
```
