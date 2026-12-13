# Borrowed ownership loop verification

Date: 2026-11-04.

This batch admits scalar Box, flat owning-record, bounded-owner and immutable
Ref values in while/for/do loops. Outer owners cannot be consumed on any guard
or body path. Iteration-local owners may be transferred or returned; normal
constness, alias, moved-state and lexical reference checks remain mandatory.
See the [language contract](../cpp-borrow-loops.md).

## Behavioral corpus

| Scope | Compared observations | Native modes |
| --- | --- | --- |
| Borrowed loop composition | 1,550 inputs; complete strings with 21 numeric values, long/NUL labels, nested text and array contents; nine payload families with four values each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded iteration locals | 1,550 inputs at capacity 0/1/2; five values/flags and zero occupied slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results, with no private owner/Ref in public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing reference selection | 1,550 inputs; complete strings, alias/null identity and nine payload families | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | 42 after six field-observation/replacement iterations | Clang O2 with UBSan, ASan/UBSan, full Valgrind |

The finite corpus combines 13 boundary/interior values, the inclusive -512..512
sweep and 512 seeded signed bit patterns. Main arithmetic uses remainder 1000;
iteration counts use absolute remainder 6, so zero through five iterations are
covered without unbounded workloads. Typed paths retain full-width values and
fixed-width wrapping for boolean and signed/unsigned 8/16/32/64-bit payloads.
Comparisons use full bytes and numeric values, not checksums or tolerances.
This is not exhaustive integer-domain coverage.

The handwritten Go oracle uses ordinary structs, field pointers, loops and
updates. Guard counters distinguish false-entry, continue, break and normal
exit paths. Workloads cover while guards, for posts, body-first do/while,
nested loops, local owner consumption/return, selected/local/outer views,
whole-record replacement, early scalar returns and callback-local loops.
Snapshots preserve metadata/text/array observations after owner updates. The
oracle does not reproduce the compiler's analyzer or emitter.

Bounded loops keep two owner descriptors in a body activation, exercise absence
at capacities zero/one, transfer a local owner on non-continue paths, then
allocate in subsequent iterations and after the loop. The handwritten reference
models logical availability explicitly rather than Go GC timing. Zero occupied
slots after every call independently checks automatic release and reuse.

## Validation and compiler memory

Fourteen new source flows reject without partial C++: three in the frontend,
eleven in checked KIR. They cover outer transfers/spreads, conditional exits,
consume-then-reinitialize, conflicting transient aliases, outer/selected live
reference mutation, consuming a containing-loop local from a nested loop,
previously moved origins, local use after transfer, temporary reference bases,
scope escape and Ref capture. Existing Box, owning-record and Ref rejection
groups also run. Their old blanket loop rejection cases now reject outer-owner
consumption, preserving the new borrowing allowance.

Compiler-memory fixtures comprise **15 graphs**: one accepted three-module
graph, three frontend rejections and eleven raw frontend successes that must
fail subsequent checked KIR. They are recreated inside their compiler-memory
subtest lifetime. Instrumented compiler output must preserve baseline KIR
bytes, diagnostics and ordinary exit status; rejected source flows are never
compiled into native workloads.

KIR transport/emission tests cover **18 combinations**: nine payload families
with either an iteration-local view or an existing outer view. Additional
checks cover outer transfers through declarations/calls/returns/selected values,
guards, nested loops and exiting branches; fresh/local replacement; live outer
reference protection; ended local reference scopes; capability/type boundaries;
and the formerly forbidden local-owner/temporary-observation loop shapes.
The scalar-only helper remains conservative for generic/copyability proofs.
Thirty-five selected KIR ownership/control-flow tests pass, including the new
loop tests and existing generic loops, references, owner selection, field
replacement, metadata, lazy ownership, void flow and while boundaries.

## Implementation and limits

At the revision tested here, the borrow-loop validator checked every pre-existing
move-only name against structural transfers and inferred callee consumption,
including nested and exiting paths. Ordinary ownership flow validates an
activation's local states. No outer consumption can occur, so zero iterations
and all backedges preserve outer availability; an already moved outer value
does not become available merely because the loop might reinitialize it.

The existing [loop value walker](../../kir/validate_statements.go) is shared by
the conservative scalar helper and the new admission boundary. Source parsing,
for/do lowering and C++ RAII scopes already preserve evaluation and cleanup.
There is no C++ frontend source change, new KIR opcode, runtime borrow flag,
reference count or manual release. General outer-owner transfer/reinitialization
joins, native-object/shared/task loop values and owner-bearing switch joins
remain outside this expansion. Strict freestanding still rejects hosted owners;
bounded slots do not establish total heap, stack or execution-time limits.

