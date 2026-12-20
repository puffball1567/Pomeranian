# Feature progress

Each item describes one selected behavior. A family can remain partial while individual items close. See the [correspondence table](cpp-pomeranian-correspondence.md) for the broader acceptance criteria.

| Layer | Progress | Done | Open | Completed since start | Reopened |
| --- | --- | ---: | ---: | ---: | ---: |
| [low-level](#low-level) | `██████░░░░` | 134/233 | 99 | +4 | 0 |
| [high-level](#high-level) | `██████░░░░` | 59/98 | 39 | +0 | 0 |

Version 1 · [Initial snapshot](../tools/coverage-report/milestones/v1-start.txt) · Counts measure checklist items. They do not estimate development effort or overall language coverage.

## Changes since the initial snapshot

- **Completed** [switch/promotion](#switch) — Apply C++ integral promotions to case constants
- **Completed** [overloads/promotion](#overloads) — Rank numeric promotions ahead of conversions
- **Completed** [native-functions/writes](#native-functions) — Lend writable C buffers with checked output lengths
- **Completed** [atomics/query](#atomics) — Query lock freedom for an individual object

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
| [target-integers](#target-integers) | `████░░░░░░` | 2/5 | 3 | +0 | 0 |
| [floating-values](#floating-values) | `███████░░░` | 7/10 | 3 | +0 | 0 |
| [numeric-operators](#numeric-operators) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [if-else](#if-else) | `██████░░░░` | 5/9 | 4 | +0 | 0 |
| [loops](#loops) | `██████░░░░` | 7/11 | 4 | +0 | 0 |
| [switch](#switch) | `████████░░` | 6/8 | 2 | +1 | 0 |
| [functions](#functions) | `██████░░░░` | 3/5 | 2 | +0 | 0 |
| [overloads](#overloads) | `███████░░░` | 4/6 | 2 | +1 | 0 |
| [function-pointers](#function-pointers) | `████████░░` | 7/9 | 2 | +0 | 0 |
| [lambda-environments](#lambda-environments) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [records](#records) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [classes](#classes) | `█████░░░░░` | 4/8 | 4 | +0 | 0 |
| [inheritance](#inheritance) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [destructors](#destructors) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [references](#references) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [raw-pointers](#raw-pointers) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [layout](#layout) | `██████░░░░` | 4/7 | 3 | +0 | 0 |
| [templates](#templates) | `████░░░░░░` | 3/7 | 4 | +0 | 0 |
| [compile-time](#compile-time) | `███████░░░` | 4/6 | 2 | +0 | 0 |
| [exceptions](#exceptions) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [native-functions](#native-functions) | `████████░░` | 12/15 | 3 | +1 | 0 |
| [native-classes](#native-classes) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [native-contracts](#native-contracts) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [c-abi](#c-abi) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [enums](#enums) | `██████░░░░` | 4/7 | 3 | +0 | 0 |
| [unions](#unions) | `█████░░░░░` | 4/8 | 4 | +0 | 0 |
| [namespaces](#namespaces) | `███░░░░░░░` | 2/6 | 4 | +0 | 0 |
| [operator-overloads](#operator-overloads) | `█████░░░░░` | 3/6 | 3 | +0 | 0 |
| [atomics](#atomics) | `████████░░` | 6/8 | 2 | +1 | 0 |
| [mmio](#mmio) | `███░░░░░░░` | 2/6 | 4 | +0 | 0 |
| [header-discovery](#header-discovery) | `█████░░░░░` | 4/8 | 4 | +0 | 0 |
| [is-finite](#is-finite) | `██████████` | 1/1 | 0 | +0 | 0 |
| [is-nan](#is-nan) | `██████████` | 1/1 | 0 | +0 | 0 |
| [is-infinite](#is-infinite) | `██████████` | 1/1 | 0 | +0 | 0 |
| [sign-bit](#sign-bit) | `██████████` | 1/1 | 0 | +0 | 0 |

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

**2/5** completed · [Back to low-level](#low-level)

- [x] Size and difference types at the selected target width · [TargetWidthDifferential](../internal/cppfrontendtest/target_width_test.go)
- [x] Target width checks for different data models · [TargetWidthProfiles](../internal/cppfrontendtest/target_width_test.go)
- [ ] Distinguish ABI types of identical width in overloads
- [ ] Round-trip a pointer through uintptr_t
- [ ] Run width probes on each supported target ABI

### floating-values

**7/10** completed · [Back to low-level](#low-level)

- [x] Binary32 and binary64 arithmetic and comparisons · [FloatingPointDifferential](../internal/cppfrontendtest/floating_point_test.go)
- [x] Explicit floating to integer conversions · [FloatingIntegerDifferential](../internal/cppfrontendtest/floating_integer_test.go)
- [x] Floating value bit representation · [FloatingBitsDifferential](../internal/cppfrontendtest/floating_bits_test.go)
- [x] Fold floating literals and arithmetic at compile time · [FloatingConstants](../internal/cppfrontendtest/floating_constants_test.go)
- [x] Fold rounding and neighboring floating values · [FloatingMathConstants](../internal/cppfrontendtest/floating_math_constants_test.go)
- [x] Floating parameters and results in native libraries · [FloatingPointLibrary](../internal/cppfrontendtest/floating_point_library_test.go)
- [x] Reject incompatible fast-math settings · [FloatingPointRejectsFastMath](../internal/cppfrontendtest/floating_point_library_test.go)
- [ ] Evaluate transcendental functions in constant expressions
- [ ] Check native rounding modes at foreign boundaries
- [ ] Compare subnormal results on additional target profiles

### numeric-operators

**3/5** completed · [Back to low-level](#low-level)

- [x] Fixed-width arithmetic, shifts and bitwise operators · [IntegerOperatorsDifferential](../internal/cppfrontendtest/integer_operators_test.go)
- [x] Checked integer arithmetic with overflow status · [CheckedArithmeticDifferential](../internal/cppfrontendtest/checked_arithmetic_test.go)
- [x] Saturating add, subtract and multiply · [SaturatingArithmeticDifferential](../internal/cppfrontendtest/saturating_arithmetic_test.go)
- [ ] Preserve C++ mixed signed and unsigned promotion rules
- [ ] Support conversions involving user-defined numeric types

### if-else

**5/9** completed · [Back to low-level](#low-level)

- [x] Lexical branching and early returns · [ControlDifferential](../internal/cppfrontendtest/control_test.go)
- [x] Integer and floating conditions · [NumericConditionsDifferential](../internal/cppfrontendtest/numeric_conditions_test.go)
- [x] Scope a binding to the condition and branches · [ScopedConditionDifferential](../internal/cppfrontendtest/scoped_condition_test.go)
- [x] Evaluate condition actions exactly once · [ConditionActionsSingleEvaluation](../internal/cppfrontendtest/condition_actions_test.go)
- [x] Track possible moves through conditional owner selection · [OwnerSelection](../internal/cppfrontendtest/owner_selection_test.go)
- [ ] Use a branch predicate to recover a conditionally moved owner
- [ ] Merge reference bindings across branches
- [ ] Accept nullable native pointer conditions
- [ ] Resolve contextual class conversions to bool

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

**6/8** completed · [Back to low-level](#low-level)

- [x] Dispatch cases, default and fallthrough · [SwitchDifferential](../internal/cppfrontendtest/switch_test.go)
- [x] Nested dispatch with break and loop continue · [SwitchDifferential](../internal/cppfrontendtest/switch_test.go)
- [x] Track moves across fallthrough paths · [SwitchJoins](../internal/cppfrontendtest/switch_joins_test.go)
- [x] Preserve valid borrows inside case bodies · [BorrowSwitch](../internal/cppfrontendtest/borrow_switch_test.go)
- [x] Preserve evaluation order for consuming labels · [SwitchDispatchOwnership](../internal/cppfrontendtest/switch_dispatch_test.go)
- [ ] Convert a class subject to an integral or enum type
- [x] Apply C++ integral promotions to case constants · [SwitchPromotions](../internal/cppfrontendtest/scalar_parity_test.go)
- [ ] Dispatch on unscoped native enum values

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

**4/8** completed · [Back to low-level](#low-level)

- [x] Reject incompatible nominal class field types · [ClassesRejections](../internal/cppfrontendtest/classes_validation_test.go)
- [x] Construct field values in declaration order with trailing defaults · [ClassesSyntaxDifferential](../internal/cppfrontendtest/classes_test.go)
- [x] Call read-only value methods · [ClassesDifferential](../internal/cppfrontendtest/classes_test.go)
- [x] Apply constructor defaults at declared scalar widths · [ClassConstructorsDefaultsAndWidths](../internal/cppfrontendtest/class_constructors_test.go)
- [ ] Propagate in-place receiver mutations
- [ ] Enforce public, protected and private access
- [ ] Preserve native class identity across a library boundary
- [ ] Chain delegating constructors

### inheritance

**3/7** completed · [Back to low-level](#low-level)

- [x] Initialize a single base before derived fields · [ClassInheritance](../internal/cppfrontendtest/class_inheritance_test.go)
- [x] Bind a local base reference to a derived object · [ClassInheritance](../internal/cppfrontendtest/class_inheritance_test.go)
- [x] Select overrides for a statically known derived object · [ClassInheritance](../internal/cppfrontendtest/class_inheritance_test.go)
- [ ] Dispatch through a runtime-selected base reference
- [ ] Pass arguments to a base constructor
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

**4/7** completed · [Back to low-level](#low-level)

- [x] Query size and alignment · [LayoutQueriesDifferential](../internal/cppfrontendtest/layout_queries_test.go)
- [x] Compute offsets inside fixed arrays · [FixedArrayOffsets](../internal/cppfrontendtest/fixed_array_offsets_test.go)
- [x] Respect explicit native struct alignment · [NativeStructAlignment](../internal/cppfrontendtest/native_struct_alignment_test.go)
- [x] Reinterpret the representation of supported native structs · [NativeStructBitCast](../internal/cppfrontendtest/native_struct_bit_cast_test.go)
- [ ] Validate packed foreign offsets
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

**3/6** completed · [Back to low-level](#low-level)

- [x] Export only explicitly selected symbols · [CABILibraryDifferential](../internal/cppfrontendtest/cabi_library_test.go)
- [x] Compile a C11 caller against the emitted header · [CABILibraryDifferential](../internal/cppfrontendtest/cabi_library_test.go)
- [x] Exchange boolean values through byte transport · [CABILibraryDifferential](../internal/cppfrontendtest/cabi_library_test.go)
- [ ] Export aggregate layouts with matching offsets
- [ ] Transfer resource ownership to a C caller
- [ ] Publish pointer lifetimes in generated headers

### enums

**4/7** completed · [Back to low-level](#low-level)

- [x] Resolve scoped enum types from headers · [NativeEnumHeaders](../internal/cppfrontendtest/native_enum_headers_test.go)
- [x] Re-export enum aliases · [NativeEnumAliasExports](../internal/cppfrontendtest/native_enum_alias_exports_test.go)
- [x] Use scoped enum member values · [NativeEnumMemberValues](../internal/cppfrontendtest/native_enum_member_values_test.go)
- [x] Preserve enum identity in native calls · [NativeEnumSignatures](../internal/cppfrontendtest/native_enum_signatures_test.go)
- [ ] Declare source enums
- [ ] Implement unscoped enum conversions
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

## Maintaining the checklist

Use the development report generator from the repository root. Add `-format=json` for stable item IDs and evidence.

```sh
go run -buildvcs=false ./tools/coverage-report -surface-milestones > docs/cpp-feature-milestones.md
go run -buildvcs=false ./tools/coverage-report -surface-only > docs/cpp-pomeranian-correspondence.md
```

To close an item, replace its `openGoal` in the [catalog](../tools/coverage-report) with a `testedGoal` using the same ID and goal. Link a corresponding frontend test in the family evidence. Keep the baseline unchanged when closing or reopening items. Adding, removing or redefining goals requires a new inventory version and a separate baseline.

Goal fingerprint: `318f60a08a3730bb90026d1d4e684bdb92994f75fd0d2527adda381b2195f1a8`.
