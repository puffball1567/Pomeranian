# Feature progress

Each item describes one selected behavior. A family can remain partial while individual items close. See the [correspondence table](cpp-pomeranian-correspondence.md) for the broader acceptance criteria.

| Layer | Progress | Done | Open | Completed since start | Reopened |
| --- | --- | ---: | ---: | ---: | ---: |
| [low-level](#low-level) | `████░░░░░░` | 155/438 | 283 | +16 | 0 |
| [high-level](#high-level) | `██████░░░░` | 59/98 | 39 | +0 | 0 |

Version 3 · [Initial snapshot](../tools/coverage-report/milestones/v2-start.txt) · Counts measure checklist items. They do not estimate development effort or overall language coverage.

## Standards inventory

The previous low-level checklist closed 139 of 233 checks, including nine additions since [version 1](../tools/coverage-report/milestones/v1-start.txt). The expanded checklist keeps all of those goals. New checks start open until evidence is reviewed. Existing support for a related operation can coexist with an open check.

| Scope and reference | Families | Done | Open |
| --- | ---: | ---: | ---: |
| [C17 language](https://www.compsci.hunter.cuny.edu/~sweiss/resources/c17_draft_standard.pdf) · [checks](#c-environment) | 10 | 5/34 | 29 |
| [C17 library](https://en.cppreference.com/w/c/header.html) · [checks](#c-library-model) | 8 | 2/22 | 20 |
| [C++20 language](https://timsong-cpp.github.io/cppwp/n4861/) · [checks](#cpp-translation) | 21 | 1/64 | 63 |
| [C++20 library](https://timsong-cpp.github.io/cppwp/n4861/headers) · [checks](#cpp-library-support) | 19 | 2/58 | 56 |
| [C23 additions](https://en.cppreference.com/w/c/23.html) · [checks](#c23-types) | 3 | 0/11 | 11 |
| [C++23 additions](https://timsong-cpp.github.io/cppwp/n4950/) · [checks](#cpp23-language) | 4 | 0/16 | 16 |
| Original low-level families | 37 | 145/233 | 88 |

C17 and C++20 are the reference editions. The 2023 rows track additional work independently of compiler mode. C cases include importing headers and linking separately compiled units. Preprocessor cases can use the native preprocessor. Unsupported or unsafe operations can require a diagnostic. Conditional facilities require target capability checks.

Header names identify where to look for declarations. The [C++23 header tables](https://timsong-cpp.github.io/cppwp/n4950/headers) include C library wrappers. Compatibility aliases, individual overloads, optional profiles, defect reports and every paragraph of the standards have not been exhaustively audited. A header does not earn implementation credit by appearing here.

## Changes since the initial snapshot

- **Completed** [target-integers/targets](#target-integers) — Run width probes on each supported target ABI
- **Completed** [floating-values/transcendental](#floating-values) — Evaluate transcendental functions in constant expressions
- **Completed** [classes/delegation](#classes) — Chain delegating constructors
- **Completed** [inheritance/constructor](#inheritance) — Pass arguments to a base constructor
- **Completed** [layout/packed](#layout) — Validate packed foreign offsets
- **Completed** [c-abi/layouts](#c-abi) — Export aggregate layouts with matching offsets
- **Completed** [c-aggregate-layout/bits](#c-aggregate-layout) — Compare signed, unsigned and zero-width bit-field storage against the selected C compiler
- **Completed** [c-aggregate-layout/qualified-bit-fields](#c-aggregate-layout) — Round-trip const and fixed-width bit-fields through nested by-value C aggregates
- **Completed** [c-array-parameters/minimum](#c-array-parameters) — Enforce minimum extents on static array parameters
- **Completed** [c-array-parameters/declarator](#c-array-parameters) — Distinguish pointers to arrays from adjusted array parameters in C declarations
- **Completed** [c-call-boundary/prototype](#c-call-boundary) — Distinguish legacy unspecified parameters from a void parameter list under C17
- **Completed** [c-text/locale](#c-text) — Check locale-sensitive classification and collation against C
- **Completed** [c-io/stream](#c-io) — Preserve FILE ownership, positioning, buffering, EOF and error indicators
- **Completed** [cpp-memory-model/race](#cpp-memory-model) — Diagnose conflicting unordered accesses without executing a data race
- **Completed** [cpp-library-atomics/ref](#cpp-library-atomics) — Validate atomic_ref alignment, storage lifetime and exclusive access requirements
- **Completed** [cpp-library-atomics/wait](#cpp-library-atomics) — Verify wait and notification protocols without depending on scheduling order

## C import history

These items belong to the native functions family. Counts use the same ten-item set at each [verification checkpoint](verification/c-import-projections.md).

| Checkpoint | New behavior | Completed in this set |
| --- | --- | ---: |
| Dec 18, 2026 | Counted buffers, fixed buffers, direct callbacks and context callbacks | 4/10 |
| Dec 19 | Nullable fixed buffers | 5/10 |
| Dec 19 | Byte counts and checked strides | 7/10 |
| Dec 19 | Retained events and dependent handles | 9/10 |
| Dec 19 | Writable fixed and dynamic buffers with checked capacities | 10/10 |

## Family breakdown

Select a family to inspect its checklist. Each bar is rounded to ten steps. The counts are exact.

### low-level

| Family | Progress | Done | Open | Completed since start | Reopened |
| --- | --- | ---: | ---: | ---: | ---: |
| [bool](#bool) | `██████████` | 2/2 | 0 | +0 | 0 |
| [fixed-integers](#fixed-integers) | `██████████` | 2/2 | 0 | +0 | 0 |
| [target-integers](#target-integers) | `██████░░░░` | 3/5 | 2 | +1 | 0 |
| [floating-values](#floating-values) | `████████░░` | 8/10 | 2 | +1 | 0 |
| [numeric-operators](#numeric-operators) | `██████████` | 5/5 | 0 | +0 | 0 |
| [if-else](#if-else) | `███████░░░` | 6/9 | 3 | +0 | 0 |
| [loops](#loops) | `██████░░░░` | 7/11 | 4 | +0 | 0 |
| [switch](#switch) | `█████████░` | 7/8 | 1 | +0 | 0 |
| [functions](#functions) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [overloads](#overloads) | `███████░░░` | 4/6 | 2 | +0 | 0 |
| [function-pointers](#function-pointers) | `████████░░` | 7/9 | 2 | +0 | 0 |
| [lambda-environments](#lambda-environments) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [records](#records) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [classes](#classes) | `██████░░░░` | 5/8 | 3 | +1 | 0 |
| [inheritance](#inheritance) | `██████░░░░` | 4/7 | 3 | +1 | 0 |
| [destructors](#destructors) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [references](#references) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [raw-pointers](#raw-pointers) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [layout](#layout) | `███████░░░` | 5/7 | 2 | +1 | 0 |
| [templates](#templates) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [compile-time](#compile-time) | `███████░░░` | 4/6 | 2 | +0 | 0 |
| [exceptions](#exceptions) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [native-functions](#native-functions) | `████████░░` | 12/15 | 3 | +0 | 0 |
| [native-classes](#native-classes) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [native-contracts](#native-contracts) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [c-abi](#c-abi) | `███████░░░` | 4/6 | 2 | +1 | 0 |
| [enums](#enums) | `███████░░░` | 5/7 | 2 | +0 | 0 |
| [unions](#unions) | `█████░░░░░` | 4/8 | 4 | +0 | 0 |
| [namespaces](#namespaces) | `███░░░░░░░` | 2/6 | 4 | +0 | 0 |
| [operator-overloads](#operator-overloads) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [atomics](#atomics) | `████████░░` | 6/8 | 2 | +0 | 0 |
| [mmio](#mmio) | `███░░░░░░░` | 2/6 | 4 | +0 | 0 |
| [header-discovery](#header-discovery) | `█████░░░░░` | 4/8 | 4 | +0 | 0 |
| [is-finite](#is-finite) | `██████████` | 1/1 | 0 | +0 | 0 |
| [is-nan](#is-nan) | `██████████` | 1/1 | 0 | +0 | 0 |
| [is-infinite](#is-infinite) | `██████████` | 1/1 | 0 | +0 | 0 |
| [sign-bit](#sign-bit) | `██████████` | 1/1 | 0 | +0 | 0 |
| [c-environment](#c-environment) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-preprocessing](#c-preprocessing) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [c-linkage](#c-linkage) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-qualifiers](#c-qualifiers) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-expressions](#c-expressions) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [c-aggregate-layout](#c-aggregate-layout) | `████░░░░░░` | 2/5 | 3 | +2 | 0 |
| [c-array-parameters](#c-array-parameters) | `███████░░░` | 2/3 | 1 | +2 | 0 |
| [c-initialization](#c-initialization) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-call-boundary](#c-call-boundary) | `███░░░░░░░` | 1/3 | 2 | +1 | 0 |
| [c-effective-type](#c-effective-type) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-library-model](#c-library-model) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-math](#c-math) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [c-text](#c-text) | `███░░░░░░░` | 1/3 | 2 | +1 | 0 |
| [c-io](#c-io) | `███░░░░░░░` | 1/3 | 2 | +1 | 0 |
| [c-runtime](#c-runtime) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [c-control](#c-control) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [c-concurrency](#c-concurrency) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [c-optional](#c-optional) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-translation](#cpp-translation) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-program](#cpp-program) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-objects](#cpp-objects) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-lookup](#cpp-lookup) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-conversions](#cpp-conversions) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-rtti](#cpp-rtti) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-allocation](#cpp-allocation) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-declarations](#cpp-declarations) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-inline-assembly](#cpp-inline-assembly) | `░░░░░░░░░░` | 0/5 | 5 | +0 | 0 |
| [cpp-initialization](#cpp-initialization) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-arrays](#cpp-arrays) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-members](#cpp-members) | `░░░░░░░░░░` | 0/5 | 5 | +0 | 0 |
| [cpp-comparisons](#cpp-comparisons) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-template-lookup](#cpp-template-lookup) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-template-forms](#cpp-template-forms) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-concepts](#cpp-concepts) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-constant-evaluation](#cpp-constant-evaluation) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-exception-contracts](#cpp-exception-contracts) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-modules](#cpp-modules) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-coroutines](#cpp-coroutines) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-memory-model](#cpp-memory-model) | `███░░░░░░░` | 1/3 | 2 | +1 | 0 |
| [cpp-library-support](#cpp-library-support) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-c-library](#cpp-c-library) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-diagnostics](#cpp-diagnostics) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-meta](#cpp-meta) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-vocabulary](#cpp-vocabulary) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-call-wrappers](#cpp-call-wrappers) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-library-memory](#cpp-library-memory) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-strings](#cpp-strings) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-sequences](#cpp-sequences) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-associative](#cpp-associative) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-iterators](#cpp-iterators) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-algorithms](#cpp-algorithms) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-numerics](#cpp-numerics) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-clock](#cpp-clock) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-text-library](#cpp-text-library) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-streams](#cpp-streams) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp-filesystem](#cpp-filesystem) | `░░░░░░░░░░` | 0/2 | 2 | +0 | 0 |
| [cpp-threads](#cpp-threads) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp-library-atomics](#cpp-library-atomics) | `███████░░░` | 2/3 | 1 | +2 | 0 |
| [c23-types](#c23-types) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [c23-language](#c23-language) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [c23-library](#c23-library) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp23-language](#cpp23-language) | `░░░░░░░░░░` | 0/5 | 5 | +0 | 0 |
| [cpp23-utilities](#cpp23-utilities) | `░░░░░░░░░░` | 0/3 | 3 | +0 | 0 |
| [cpp23-containers](#cpp23-containers) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |
| [cpp23-io](#cpp23-io) | `░░░░░░░░░░` | 0/4 | 4 | +0 | 0 |

### high-level

| Family | Progress | Done | Open | Completed since start | Reopened |
| --- | --- | ---: | ---: | ---: | ---: |
| [automatic-owners](#automatic-owners) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [safe-borrows](#safe-borrows) | `█████░░░░░` | 2/4 | 2 | +0 | 0 |
| [safe-references](#safe-references) | `█████░░░░░` | 2/4 | 2 | +0 | 0 |
| [tagged-unions](#tagged-unions) | `████░░░░░░` | 2/5 | 3 | +0 | 0 |
| [shared-weak](#shared-weak) | `█████░░░░░` | 2/4 | 2 | +0 | 0 |
| [fixed-arrays](#fixed-arrays) | `████████░░` | 8/10 | 2 | +0 | 0 |
| [dynamic-arrays](#dynamic-arrays) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [maps](#maps) | `███████░░░` | 4/6 | 2 | +0 | 0 |
| [strings](#strings) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [array-algorithms](#array-algorithms) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [modules](#modules) | `███████░░░` | 4/6 | 2 | +0 | 0 |
| [tuple-results](#tuple-results) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [rest-parameters](#rest-parameters) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [interfaces](#interfaces) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [defer](#defer) | `█████░░░░░` | 2/4 | 2 | +0 | 0 |
| [tasks](#tasks) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [channels](#channels) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [bounded-storage](#bounded-storage) | `█████░░░░░` | 2/4 | 2 | +0 | 0 |
| [numeric-library](#numeric-library) | `███████░░░` | 4/6 | 2 | +0 | 0 |

## Acceptance checks

A checked item has a reviewed implementation and a linked test or comparison fixture. Open items still need implementation or acceptance evidence. The generator checks references without running the compiler tests. A checkmark does not report a fresh test pass.

### bool

**2/2** completed · [Back to low-level](#low-level)

- [x] Boolean parameters and results · [BooleanScopeDifferential](../internal/cppfrontendtest/boolean_scope_test.go)
- [x] Short-circuit conjunction, disjunction and negation · [BooleanScopeDifferential](../internal/cppfrontendtest/boolean_scope_test.go)

### fixed-integers

**2/2** completed · [Back to low-level](#low-level)

- [x] Signed 8, 16, 32 and 64 bit values in signatures · [FixedWidthDifferential](../internal/cppfrontendtest/fixed_width_test.go)
- [x] Unsigned 8, 16, 32 and 64 bit values in signatures · [FixedWidthDifferential](../internal/cppfrontendtest/fixed_width_test.go)

### target-integers

**3/5** completed · [Back to low-level](#low-level)

- [x] Size and difference types at the selected target width · [TargetWidthDifferential](../internal/cppfrontendtest/target_width_test.go)
- [x] Target width checks for different data models · [TargetWidthProfiles](../internal/cppfrontendtest/target_width_test.go)
- [ ] Distinguish ABI types of identical width in overloads
- [ ] Round-trip a pointer through uintptr_t
- [x] Run width probes on each supported target ABI · [CrossTargetDataModels](../internal/cppfrontendtest/target_width_cross_abi_test.go)

### floating-values

**8/10** completed · [Back to low-level](#low-level)

- [x] Binary32 and binary64 arithmetic and comparisons · [FloatingPointDifferential](../internal/cppfrontendtest/floating_point_test.go)
- [x] Explicit floating to integer conversions · [FloatingIntegerDifferential](../internal/cppfrontendtest/floating_integer_test.go)
- [x] Floating value bit representation · [FloatingBitsDifferential](../internal/cppfrontendtest/floating_bits_test.go)
- [x] Fold floating literals and arithmetic at compile time · [FloatingConstants](../internal/cppfrontendtest/floating_constants_test.go)
- [x] Fold rounding and neighboring floating values · [FloatingMathConstants](../internal/cppfrontendtest/floating_math_constants_test.go)
- [x] Floating parameters and results in native libraries · [FloatingPointLibrary](../internal/cppfrontendtest/floating_point_library_test.go)
- [x] Reject incompatible fast-math settings · [FloatingPointRejectsFastMath](../internal/cppfrontendtest/floating_point_library_test.go)
- [x] Evaluate transcendental functions in constant expressions · [FloatingElementaryFunctions](../internal/cppfrontendtest/floating_elementary_test.go)
- [ ] Check native rounding modes at foreign boundaries
- [ ] Compare subnormal results on additional target profiles

### numeric-operators

**5/5** completed · [Back to low-level](#low-level)

- [x] Fixed-width arithmetic, shifts and bitwise operators · [IntegerOperatorsDifferential](../internal/cppfrontendtest/integer_operators_test.go)
- [x] Checked integer arithmetic with overflow status · [CheckedArithmeticDifferential](../internal/cppfrontendtest/checked_arithmetic_test.go)
- [x] Saturating add, subtract and multiply · [SaturatingArithmeticDifferential](../internal/cppfrontendtest/saturating_arithmetic_test.go)
- [x] Preserve C++ mixed signed and unsigned promotion rules · [MixedIntegerPromotions](../internal/cppfrontendtest/integer_promotion_test.go)
- [x] Support conversions involving user-defined numeric types · [ClassConversions](../internal/cppfrontendtest/class_conversion_test.go)

### if-else

**6/9** completed · [Back to low-level](#low-level)

- [x] Lexical branching and early returns · [ControlDifferential](../internal/cppfrontendtest/control_test.go)
- [x] Integer and floating conditions · [NumericConditionsDifferential](../internal/cppfrontendtest/numeric_conditions_test.go)
- [x] Scope a binding to the condition and branches · [ScopedConditionDifferential](../internal/cppfrontendtest/scoped_condition_test.go)
- [x] Evaluate condition actions exactly once · [ConditionActionsSingleEvaluation](../internal/cppfrontendtest/condition_actions_test.go)
- [x] Track possible moves through conditional owner selection · [OwnerSelection](../internal/cppfrontendtest/owner_selection_test.go)
- [ ] Use a branch predicate to recover a conditionally moved owner
- [ ] Merge reference bindings across branches
- [ ] Accept nullable native pointer conditions
- [x] Resolve contextual class conversions to bool · [ClassBooleanContexts](../internal/cppfrontendtest/class_conversion_test.go)

### loops

**7/11** completed · [Back to low-level](#low-level)

- [x] Evaluate numeric while conditions on each iteration · [NumericConditionsDifferential](../internal/cppfrontendtest/numeric_conditions_test.go)
- [x] Test the do-while condition after executing the body · [DoLoopDifferential](../internal/cppfrontendtest/do_loop_test.go)
- [x] Break and continue to an enclosing labeled loop · [LabeledLoopsDifferential](../internal/cppfrontendtest/labeled_loops_test.go)
- [x] For clauses, omitted clauses and continue updates · [ForDifferential](../internal/cppfrontendtest/for_test.go)
- [x] Bind a new decision value on each iteration · [ForDecisionDifferential](../internal/cppfrontendtest/for_decision_test.go)
- [x] Keep validated borrows across loop bodies · [BorrowLoops](../internal/cppfrontendtest/borrow_loops_test.go)
- [x] Iterate dynamic arrays · [DynamicIterationDifferential](../internal/cppfrontendtest/dynamic_iteration_test.go)
- [ ] Join path-dependent owner states across iterations
- [ ] Convert pointer and class conditions
- [ ] Lower loops over C++ iterator pairs
- [ ] Target non-loop labels with checked scope exit

### switch

**7/8** completed · [Back to low-level](#low-level)

- [x] Dispatch cases, default and fallthrough · [SwitchDifferential](../internal/cppfrontendtest/switch_test.go)
- [x] Nested dispatch with break and loop continue · [SwitchDifferential](../internal/cppfrontendtest/switch_test.go)
- [x] Track moves across fallthrough paths · [SwitchJoins](../internal/cppfrontendtest/switch_joins_test.go)
- [x] Preserve valid borrows inside case bodies · [BorrowSwitch](../internal/cppfrontendtest/borrow_switch_test.go)
- [x] Preserve evaluation order for consuming labels · [SwitchDispatchOwnership](../internal/cppfrontendtest/switch_dispatch_test.go)
- [ ] Convert a class subject to an integral or enum type
- [x] Apply C++ integral promotions to case constants · [SwitchPromotions](../internal/cppfrontendtest/scalar_parity_test.go)
- [x] Dispatch on unscoped native enum values · [UnscopedEnums](../internal/cppfrontendtest/unscoped_enums_test.go)

### functions

**3/5** completed · [Back to low-level](#low-level)

- [x] Typed direct calls and recursion · [CallsDifferential](../internal/cppfrontendtest/calls_test.go)
- [x] Local function parameter defaults · [LocalDefaultsDifferential](../internal/cppfrontendtest/local_defaults_test.go)
- [x] Generic function defaults · [GenericDefaults](../internal/cppfrontendtest/generic_defaults_test.go)
- [ ] Combine resource parameters with variadic calls
- [ ] Publish generic signatures containing native references

### overloads

**4/6** completed · [Back to low-level](#low-level)

- [x] Select same-name functions by exact argument types · [FunctionOverloadsDifferential](../internal/cppfrontendtest/function_overloads_test.go)
- [x] Resolve arity with trailing defaults · [FunctionOverloadsDifferential](../internal/cppfrontendtest/function_overloads_test.go)
- [x] Preserve argument evaluation when resolving overloads · [FunctionOverloadsEvaluationOrder](../internal/cppfrontendtest/function_overloads_composition_test.go)
- [x] Rank numeric promotions ahead of conversions · [OverloadPromotions](../internal/cppfrontendtest/overload_numeric_test.go)
- [ ] Rank user-defined conversions
- [ ] Resolve overloaded candidates across native header scopes

### function-pointers

**7/9** completed · [Back to low-level](#low-level)

- [x] Named function references and local storage · [FunctionValuesDifferential](../internal/cppfrontendtest/function_values_test.go)
- [x] Callback arguments and results with array signatures · [FunctionArrayCallbacks](../internal/cppfrontendtest/function_values_test.go)
- [x] Invoke a returned callable · [CallableExpressionsDifferential](../internal/cppfrontendtest/callable_expressions_test.go)
- [x] Index and invoke fixed arrays of callbacks · [CallableArrayComposition](../internal/cppfrontendtest/callable_expressions_test.go)
- [x] Reusable function signature aliases · [FunctionAliasesDifferential](../internal/cppfrontendtest/function_aliases_test.go)
- [x] Check nullable callables before invocation · [NullableFunctionsDifferential](../internal/cppfrontendtest/nullable_functions_test.go)
- [x] Select a callable lazily between matching signatures · [CallableExpressionsDifferential](../internal/cppfrontendtest/callable_expressions_test.go)
- [ ] Pass reference-returning native callbacks
- [ ] Transfer owners through indirect calls

### lambda-environments

**3/6** completed · [Back to low-level](#low-level)

- [x] Capture values in immediate arrows · [ImmediateCapturesDifferential](../internal/cppfrontendtest/immediate_captures_test.go)
- [x] Bind an immutable nonescaping environment · [BoundCapturesDifferential](../internal/cppfrontendtest/bound_captures_test.go)
- [x] Compose nested callable environments · [NestedCallablesDifferential](../internal/cppfrontendtest/nested_callables_test.go)
- [ ] Return a closure with a live environment
- [ ] Mutate captured variables across calls
- [ ] Share a captured binding among closures

### records

**3/7** completed · [Back to low-level](#low-level)

- [x] Read and update native struct fields · [NativeStructUpdates](../internal/cppfrontendtest/native_struct_updates_test.go)
- [x] Native struct arrays by value · [NativeStructArrayValues](../internal/cppfrontendtest/native_struct_array_values_test.go)
- [x] Native struct matrices · [NativeStructMatrices](../internal/cppfrontendtest/native_struct_matrices_test.go)
- [ ] Import packed struct layouts
- [ ] Embed active unions in records
- [ ] Destroy nontrivial owning fields in order
- [ ] Publish native struct signatures

### classes

**5/8** completed · [Back to low-level](#low-level)

- [x] Reject incompatible nominal class field types · [ClassesRejections](../internal/cppfrontendtest/classes_validation_test.go)
- [x] Construct field values in declaration order with trailing defaults · [ClassesSyntaxDifferential](../internal/cppfrontendtest/classes_test.go)
- [x] Call read-only value methods · [ClassesDifferential](../internal/cppfrontendtest/classes_test.go)
- [x] Apply constructor defaults at declared scalar widths · [ClassConstructorsDefaultsAndWidths](../internal/cppfrontendtest/class_constructors_test.go)
- [ ] Propagate in-place receiver mutations
- [ ] Enforce public, protected and private access
- [ ] Preserve native class identity across a library boundary
- [x] Chain delegating constructors · [ClassConstructorDelegationValues](../internal/cppfrontendtest/class_constructor_delegation_test.go)

### inheritance

**4/7** completed · [Back to low-level](#low-level)

- [x] Initialize a single base before derived fields · [ClassInheritance](../internal/cppfrontendtest/class_inheritance_test.go)
- [x] Bind a local base reference to a derived object · [ClassInheritance](../internal/cppfrontendtest/class_inheritance_test.go)
- [x] Select overrides for a statically known derived object · [ClassInheritance](../internal/cppfrontendtest/class_inheritance_test.go)
- [ ] Dispatch through a runtime-selected base reference
- [x] Pass arguments to a base constructor · [ClassBaseConstructors](../internal/cppfrontendtest/class_base_constructors_test.go)
- [ ] Resolve multiple base subobjects
- [ ] Exchange polymorphic references with native callers

### destructors

**3/7** completed · [Back to low-level](#low-level)

- [x] Destroy scalar-field locals on normal scope exit · [ClassDestructors](../internal/cppfrontendtest/class_destructors_test.go)
- [x] Destroy locals on early return and loop transfer · [ClassDestructors](../internal/cppfrontendtest/class_destructors_test.go)
- [x] Run destructors on handled unwinding · [ClassDestructors](../internal/cppfrontendtest/class_destructors_test.go)
- [ ] Implement custom move operations
- [ ] Implement custom copy operations
- [ ] Destroy non-scalar members in order
- [ ] Destroy temporaries at the end of a full expression

### references

**3/7** completed · [Back to low-level](#low-level)

- [x] Bind lvalue references to indexed elements · [IndexedAliases](../internal/cppfrontendtest/indexed_aliases_test.go)
- [x] Bind local references to supported temporaries · [LocalAliasTemporaries](../internal/cppfrontendtest/reference_temporaries_test.go)
- [x] Pass rvalue reference parameters · [RRefParameters](../internal/cppfrontendtest/rref_parameters_test.go)
- [ ] Check lifetime of a returned reference
- [ ] Extend lifetimes across conditional expressions
- [ ] Perfect-forward an lvalue or rvalue
- [ ] Publish reference signatures

### raw-pointers

**3/7** completed · [Back to low-level](#low-level)

- [x] Take addresses and read or write through a local pointer · [LocalPointers](../internal/cppfrontendtest/local_aliases_test.go)
- [x] Select indexed addresses in fixed storage · [IndexedAliases](../internal/cppfrontendtest/indexed_aliases_test.go)
- [x] Alias individual native struct fields · [StructFieldAliases](../internal/cppfrontendtest/struct_aliases_test.go)
- [ ] Advance pointers within a validated range
- [ ] Guard nullable pointer dereferences
- [ ] Preserve provenance through explicit pointer casts
- [ ] Return a pointer with a checked lifetime

### layout

**5/7** completed · [Back to low-level](#low-level)

- [x] Query size and alignment · [LayoutQueriesDifferential](../internal/cppfrontendtest/layout_queries_test.go)
- [x] Compute offsets inside fixed arrays · [FixedArrayOffsets](../internal/cppfrontendtest/fixed_array_offsets_test.go)
- [x] Respect explicit native struct alignment · [NativeStructAlignment](../internal/cppfrontendtest/native_struct_alignment_test.go)
- [x] Reinterpret the representation of supported native structs · [NativeStructBitCast](../internal/cppfrontendtest/native_struct_bit_cast_test.go)
- [x] Validate packed foreign offsets · [CPackedRecordLayouts](../internal/cppfrontendtest/c_packed_records_test.go)
- [ ] Check pointer representation casts
- [ ] Compare layout against native programs across target ABIs

### templates

**3/7** completed · [Back to low-level](#low-level)

- [x] Instantiate generic source functions · [PortableGenericsDifferential](../internal/cppfrontendtest/generics_test.go)
- [x] Constrain parameters to comparable values · [PortableComparableGenerics](../internal/cppfrontendtest/generics_test.go)
- [x] Deduce fixed-array generic parameters · [FixedArrayGenericParameters](../internal/cppfrontendtest/generics_test.go)
- [ ] Instantiate source class templates
- [ ] Bind template parameter packs
- [ ] Select explicit specializations
- [ ] Discover template candidates in native headers

### compile-time

**4/6** completed · [Back to low-level](#low-level)

- [x] Evaluate constant expressions · [ConstantExpressionsDifferential](../internal/cppfrontendtest/constant_expressions_test.go)
- [x] Use constant intrinsics in array extents · [ConstantIntrinsicExtents](../internal/cppfrontendtest/constant_intrinsics_test.go)
- [x] Evaluate constant string operations · [ConstantStringsDifferential](../internal/cppfrontendtest/constant_strings_test.go)
- [x] Fold floating-point math intrinsics · [FloatingMathConstants](../internal/cppfrontendtest/floating_math_constants_test.go)
- [ ] Call user-defined constant functions
- [ ] Require compile-time evaluation for consteval calls

### exceptions

**3/6** completed · [Back to low-level](#low-level)

- [x] Throw and catch typed source errors · [SourceErrorsDifferential](../internal/cppfrontendtest/source_errors_test.go)
- [x] Preserve control flow through handlers · [SourceErrorsControlFlow](../internal/cppfrontendtest/source_errors_control_test.go)
- [x] Propagate source errors across modules · [SourceErrorsModules](../internal/cppfrontendtest/source_errors_integration_test.go)
- [ ] Translate native C++ exceptions at import boundaries
- [ ] Merge ownership states across catch paths
- [ ] Carry nontrivial payloads through unwinding

### native-functions

**12/15** completed · [Back to low-level](#low-level)

- [x] Invoke catalogued C++ functions · [CPPImportDifferential](../internal/cppfrontendtest/cpp_import_test.go)
- [x] Receive an owned native result · [NativeOwnerResults](../internal/cppfrontendtest/native_owner_results_test.go)
- [x] Derive independent lengths for dynamic C buffers · [sum_buffers](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Pass a fixed extent without a C count parameter · [pair_sum](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Invoke a C function pointer without context · [apply_transform](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Invoke a call-scoped C callback with context · [apply_context](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Pass null for absent fixed buffers · [optional_pair_sum](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Convert multi-byte element counts to byte lengths · [word_bytes](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Reject short or invalid strided reads before calling C · [visit_rows](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [x] Poll copied events from a retained callback · [RetainedCQueue](../internal/cppfrontendtest/c_retained_test.go)
- [x] Prevent early release of a parent with live child handles · [RetainedCQueue](../internal/cppfrontendtest/c_retained_test.go)
- [x] Lend writable C buffers with checked output lengths · [fill_bytes](../internal/cppfrontendtest/testdata/c_projections/main.pome) · [C comparison](verification/c-import-projections.md)
- [ ] Deliver retained callbacks from concurrent threads
- [ ] Return native references with a checked borrow
- [ ] Import functions that can throw across the boundary

### native-classes

**3/6** completed · [Back to low-level](#low-level)

- [x] Construct native objects and invoke members · [NativeObjectsDifferential](../internal/cppfrontendtest/native_objects_test.go)
- [x] Check supported native object signatures · [NativeObjectsSignatures](../internal/cppfrontendtest/native_objects_signature_test.go)
- [x] Use imported objects across source modules · [NativeObjectsModules](../internal/cppfrontendtest/native_objects_integration_test.go)
- [ ] Construct nonmovable objects in place
- [ ] Handle constructor exceptions
- [ ] Resolve methods on imported base classes

### native-contracts

**3/6** completed · [Back to low-level](#low-level)

- [x] Check annotated native calls · [VerifiedImportDifferential](../internal/cppfrontendtest/verified_import_test.go)
- [x] Preserve checked contracts through module imports · [VerifiedImportModulesAndCLI](../internal/cppfrontendtest/verified_import_integration_test.go)
- [x] Reject invalid native contract declarations · [VerifiedImportRejections](../internal/cppfrontendtest/verified_import_validation_test.go)
- [ ] Verify multiple independent borrowed C++ buffers
- [ ] Apply verified effects to imported class members
- [ ] Check manually managed regions around foreign calls

### c-abi

**4/6** completed · [Back to low-level](#low-level)

- [x] Export only explicitly selected symbols · [CABILibraryDifferential](../internal/cppfrontendtest/cabi_library_test.go)
- [x] Compile a C11 caller against the emitted header · [CABILibraryDifferential](../internal/cppfrontendtest/cabi_library_test.go)
- [x] Exchange boolean values through byte transport · [CABILibraryDifferential](../internal/cppfrontendtest/cabi_library_test.go)
- [x] Export aggregate layouts with matching offsets · [CABIRecordLayouts](../internal/cppfrontendtest/cabi_records_test.go)
- [ ] Transfer resource ownership to a C caller
- [ ] Publish pointer lifetimes in generated headers

### enums

**5/7** completed · [Back to low-level](#low-level)

- [x] Resolve scoped enum types from headers · [NativeEnumHeaders](../internal/cppfrontendtest/native_enum_headers_test.go)
- [x] Re-export enum aliases · [NativeEnumAliasExports](../internal/cppfrontendtest/native_enum_alias_exports_test.go)
- [x] Use scoped enum member values · [NativeEnumMemberValues](../internal/cppfrontendtest/native_enum_member_values_test.go)
- [x] Preserve enum identity in native calls · [NativeEnumSignatures](../internal/cppfrontendtest/native_enum_signatures_test.go)
- [ ] Declare source enums
- [x] Implement unscoped enum conversions · [UnscopedEnums](../internal/cppfrontendtest/unscoped_enums_test.go)
- [ ] Export native enum ABI signatures

### unions

**4/8** completed · [Back to low-level](#low-level)

- [x] Switch active members by field assignment · [NativeUnionUpdates](../internal/cppfrontendtest/native_union_updates_test.go)
- [x] Copy a union while preserving its active member · [NativeUnionCopy](../internal/cppfrontendtest/native_union_copy_test.go)
- [x] Merge active members across switch cases · [NativeUnionSwitchJoins](../internal/cppfrontendtest/native_union_switch_test.go)
- [x] Check active members across loop backedges · [NativeUnionLoopJoins](../internal/cppfrontendtest/native_union_loops_test.go)
- [ ] Discover foreign union declarations
- [ ] Construct and destroy nontrivial members
- [ ] Narrow active members from predicates
- [ ] Publish union ABI signatures

### namespaces

**2/6** completed · [Back to low-level](#low-level)

- [x] Declare and qualify source namespaces · [NamespaceDeclarations](../internal/cppfrontendtest/namespace_declarations_test.go)
- [x] Compose namespace declarations · [NamespaceCompositions](../internal/cppfrontendtest/namespace_declarations_test.go)
- [ ] Declare classes inside namespaces
- [ ] Resolve namespace-local imports
- [ ] Import individual names with using declarations
- [ ] Publish a native namespace ABI

### operator-overloads

**3/6** completed · [Back to low-level](#low-level)

- [x] Declare and invoke source class operators · [ClassOperators](../internal/cppfrontendtest/class_operators_test.go)
- [x] Compose overloaded operators in expressions · [ClassOperatorCompositions](../internal/cppfrontendtest/class_operators_test.go)
- [x] Preserve evaluation order and operator effects · [ClassOperatorEffects](../internal/cppfrontendtest/class_operators_effects_test.go)
- [ ] Resolve hidden friends with argument-dependent lookup
- [ ] Rank conversion operators
- [ ] Return references from overloaded operators

### atomics

**6/8** completed · [Back to low-level](#low-level)

- [x] Operate on integer storage through atomic_ref · [AtomicRefParity](../internal/cppfrontendtest/atomic_ref_parity_test.go)
- [x] Share an atomic value across tasks · [SharedAtomics](../internal/cppfrontendtest/shared_atomics_test.go)
- [x] Query traits for supported integer widths · [AtomicIntegerWidthsAndTraits](../internal/cppfrontendtest/atomic_integer_widths_test.go)
- [x] Compare and exchange with explicit memory orders · [AtomicCompareExchangeAndFences](../internal/cppfrontendtest/atomic_compare_exchange_test.go)
- [x] Issue fences with validated memory orders · [AtomicCompareExchangeAndFences](../internal/cppfrontendtest/atomic_compare_exchange_test.go)
- [x] Query lock freedom for an individual object · [AtomicLockFree](../internal/cppfrontendtest/scalar_parity_test.go)
- [ ] Support atomic pointer payloads
- [ ] Run memory-order checks on additional hardware

### mmio

**2/6** completed · [Back to low-level](#low-level)

- [x] Read and write fixed-address volatile registers · [FreestandingMMIO](../internal/cppfrontendtest/mmio_test.go)
- [x] Reject unsupported MMIO accesses · [MMIORejections](../internal/cppfrontendtest/mmio_test.go)
- [ ] Check computed register addresses
- [ ] Bind typed register views
- [ ] Check read-modify-write protocols
- [ ] Validate register ordering on a target board

### header-discovery

**4/8** completed · [Back to low-level](#low-level)

- [x] Discover free functions from headers · [HeaderDiscovery](../internal/cppfrontendtest/header_discovery_test.go)
- [x] Resolve native namespace aliases · [AutomaticNamespaceAliases](../internal/cppfrontendtest/automatic_namespace_aliases_test.go)
- [x] Discover using-declaration overloads · [UsingOverloads](../internal/cppfrontendtest/using_overloads_test.go)
- [x] Resolve computed noexcept declarations · [AutomaticComputedNoexceptImports](../internal/cppfrontendtest/automatic_noexcept_imports_test.go)
- [ ] Discover class layouts with inheritance
- [ ] Resolve dependent template defaults
- [ ] Resolve mixed C and C++ linkage declarations
- [ ] Reuse checked ownership effects across headers

### is-finite

**1/1** completed · [Back to low-level](#low-level)

- [x] Distinguish finite values from NaN and infinity · [FloatingClassificationDifferential](../internal/cppfrontendtest/floating_classification_test.go)

### is-nan

**1/1** completed · [Back to low-level](#low-level)

- [x] Detect NaN in both floating widths · [FloatingClassificationDifferential](../internal/cppfrontendtest/floating_classification_test.go)

### is-infinite

**1/1** completed · [Back to low-level](#low-level)

- [x] Detect positive and negative infinity · [FloatingClassificationDifferential](../internal/cppfrontendtest/floating_classification_test.go)

### sign-bit

**1/1** completed · [Back to low-level](#low-level)

- [x] Preserve sign observations for negative zero and signed NaN · [FloatingClassificationDifferential](../internal/cppfrontendtest/floating_classification_test.go)

### automatic-owners

**3/5** completed · [Back to high-level](#high-level)

- [x] Own a scalar through Box · [OwnedValuesDifferential](../internal/cppfrontendtest/owned_values_test.go)
- [x] Transfer ownership of record members · [OwnedRecordsDifferential](../internal/cppfrontendtest/owned_records_test.go)
- [x] Clean up owner selector temporaries · [OwnedValuesSelectorTemporaries](../internal/cppfrontendtest/owned_values_selectors_test.go)
- [ ] Store arbitrary native resources in a box
- [ ] Compose nested owning containers

### safe-borrows

**2/4** completed · [Back to high-level](#high-level)

- [x] Borrow a scalar box for a read or update · [OwnedBorrowsDifferential](../internal/cppfrontendtest/owned_borrows_test.go)
- [x] Preserve evaluation order across borrowed arguments · [OwnedBorrowsEvaluationOrder](../internal/cppfrontendtest/owned_borrows_integration_test.go)
- [ ] Borrow disjoint aggregate fields independently
- [ ] Prove returning borrows across call boundaries

### safe-references

**2/4** completed · [Back to high-level](#high-level)

- [x] Observe an optional read-only scalar reference · [ScalarReferencesDifferential](../internal/cppfrontendtest/scalar_references_test.go)
- [x] Preserve scalar payload widths · [ScalarReferencesPayloadWidths](../internal/cppfrontendtest/scalar_references_test.go)
- [ ] Bind mutable projected references
- [ ] Validate references escaping a local scope

### tagged-unions

**2/5** completed · [Back to high-level](#high-level)

- [x] Select between two scalar alternatives · [FreestandingTaggedUnions](../internal/cppfrontendtest/tagged_unions_test.go)
- [x] Reject unsupported alternative types · [TaggedUnionRejections](../internal/cppfrontendtest/tagged_unions_test.go)
- [ ] Support three or more alternatives
- [ ] Select alternatives by name
- [ ] Destroy nontrivial active payloads

### shared-weak

**2/4** completed · [Back to high-level](#high-level)

- [x] Share and weakly observe immutable scalar owners · [SharedBoxesDifferential](../internal/cppfrontendtest/shared_boxes_test.go)
- [x] Track shared owners through control flow · [SharedControls](../internal/cppfrontendtest/shared_controls_test.go)
- [ ] Synchronize shared mutation
- [ ] Define and test a cycle handling policy

### fixed-arrays

**8/10** completed · [Back to high-level](#high-level)

- [x] Construct, index and copy scalar arrays · [ArraysDifferential](../internal/cppfrontendtest/arrays_test.go)
- [x] Read and update nested scalar arrays · [NestedArraysDifferential](../internal/cppfrontendtest/nested_arrays_test.go)
- [x] Define transparent array aliases · [ArrayAliasesDifferential](../internal/cppfrontendtest/array_aliases_test.go)
- [x] Compare matching integer or boolean arrays · [ArrayEqualityDifferential](../internal/cppfrontendtest/array_equality_test.go)
- [x] Iterate fixed-array snapshots · [RangeLoopsDifferential](../internal/cppfrontendtest/range_loops_test.go)
- [x] Short-circuit boolean element updates · [ArrayLogicalDifferential](../internal/cppfrontendtest/array_logical_test.go)
- [x] Destructure fixed-array values · [DestructuringDifferential](../internal/cppfrontendtest/destructuring_test.go)
- [x] Bind index and value while iterating · [IndexedRangeDifferential](../internal/cppfrontendtest/indexed_range_test.go)
- [ ] Track resource lifetimes in fixed arrays
- [ ] Validate arrays of native reference elements

### dynamic-arrays

**3/5** completed · [Back to high-level](#high-level)

- [x] Checked dynamic reads and writes · [DynamicArraysDifferential](../internal/cppfrontendtest/dynamic_arrays_test.go)
- [x] Append through storage growth · [DynamicArraysGrowth](../internal/cppfrontendtest/dynamic_arrays_growth_test.go)
- [x] Spread dynamic array elements · [DynamicArraySpread](../internal/cppfrontendtest/dynamic_array_spread_test.go)
- [ ] Check view invalidation after reallocation
- [ ] Select a capacity-limited allocator

### maps

**4/6** completed · [Back to high-level](#high-level)

- [x] Get, set and delete map entries · [MapsDifferential](../internal/cppfrontendtest/maps_test.go)
- [x] Check supported key and value combinations · [MapsTypeMatrix](../internal/cppfrontendtest/maps_profiles_test.go)
- [x] Preserve entries across table growth · [MapsGrowth](../internal/cppfrontendtest/maps_growth_test.go)
- [x] Take independent snapshots of a map · [MapSnapshots](../internal/cppfrontendtest/map_snapshots_test.go)
- [ ] Own nontrivial resources in entries
- [ ] Set a hard allocation budget for maps

### strings

**3/5** completed · [Back to high-level](#high-level)

- [x] Store and concatenate byte strings · [StringsDifferential](../internal/cppfrontendtest/strings_test.go)
- [x] Interpolate values in template literals · [TemplateLiteralsDifferential](../internal/cppfrontendtest/template_literals_test.go)
- [x] Evaluate interpolated expressions in order · [TemplateLiteralEvaluationOrder](../internal/cppfrontendtest/template_literals_test.go)
- [ ] Index by Unicode scalar value
- [ ] Use bounded string storage

### array-algorithms

**3/5** completed · [Back to high-level](#high-level)

- [x] Apply algorithms to fixed arrays · [ArrayAlgorithmsDifferential](../internal/cppfrontendtest/array_algorithms_test.go)
- [x] Borrow values during array callbacks · [BorrowedArrayCallbacks](../internal/cppfrontendtest/borrowed_array_callbacks_matrix_test.go)
- [x] Preserve callback order on dynamic arrays · [BorrowedArrayCallbacksDynamicOrder](../internal/cppfrontendtest/borrowed_array_callbacks_orders_test.go)
- [ ] Store and invoke escaping callback environments
- [ ] Transform collections of move-only resources

### modules

**4/6** completed · [Back to high-level](#high-level)

- [x] Resolve relative named imports · [SourceImportsDifferential](../internal/cppfrontendtest/source_imports_test.go)
- [x] Import module constants · [ModuleConstants](../internal/cppfrontendtest/module_exports_test.go)
- [x] Re-export imported declarations · [ModuleReexports](../internal/cppfrontendtest/module_reexports_test.go)
- [x] Resolve imported source types · [ImportedModuleTypes](../internal/cppfrontendtest/imported_module_types_test.go)
- [ ] Allow shadowed namespace imports with checked lookup
- [ ] Publish native template interfaces across modules

### tuple-results

**3/5** completed · [Back to high-level](#high-level)

- [x] Return and destructure heterogeneous values · [MultipleResultsDifferential](../internal/cppfrontendtest/multiple_results_test.go)
- [x] Name and reuse tuple shapes · [TupleAliases](../internal/cppfrontendtest/tuple_alias_test.go)
- [x] Expand supported tuple spreads · [TupleSpread](../internal/cppfrontendtest/tuple_spread_test.go)
- [ ] Transfer nested resources in tuple elements
- [ ] Track the lifetime of borrowed tuple components

### rest-parameters

**3/5** completed · [Back to high-level](#high-level)

- [x] Collect homogeneous trailing arguments · [VariadicsDifferential](../internal/cppfrontendtest/variadics_test.go)
- [x] Preserve variadic argument order · [VariadicsEvaluationOrder](../internal/cppfrontendtest/variadics_composition_test.go)
- [x] Infer generic rest arguments · [GenericRest](../internal/cppfrontendtest/generic_rest_test.go)
- [ ] Invoke variadic callbacks through method values
- [ ] Bound rest storage in freestanding builds

### interfaces

**3/5** completed · [Back to high-level](#high-level)

- [x] Check structural method signatures · [InterfaceSignatures](../internal/cppfrontendtest/interfaces_test.go)
- [x] Dispatch through a typed value interface · [InterfacesDifferential](../internal/cppfrontendtest/interfaces_test.go)
- [x] Import interfaces from modules · [InterfacesModules](../internal/cppfrontendtest/interfaces_integration_test.go)
- [ ] Adapt source classes to interfaces
- [ ] Instantiate generic interfaces

### defer

**2/4** completed · [Back to high-level](#high-level)

- [x] Run a deferred call on scope exit · [DeferredCallsDifferential](../internal/cppfrontendtest/deferred_calls_test.go)
- [x] Defer concrete generic instantiations · [DeferredGenerics](../internal/cppfrontendtest/deferred_generics_test.go)
- [ ] Defer indirect callbacks with retained arguments
- [ ] Propagate exceptions from deferred cleanup

### tasks

**3/5** completed · [Back to high-level](#high-level)

- [x] Start and join a worker · [TasksDifferential](../internal/cppfrontendtest/tasks_test.go)
- [x] Transport worker results by value · [TaskData](../internal/cppfrontendtest/task_data_test.go)
- [x] Join tasks across branches · [TaskControlsDifferential](../internal/cppfrontendtest/task_controls_test.go)
- [ ] Resolve dependencies among a graph of tasks
- [ ] Select a bounded execution policy

### channels

**3/5** completed · [Back to high-level](#high-level)

- [x] Send and receive structured values · [ChannelData](../internal/cppfrontendtest/channel_data_test.go)
- [x] Coordinate multiple producers · [ChannelsMultipleProducers](../internal/cppfrontendtest/channels_test.go)
- [x] Wake waiting operations on close · [ChannelsCloseWaiters](../internal/cppfrontendtest/channels_lifetime_test.go)
- [ ] Support unbuffered rendezvous
- [ ] Choose among multiple ready channels

### bounded-storage

**2/4** completed · [Back to high-level](#high-level)

- [x] Enforce configured scalar pool capacity · [BoundedBoxesDifferential](../internal/cppfrontendtest/bounded_boxes_test.go)
- [x] Build a pool without heap allocation · [BoundedBoxesNoHeap](../internal/cppfrontendtest/bounded_boxes_integration_test.go)
- [ ] Store nontrivial native resources in bounded pools
- [ ] Enforce whole-program stack and work budgets

### numeric-library

**4/6** completed · [Back to high-level](#high-level)

- [x] Import numeric helpers · [StandardNumericDifferential](../internal/cppfrontendtest/standard_library_test.go)
- [x] Import text helpers · [StandardText](../internal/cppfrontendtest/standard_text_test.go)
- [x] Write values through the standard console module · [StandardConsole](../internal/cppfrontendtest/standard_console_test.go)
- [x] Read console input · [ConsoleInput](../internal/cppfrontendtest/console_input_test.go)
- [ ] Add a standard module for transcendental math
- [ ] Provide a standard file I/O module

### c-environment

**0/3** completed · [Back to low-level](#low-level)

- [ ] Exchange argc, argv and exit status with a hosted C entry point
- [ ] Check a freestanding C startup and termination contract without hosted dependencies
- [ ] Probe implementation limits, execution character sets and multibyte encodings

### c-preprocessing

**0/4** completed · [Back to low-level](#low-level)

- [ ] Resolve escaped newlines, universal character names and adjacent prefixed literals in C headers
- [ ] Import function-like and variadic macros without duplicating evaluation
- [ ] Compare macro rescanning, token pasting and stringification with C preprocessing
- [ ] Trace conditional includes, predefined macros, line directives, pragmas and diagnostics

### c-linkage

**0/3** completed · [Back to low-level](#low-level)

- [ ] Resolve tag, member, label and ordinary identifier namespaces independently
- [ ] Merge compatible declarations and reject conflicting composite types across C units
- [ ] Distinguish tentative definitions, internal linkage, extern inline and thread-local storage

### c-qualifiers

**0/3** completed · [Back to low-level](#low-level)

- [ ] Preserve const and volatile at each level of a nested declarator
- [ ] Check restrict access contracts across aliased pointer arguments
- [ ] Distinguish qualified atomic objects from non-atomic storage in imported signatures

### c-expressions

**0/4** completed · [Back to low-level](#low-level)

- [ ] Resolve _Generic selections without evaluating the controlling expression
- [ ] Preserve array and function conversions and their unevaluated exceptions
- [ ] Compare comma, conditional and compound assignment sequencing on defined inputs
- [ ] Distinguish address constants, null pointer constants and integer constant expressions

### c-aggregate-layout

**2/5** completed · [Back to low-level](#low-level)

- [x] Compare signed, unsigned and zero-width bit-field storage against the selected C compiler · [CRecordBitFields](../internal/cppfrontendtest/c_record_bit_fields_test.go)
- [x] Round-trip const and fixed-width bit-fields through nested by-value C aggregates · [CRecordBitFields](../internal/cppfrontendtest/c_record_bit_fields_test.go)
- [ ] Resolve nested anonymous structs and unions in C headers
- [ ] Preserve multidimensional array fields and flexible trailing storage in C records
- [ ] Import named C unions with checked member access

### c-array-parameters

**2/3** completed · [Back to low-level](#low-level)

- [ ] Evaluate variable array bounds once and retain each row stride
- [x] Enforce minimum extents on static array parameters · [CStaticArrayMinimum](../internal/cppfrontendtest/c_static_array_minimum_test.go)
- [x] Distinguish pointers to arrays from adjusted array parameters in C declarations · [CFixedArrayDeclarators](../internal/cppfrontendtest/c_fixed_array_declarators_test.go)

### c-initialization

**0/3** completed · [Back to low-level](#low-level)

- [ ] Resolve mixed array index and field designators with omitted subobjects
- [ ] Preserve block and file scope compound literal lifetimes
- [ ] Compare static zero initialization and address relocations across C units

### c-call-boundary

**1/3** completed · [Back to low-level](#low-level)

- [ ] Apply default argument promotions at a variadic C boundary
- [x] Distinguish legacy unspecified parameters from a void parameter list under C17 · [CRecordArrays](../internal/cppfrontendtest/c_record_arrays_test.go)
- [ ] Reject jumps into the scope of variably modified C objects

### c-effective-type

**0/3** completed · [Back to low-level](#low-level)

- [ ] Track effective type after writes and byte copies into allocated storage
- [ ] Keep byte inspection distinct from typed reads of padding or trap representations
- [ ] Verify over-aligned C objects and alignment requirements of pointer conversions

### c-library-model

**0/3** completed · [Back to low-level](#low-level)

- [ ] Compare C feature, limit and format macros under the configured data model
- [ ] Check NDEBUG and errno behavior across C calls with a non-failing assertion
- [ ] Resolve reserved names and macro versus function declarations in mixed headers

### c-math

**0/3** completed · [Back to low-level](#low-level)

- [ ] Pass C complex values through a C caller and compare both components
- [ ] Select type-generic real and complex functions including long double
- [ ] Check advertised IEC floating-point options, exception flags and math error reporting

### c-text

**1/3** completed · [Back to low-level](#low-level)

- [x] Check locale-sensitive classification and collation against C · [CLocaleText](../internal/cppfrontendtest/c_locale_text_test.go)
- [ ] Preserve conversion state for incomplete and invalid multibyte sequences
- [ ] Compare bounded byte and wide-string copies with overlap and termination rules

### c-io

**1/3** completed · [Back to low-level](#low-level)

- [x] Preserve FILE ownership, positioning, buffering, EOF and error indicators · [CStdioStreams](../internal/cppfrontendtest/c_stdio_streams_test.go)
- [ ] Check variadic format arguments and bounded scan destinations
- [ ] Validate va_list initialization, copying, consumption and cleanup

### c-runtime

**0/4** completed · [Back to low-level](#low-level)

- [ ] Preserve the original allocation when nonzero realloc fails and track aligned storage
- [ ] Compare strto end pointers, qsort and bsearch callback contracts
- [ ] Check environment string lifetimes and normal exit handler ordering
- [ ] Distinguish calendar, broken-down and processor time in C APIs

### c-control

**0/2** completed · [Back to low-level](#low-level)

- [ ] Diagnose nonlocal jumps across live resources without executing unsafe paths
- [ ] Restrict signal handlers to permitted operations and storage

### c-concurrency

**0/2** completed · [Back to low-level](#low-level)

- [ ] Preserve C atomic initialization, fences and memory orders in C callers
- [ ] Map C thread entry, join, mutexes, conditions and thread-specific destructors

### c-optional

**0/2** completed · [Back to low-level](#low-level)

- [ ] Report unsupported optional floating and analyzability profiles from feature macros
- [ ] Check opt-in bounds-checked interfaces and constraint-handler contracts only where available

### cpp-translation

**0/3** completed · [Back to low-level](#low-level)

- [ ] Map raw strings, encoding prefixes and user-defined literal tokens in headers
- [ ] Track conditional includes, feature tests and __VA_OPT__ expansion with the selected compiler
- [ ] Preserve include provenance and source locations in diagnostics for expanded declarations

### cpp-program

**0/3** completed · [Back to low-level](#low-level)

- [ ] Check one-definition requirements for inline variables and functions across native units
- [ ] Distinguish language linkage of function names from linkage of function types
- [ ] Compare static and thread-local dynamic initialization, local guards and termination order

### cpp-objects

**0/3** completed · [Back to low-level](#low-level)

- [ ] Respect potentially overlapping subobjects and no_unique_address storage
- [ ] Track transparent replacement, implicit lifetime creation and destruction before reuse
- [ ] Compare object and value representations without reading indeterminate bytes

### cpp-lookup

**0/3** completed · [Back to low-level](#low-level)

- [ ] Select hidden friends using argument-dependent lookup
- [ ] Resolve inline namespaces and internal declarations in unnamed namespaces
- [ ] Diagnose member hiding and ambiguous lookup in virtual base hierarchies

### cpp-conversions

**0/3** completed · [Back to low-level](#low-level)

- [ ] Check multilevel qualification conversions and null pointer conversions
- [ ] Distinguish static_cast, const_cast and reinterpret_cast for qualified object pointers
- [ ] Respect conditional explicit constructors and conversion operators in copy initialization

### cpp-rtti

**0/2** completed · [Back to low-level](#low-level)

- [ ] Map checked downcasts and cross-casts including null results
- [ ] Compare dynamic type identity, type_index and failed reference cast exceptions

### cpp-allocation

**0/3** completed · [Back to low-level](#low-level)

- [ ] Resolve class-specific, placement, nothrow and aligned allocation overloads
- [ ] Select matching array, sized, aligned and destroying delete forms
- [ ] Check deallocation and partial array cleanup after constructor failure

### cpp-declarations

**0/4** completed · [Back to low-level](#low-level)

- [ ] Preserve decltype(auto) and cv-ref deduction for parenthesized expressions
- [ ] Decompose native arrays, tuple-like values and class members with structured bindings
- [ ] Carry standard diagnostics, fallthrough and optimization attributes through declarations
- [ ] Distinguish constinit, constexpr and inline variable storage

### cpp-inline-assembly

**0/5** completed · [Back to low-level](#low-level)

- [ ] Emit an asm() statement with its template string unchanged
- [ ] Bind outputs, inputs and clobbers to source values with unchanged constraint strings
- [ ] Branch from asm goto to source labels
- [ ] Check declared operand and memory effects of asm statements at the Koichiro boundary
- [ ] Select asm statements by target CPU and operating system

### cpp-initialization

**0/3** completed · [Back to low-level](#low-level)

- [ ] Compare initializer_list overload priority and narrowing diagnostics
- [ ] Check parenthesized and designated aggregate initialization with default member values
- [ ] Construct prvalues with deleted copy and move operations under guaranteed elision

### cpp-arrays

**0/3** completed · [Back to low-level](#low-level)

- [ ] Preserve unknown-bound native arrays and multidimensional declarators
- [ ] Distinguish binding an array reference from array-to-pointer conversion in overloads
- [ ] Lower range-for over native arrays with correct bound and element identity

### cpp-members

**0/5** completed · [Back to low-level](#low-level)

- [ ] Represent data and function member pointers and invoke them on compatible receivers
- [ ] Resolve const, volatile and ref-qualified member overloads with noexcept types
- [ ] Resolve friend access, nested types and injected class names
- [ ] Determine implicit deletion and triviality of defaulted special members
- [ ] Preserve mutable members and C++ bit-field width and binding restrictions

### cpp-comparisons

**0/2** completed · [Back to low-level](#low-level)

- [ ] Preserve strong, weak and partial ordering including unordered results
- [ ] Resolve reversed comparison candidates and defaulted comparisons on base subobjects

### cpp-template-lookup

**0/3** completed · [Back to low-level](#low-level)

- [ ] Separate definition-time lookup from instantiation-time lookup for dependent names
- [ ] Distinguish substitution failure from a hard error in an instantiated body
- [ ] Apply partial ordering to function templates and partial specializations

### cpp-template-forms

**0/4** completed · [Back to low-level](#low-level)

- [ ] Select class template deduction guides including aggregate candidates
- [ ] Accept structural non-type arguments and template-template parameters
- [ ] Expand packs in fold expressions and using declarations
- [ ] Preserve explicit instantiation and extern template across native units

### cpp-concepts

**0/2** completed · [Back to low-level](#low-level)

- [ ] Evaluate type, compound, simple and nested requirements in a requires-expression
- [ ] Normalize constraints and resolve subsumption between viable overloads

### cpp-constant-evaluation

**0/3** completed · [Back to low-level](#low-level)

- [ ] Reject nonconstant immediate invocations while preserving permitted constexpr paths
- [ ] Avoid instantiating discarded if constexpr branches
- [ ] Check temporary dynamic storage and lifetime bounds during constant evaluation

### cpp-exception-contracts

**0/2** completed · [Back to low-level](#low-level)

- [ ] Preserve conditional noexcept in function types and overriding members
- [ ] Compare handler matching, rethrows and function try blocks during construction

### cpp-modules

**0/3** completed · [Back to low-level](#low-level)

- [ ] Import exported declarations across C++ interface units and partitions
- [ ] Resolve header units and global module fragments with the correct macro visibility
- [ ] Distinguish module ownership, reachability and private fragments

### cpp-coroutines

**0/2** completed · [Back to low-level](#low-level)

- [ ] Resolve promise and awaiter protocols for co_await, co_return and co_yield
- [ ] Check suspended frame borrows, resumption and destruction on early exit

### cpp-memory-model

**1/3** completed · [Back to low-level](#low-level)

- [ ] Check synchronization and happens-before edges for shared native objects
- [x] Diagnose conflicting unordered accesses without executing a data race · [MemoryModelRaces](../internal/cppfrontendtest/concurrency_semantics_test.go)
- [ ] Track forward progress guarantees for native thread and parallel algorithm execution

### cpp-library-support

**0/3** completed · [Back to low-level](#low-level)

- [ ] Compare feature-test macros and hosted or freestanding availability
- [ ] Check numeric_limits specializations for target-dependent types
- [ ] Preserve caller source_location for imported default arguments

### cpp-c-library

**0/3** completed · [Back to low-level](#low-level)

- [ ] Distinguish std and global lookup for corresponding C and C++ headers
- [ ] Resolve C++ overloads of C functions with const and mutable pointer results
- [ ] Handle macro-only facilities separately from callable standard library declarations

### cpp-diagnostics

**0/2** completed · [Back to low-level](#low-level)

- [ ] Preserve error_code category identity and error_condition comparisons
- [ ] Transfer exception_ptr and nested exceptions through checked native calls

### cpp-meta

**0/3** completed · [Back to low-level](#low-level)

- [ ] Check transformation and invocation traits against native types and qualifiers
- [ ] Preserve pair piecewise construction and conditional swap behavior
- [ ] Compare endian queries and bitset proxy writes with native C++

### cpp-vocabulary

**0/4** completed · [Back to low-level](#low-level)

- [ ] Preserve reference elements through get, tie and apply
- [ ] Check disengagement and destruction when replacing optional payloads
- [ ] Dispatch visit across alternatives and handle valueless states
- [ ] Preserve stored type identity and failed any_cast behavior

### cpp-call-wrappers

**0/2** completed · [Back to low-level](#low-level)

- [ ] Invoke native member pointers through reference_wrapper and std::invoke
- [ ] Check std::function target lifetime, copying and empty invocation

### cpp-library-memory

**0/4** completed · [Back to low-level](#low-level)

- [ ] Transfer unique_ptr with a custom deleter and preserve array specialization
- [ ] Track shared_ptr aliasing, weak_ptr expiry and control block identity
- [ ] Pair polymorphic allocator resources and honor scoped allocator propagation
- [ ] Check construction and destruction of partial uninitialized ranges

### cpp-strings

**0/2** completed · [Back to low-level](#low-level)

- [ ] Preserve custom character traits and allocator state in basic_string
- [ ] Invalidate string_view slices on owner mutation, reallocation and destruction

### cpp-sequences

**0/4** completed · [Back to low-level](#low-level)

- [ ] Check std::array and vector data lifetimes through dynamic and fixed extent spans
- [ ] Compare vector and deque iterator invalidation after insert and erase
- [ ] Preserve node identity across list and forward_list splice operations
- [ ] Verify stack, queue and priority_queue ordering and empty access guards

### cpp-associative

**0/3** completed · [Back to low-level](#low-level)

- [ ] Check native comparators, heterogeneous lookups and equivalent keys in multi-containers
- [ ] Preserve hash equality and distinguish iterator from reference validity on rehash
- [ ] Transfer extracted nodes between allocator-compatible containers

### cpp-iterators

**0/3** completed · [Back to low-level](#low-level)

- [ ] Map iterator categories, proxy references and non-common sentinels
- [ ] Reject dangling iterators returned from non-borrowed temporary ranges
- [ ] Preserve lazy evaluation and capture lifetime in composed range adaptors

### cpp-algorithms

**0/3** completed · [Back to low-level](#low-level)

- [ ] Resolve constrained ranges algorithms with custom projections
- [ ] Preserve sequential and parallel execution policy contracts
- [ ] Compare ordered accumulation, scans and permitted reduction results

### cpp-numerics

**0/4** completed · [Back to low-level](#low-level)

- [ ] Check complex overload selection and constants at each supported precision
- [ ] Preserve valarray slice assignment and proxy lifetimes
- [ ] Round-trip deterministic engine state and check distribution bounds
- [ ] Compare compile-time ratio normalization and overflow diagnostics

### cpp-clock

**0/2** completed · [Back to low-level](#low-level)

- [ ] Map time_point and duration conversions across periods and clock types
- [ ] Check civil dates and ambiguous local times with a fixed time zone database

### cpp-text-library

**0/4** completed · [Back to low-level](#low-level)

- [ ] Preserve charconv result pointers and out-of-range errors
- [ ] Resolve custom formatters and check malformed format diagnostics
- [ ] Track locale facet lifetimes and availability of deprecated conversion facilities
- [ ] Preserve match subrange lifetimes and regex grammar options

### cpp-streams

**0/3** completed · [Back to low-level](#low-level)

- [ ] Preserve formatted extraction state, flags and exception masks
- [ ] Track file and string stream buffer ownership including deprecated frozen buffers
- [ ] Check synchronized emission and flush boundaries for concurrent writers

### cpp-filesystem

**0/2** completed · [Back to low-level](#low-level)

- [ ] Preserve native path encodings and distinguish lexical from canonical paths
- [ ] Compare error_code and throwing overloads during directory traversal

### cpp-threads

**0/4** completed · [Back to low-level](#low-level)

- [ ] Check jthread joining, stop callbacks and thread lifetime contracts
- [ ] Transfer promise results and exceptions through shared and unique futures
- [ ] Verify lock ownership around condition variable waits and shared locking
- [ ] Preserve semaphore counts, latch completion and barrier phases

### cpp-library-atomics

**2/3** completed · [Back to low-level](#low-level)

- [x] Validate atomic_ref alignment, storage lifetime and exclusive access requirements · [AtomicRefRequirements](../internal/cppfrontendtest/concurrency_semantics_test.go)
- [ ] Check ownership effects of atomic smart pointer replacements
- [x] Verify wait and notification protocols without depending on scheduling order · [AtomicWaitProtocols](../internal/cppfrontendtest/concurrency_semantics_test.go)

### c23-types

**0/4** completed · [Back to low-level](#low-level)

- [ ] Preserve _BitInt precision and its distinct conversion ranks
- [ ] Gate decimal floating types and literals on target support
- [ ] Check typeof, typeof_unqual and inferred auto object declarations
- [ ] Distinguish nullptr, bool and fixed underlying enum types in C23 signatures

### c23-language

**0/4** completed · [Back to low-level](#low-level)

- [ ] Resolve #embed resources, __has_include and __VA_OPT__ under C23
- [ ] Check constexpr objects, empty initializers and storage classes on compound literals
- [ ] Preserve standard attributes and reject removed unprototyped definition forms
- [ ] Read binary constants, digit separators and updated UTF-8 literals

### c23-library

**0/3** completed · [Back to low-level](#low-level)

- [ ] Compare type-generic C bit utilities including zero inputs
- [ ] Check C checked arithmetic status and destination writes at signedness boundaries
- [ ] Check sized deallocation, explicit memory clearing and new string allocation functions

### cpp23-language

**0/5** completed · [Back to low-level](#low-level)

- [ ] Resolve explicit object parameters without an implicit receiver
- [ ] Map multidimensional subscripts and static call operators
- [ ] Compare range-for temporary lifetimes and simplified implicit move
- [ ] Evaluate if consteval and local static constants under C++23 rules
- [ ] Preserve size suffixes, alias declarations in initializers and assume attributes

### cpp23-utilities

**0/3** completed · [Back to low-level](#low-level)

- [ ] Transport expected values and errors including void success
- [ ] Resolve optional fixed-width floating types and extended ranks
- [ ] Check stacktrace availability and capture without assuming symbol text

### cpp23-containers

**0/4** completed · [Back to low-level](#low-level)

- [ ] Preserve flat associative container ordering and iterator invalidation
- [ ] Compare multidimensional extents, strides and accessor state
- [ ] Check generator suspension lifetime, nested yields and early destruction
- [ ] Check zip and chunk view lifetimes and ranges::to conversions

### cpp23-io

**0/4** completed · [Back to low-level](#low-level)

- [ ] Compare formatted output and encoding errors for print and println
- [ ] Check span stream capacity, positions and buffer ownership
- [ ] Resolve standard module exports through std and std.compat
- [ ] Preserve move_only_function qualification and out_ptr ownership transfer

## Maintaining the checklist

Use the development report generator from the repository root. Add `-format=json` for stable item IDs and evidence.

```sh
go run -buildvcs=false ./tools/coverage-report -surface-milestones > docs/cpp-feature-milestones.md
go run -buildvcs=false ./tools/coverage-report -surface-only > docs/cpp-pomeranian-correspondence.md
```

To close an item, replace its `openGoal` in the [catalog](../tools/coverage-report) with a `testedGoal` using the same ID and goal. Link a corresponding frontend test in the family evidence. Keep the baseline unchanged when closing or reopening items. Adding, removing or redefining goals requires a new inventory version and a separate baseline.

Goal fingerprint: `9c2741e3237e2c1dd122cbe69f73454bde6cd2f9af87fd7545c459f983f9f6a6`.
