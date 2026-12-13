# Numeric conditions and hosted tasks in control flow

## Reproduction

From the repository root, select the checker by absolute path.

```sh
go test -buildvcs=false ./kir -run '^TestTaskControl' -count=1
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NumericConditions|TaskControls)' -count=1 -v -timeout=25m
```

The native test package checks the frontend before compiling it. Each
comparison also checks the handwritten and generated C++ translation units
before compiling them. The driver supplies 64 signed seeds and 12 bit patterns
per program. Multiple rows can exercise the same path.

## Numeric conditions

The [source program](../../internal/cppfrontendtest/testdata/numeric_conditions/main.pome)
uses scalar expressions in `if`, `else if`, `while`, `for` and `do…while`.
Its [C++ reference](../../internal/cppfrontendtest/testdata/numeric_conditions/reference.cpp)
uses native contextual conversions. The score distinguishes each integer
width and both floating widths. Inputs include signed zeros, infinities,
subnormal values and NaNs. A call counter checks evaluation order and count
through loop updates and continues. An owner-consuming call checks that
testing its result does not repeat the call.

The [negative cases](../../internal/cppfrontendtest/numeric_conditions_test.go)
check moved values, missing restoration on loop backedges, strings, records,
boolean bindings and ternary expressions. The frontend lowers numeric decisions
to a comparison with zero in their own type. KIR still requires boolean guards.

## Hosted tasks

The [source program](../../internal/cppfrontendtest/testdata/task_controls/main.pome)
returns a copied record from an asynchronous worker. The
[C++ reference](../../internal/cppfrontendtest/testdata/task_controls/reference.cpp)
uses `std::shared_future` directly. Both select a handle using a result field,
replace it in a loop, cross a switch fallthrough or continue, and join saved
aliases after clearing another handle. Results depend only on published
values. These comparisons assume successful task creation.

The [source rejection tests](../../internal/cppfrontendtest/task_controls_test.go)
cover worker restrictions in subjects, labels, cases and unreachable loops,
case scope, mismatched results, storage limits and bare handle tests.
[KIR tests](../../kir/task_controls_test.go) cover round-trip encoding,
thread requirements and rejection of unsupported generic arguments.

## Checker and toolchain

Linux x86-64, Go 1.26.10, C++20, Clang 14.0.0, GCC 11.4 and Valgrind 3.18.1.
Koichiro was built in release mode with Nim 2.2.10 from the clean archived
revision `cde468df5460f4be1e9fcc75e49eac550a94c596`.

- Version output was `koichiro 0.4.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
- Binary SHA-256 was `a62e5415ecba4f35738cfc1ee3b5ed483ff3f0e8bea2bcb8c1060cb89a9ded10`.
- Relative to the verified development baseline `197d549d`, the checker
  tracks nontrivial class moves and checks `@valid_after_move` declarations.
  Neither extension requires a change to the JSON gate, native borrow
  contracts or target options here. No exemption was added for task state.
  [Issue 42](koichiro-class-loop.md) still limits this candidate.

## Results

- The frontend gate covered 246 translation units and 877 function-name
  entries with file-wide ownership, bounds and initialization checks.
  The report counted 97 memory functions, 27 verified and zero Red.
- The public check and run commands verified 9/9 memory functions for numeric
  conditions and 8/8 for task control, with zero Red. The respective outputs
  were `2408` and `1501`. Full Valgrind checks of the frontend on these inputs
  produced byte-identical KIR to ordinary execution.
- The CLI verification matrix passed quickstart, modules and native strings,
  rejected all ten simulated Red paths and rejected an incompatible data model.
- Both handwritten programs agreed under Clang and GCC at `-O2`. Generated
  code agreed with the references on 768 rows per program, 1,536 rows in
  total, under Clang at `-O0` and `-O2` and GCC at `-O2`. These counts describe
  the input matrix, not unique branches or whole-language coverage.
- Both generated programs passed UBSan, combined ASan/UBSan and full Valgrind
  at both Clang optimization levels. The independent LSan control reported
  its expected 32-byte leak before each `-O2` leak check. Neither program
  produced a leak report. The task program also passed GCC ThreadSanitizer
  after the race control succeeded. LSan and TSan results come from a run
  with the required tracer and address-layout permissions. Skipped sanitizer
  modes on restricted hosts provide no evidence.
- All 17 negative inputs were rejected with the expected diagnostic and
  no output. The case-scope test encloses its declaration in braces so
  the use from a different case reaches name resolution.
- Existing checks passed for last-handle cleanup across 64 iterations,
  task allocation failure, prohibited native workers, declaration conditions,
  transferred loop guards, switch dispatch and malformed checker reports.
  The automatic cleanup test also passed ThreadSanitizer. The documented
  [task example](../cpp-tasks.md#control-flow) returned 42 for a task
  incrementing 41.

The final restricted rerun passed the comparison and diagnostic tests for
both programs, constant expressions and destructuring. Its three standalone
LSan modes skipped because the tracer control was unavailable. The positive
LSan results above apply only to the two new programs.

This selection does not certify other targets, arbitrary worker graphs,
every scheduling interleaving or all C++ conversions.