Thirteen partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**, or **4.2% fully closed goals / 100% first-use reach**.
Selected low-level rows remain 6 closed / 20 partial / 11 pending; high-level
rows remain 0 closed / 18 partial / 0 pending. These are explicit-scope counts,
not overall completion, exhaustive C++ syntax coverage or effort estimates.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendBorrowLoops$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(BorrowLoops.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|OwnerFieldReferences.*|VoidOwnershipFlow|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|LoopBodyStartRejectsUnrelatedShapes)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Checker provenance

Kenbi revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. A fresh **21-file**
working source/package snapshot is rebuilt with Nim 2.2.10. Sorted, indented
JSON manifests use no final newline.

- Checker source/package manifest SHA-256:
  `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Rebuilt release checker binary SHA-256:
  `17facd8bc0cd66c41eaf52a7eb4587bf8a1a0b2b9f7181486ca40e8a01698cc4`.
- Frontend source/header manifest: **288 files**, relative keys, SHA-256
  `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

The mandatory gate checks **161 translation units / 541 reported function-name
entries**, with file-wide ownership, bounds and initialisation, zero unchecked
entries, zero findings and zero unsafe vouches before frontend compilation.
Static-only double-free, unvalidated-index and uninitialized-read controls run
first and are never compiled. Generated owner-bearing application/library/client
code passes its ownership gate before compilation. The frontend's modeled
counters remain `memoryFunctions=0, verified=0`; this is a development gate,
not a whole-compiler static safety proof. See [configured boundaries](../koichiro-configured-safety.md).

The direct `kenbi` CLI is used without `knbp`. This does not enable configured
C++ effects verification, manual blocks, WCET or hardware guarantees.

## Executed results

The corrected focused frontend package passes in **730.702 seconds**, including
its mandatory pre-compilation gate. The feature root takes **597.27 seconds**:
inputs/ordinary frontend build **212.05**, effects **23.66**, bounded capacities
**25.77**, separate library **18.59**, reference-selection regression **21.39**,
Ref/record/Box rejections **0.09/0.05/0.06**, example **4.53**, and compiler memory
**291.07 seconds**. Compiler ASan/UBSan takes **261.65** and full Valgrind
**29.17 seconds**. All 15 compiler graphs preserve baseline KIR bytes,
diagnostics and ordinary exit status.

All executed generated-code and C++ frontend memory modes pass without reported
memory errors or leaks. Full Valgrind treats every leak kind as an error with
exit 99. ASan uses `detect_leaks=0`. Seven LSan groups skip after runtime controls
report the ptrace restriction: effects, three bounded capacities, library,
reference-selection regression and compiler memory. They provide **no leak-free
evidence**; executed full Valgrind supplies leak evidence for exercised paths.
No workload intentionally crashes or reaches a native loop/allocation failure
limit.

Focused KIR checks pass in **0.173 seconds**. Thirty-five selected pure KIR
ownership/control-flow tests pass in **0.546 seconds**, including revised type
diagnostics. Related packages pass: sourcecompiler **0.062**, sourcecli **0.023**,
cppbindings **0.116**, hakuryu **0.007**, kir-source **0.006**, and the regenerated
coverage report **11.661 seconds**. Printf vet passes for KIR, frontend tests and
these packages. These are focused checks, not a full regression suite or
unrestricted-vet claim. Build/test durations establish no application throughput,
WCET or total stack/heap bounds.

The public CLI emits checked KIR with loop statements and executable C++ for
the runnable example. Kenbi checks that C++ before compilation: file-wide
ownership with 28 function entries, zero unchecked entries/findings/vouches.
Bounds/initialisation are off for this generated example gate, unlike the
frontend gate above. Clang O2, ASan/UBSan and full Valgrind then return exactly
`42\n`. Strict freestanding rejects the same hosted source without C++ output.

An initial batch rejected a mutable trace declared const and an unused import
whose module was absent. These fixture errors were corrected; that batch is
not counted as a passing batch. The complete corrected run includes all native
and compiler-memory groups. Coverage reports retain the original goal
denominator and do not promote a partial goal to fully supported.

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,400 files /
340,564,246 logical bytes** (about 324.8 MiB). No other temporary
prefixes were removed.
