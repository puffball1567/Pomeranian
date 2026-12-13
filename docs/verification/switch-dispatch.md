# Ownership transfers in runtime switch labels

A runtime `case` expression may transfer a move-only argument to a call.
Each comparison sees the effects of the subject and earlier unsuccessful
comparisons. A match skips later comparisons. Default dispatch sees all misses,
even when the default appears first. Fallthrough skips the next comparison and
ends the preceding case's local lifetimes.

## Test design

- The [Box and record program](../../internal/cppfrontendtest/testdata/switch_dispatch/main.pome)
  records the order of consuming calls as decimal digits. It covers a moving
  subject, early matches, a middle default with fallthrough in both directions,
  a missing default, explicit replacement, a short-circuited boolean label,
  loop continues and return paths. The [C++ reference](../../internal/cppfrontendtest/testdata/switch_dispatch/reference.cpp)
  uses ordered branches and scalar snapshots for the retained values.
- The [native class program](../../internal/cppfrontendtest/testdata/native_switch_dispatch/main.pome)
  passes move-only counters to label calls. The result includes the number of
  live resources inside each selected body and counts of creations, releases
  and survivors after return. The [C++ reference](../../internal/cppfrontendtest/testdata/native_switch_dispatch/reference.cpp)
  uses the same imported C++ class directly. Its binding contracts remain trusted.
- The [KIR tests](../../kir/switch_dispatch_test.go) check grouped values,
  stable encode/decode, early entry, prior misses, default and fallthrough.
  The [source tests](../../internal/cppfrontendtest/switch_dispatch_test.go)
  check both successful execution and rejection before C++ output.

Each program receives the same 64 signed seeds and 12 bit patterns. This is
1,536 comparisons across two programs. Multiple bit patterns take the same
branch. The count measures input rows, not independent paths or language coverage.

## Checker and toolchain

Linux x86-64, Go 1.26.10, Clang 14.0.0, GCC 11.4, C++20, Valgrind 3.18.1
and Nim 2.2.10. Both checkers were built in release mode from archived commits.
Both report `koichiro 0.4.2 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.

| Role | Revision | Binary SHA-256 |
| --- | --- | --- |
| Candidate | `b814db5db5ae8b9f7014107db7d683c0637946d4` | `94781424f4bf3409cf745221d45269c8f44a98a8e085534a81e8d08e6d7cddcc` |
| Development baseline rebuilt for comparison | `197d549d7e42098ebeb5349c57f3660f65d02d44` | `8a16170c12d3e7d15e480b4eea307173c9de7b5f0c16c523ab5bbfceab38b1cf` |

The candidate tree is `441da28de7305da2cb9b76df71890a6d57f0e628`.
The C++ checker now follows nontrivial user classes through moves. It checks
the new `@valid_after_move` declaration against the class definition. No such
declaration was added to imported owners. Their post-move state is private
to the underlying library. The report envelope and target selection remain
compatible with this test profile.

## Candidate results

| Check | Observed result |
| --- | --- |
| Frontend gate | 246 translation units, 876 function-name entries with ownership, bounds and initialisation enabled file-wide. 95 memory functions, 25 verified, zero Red and no unsafe vouches. |
| Generated programs | Public checks reported 10 of 10 and 8 of 8 memory functions verified, respectively. Both had zero Red. `pomec run` printed `7101234567` and `98220`. |
| Differential execution | Both programs matched handwritten C++ on all rows with Clang at `-O0` and `-O2`, and GCC at `-O2`. Thirteen invalid source programs produced the expected KIR errors and no C++ output. |
| Generated program memory | ASan/UBSan and full Valgrind checks passed at both optimization levels. Standalone LSan was blocked by ptrace in the sandbox. Separate runs outside the sandbox found the 32-byte control leak, then matched all rows with no leak report for either program at either optimization level. |
| CLI | Quickstart, module and native-string check/emit tests passed. Ten Red report paths were blocked. Missing, malformed and vouched checker reports were rejected. |
| Regression boundary | The candidate blocked the existing native loop effects and library tests before compilation. See the [standalone reassignment reproducer](koichiro-class-loop.md). It remains outside the verified development baseline. |

The initial frontend check reported 20 findings in ten files. The revised
frontend constructs spread segments, template arguments, template text and
setter trees in their destinations. Wrapping an existing expression replaces
its previous value explicitly. The new tests also exposed lost branch
information when selecting an integer case index before running earlier
bodies. The [ordered dispatch emitter](../../kir/switch_dispatch_cpp.go)
keeps those tests next to their bodies and shares a suffix for connected
middle defaults. The generated program still requires a clean checker report.

Regression checks passed for array and record spreads, pattern ranges, class
operators and static setters, owning flat-map results, borrowed captures,
template literals, native class template shapes, decision declarations,
loop control expressions and switch joins. Bounded switch joins exercised
1,550 inputs at each of capacities 0, 1 and 2 with zero occupied slots after
return.

## Development baseline comparison

The rebuilt baseline passed the native loop effects test and the separate
C++ and C ABI library test. The latter balanced construction and destruction
with zero survivors across 1,550 inputs. Both 768-row dispatch comparisons,
all thirteen source rejections, loop control expressions, switch joins and
checker failure tests also passed. Standalone LSan subtests skipped after
the sandbox denied ptrace. The separate leak checks above cover the two
new programs. The checker was explicitly selected for each run. The compiler
does not retry with another checker after Red.

## Frontend instrumentation

An additional PIE build of the ASan/UBSan frontend exited with signal 11
on the for-decision and class-operator inputs without a sanitizer diagnosis.
The cause is unresolved. That configuration receives no pass credit.
Relinking the same instrumented objects as a non-PIE executable and running
the ordinary frontend under full Valgrind both passed eleven inputs with
byte-identical KIR. They covered selection and loop conditions, switch
dispatch, array and record spreads, class operators and setters, fixed
flat-map, pattern ranges and template strings.

## Reproduce

```sh
go test -buildvcs=false ./kir -run '^TestSwitchDispatchOwnership$' -count=1
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendSwitchDispatch' -count=1 -v -timeout=30m
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeControls$' -skip '/CompilerMemory$' -count=1 -v -timeout=30m
```
