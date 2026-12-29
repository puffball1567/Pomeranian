package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// The denominator stays aligned with the existing versioned C++ capability
// plan; backend-only implementations do not imply source availability.
func cppSourceCatalog() []backendCapability {
	rows := backendCatalog("cpp")
	type connection struct {
		status                                       syntaxStatus
		scope, remaining, file, test, implementation string
	}
	connected := map[string]connection{
		"methods":                  {syntaxPartial, "Explicit first-parameter this declarations lower by-value member calls on scalar, record, fixed-array and owning string values to ordinary checked KIR calls. Exact receivers and ranked numeric arguments in fixed-parameter overloads, transparent aliases, chaining, recursion, receiver-dependent trailing defaults, nested callbacks, lexical method-name shadowing and callable record-field precedence work without runtime method dispatch. Overloaded methods compose with separately named native library wrappers and bounded freestanding value code. Scope-bound const method values evaluate and save an independent receiver exactly once, support typed aliases and synchronous array callbacks, and preserve receiver-dependent defaults and independent copies on each call. Direct bounded value invocations need no runtime callable object.", "C++ native class methods, receiver references/mutation, escaping bound method values, C++ implicit conversion/ranking, direct overloaded-name calls/function values, public overload names and runtime-selected virtual dispatch.", "value_methods_test.go", "TestCPPFrontendValueMethodsDifferential", "value_methods.cpp"},
		"global-initialization":    {syntaxPartial, "Module-level immutable fixed-width integer, boolean and byte-string constant expressions support dependency-ordered forward references, lexical local shadowing, default parameters and native C++ library output. Scalar arithmetic, bit operations, conversions, comparisons and lazy conditionals/boolean operators are type checked and folded before KIR emission. Cycles and invalid evaluated operations are rejected; references retain their declared widths. No runtime global storage or initialization is introduced.", "Runtime-initialized or mutable globals, cross-module initialization ordering, aggregate/owned globals, exported globals and constant function/layout evaluation.", "global_constants_test.go", "TestCPPFrontendGlobalConstantsDifferential", "parser.cpp"},
		"cpp-bounded-work":         {syntaxPartial, "The freestanding source driver optionally bounds direct source-function call-chain depth, checks unused functions and rejects recursion. An opt-in per-activation loop-body entry cap traps before an excess source iteration, including lowered for loops with continue. An opt-in ELF audit enforces a compiler-reported static-frame byte cap for every function in one object, rejecting dynamic or unrecognized stack usage. The compiled programs are compared with handwritten Go after these checks.", "Transitive native stack sums, helper/runtime call paths across objects, destruction work bounds, interrupt contracts and separately validated WCET assumptions; a loop-entry cap alone does not bound time spent in conditions or bodies.", "freestanding_calls_test.go", "TestCPPFrontendFreestandingCallDepth", "lower.cpp"},
		"cpp-freestanding":         {syntaxPartial, "The source driver selects a freestanding profile with integer/boolean functions, bindings, calls, branches, loops, scalar switches, lazy conditional selection, integer min/max, bit operations, checked/saturating arithmetic, runtime assertions, capped layout queries, static assertions, bit casts and explicit-endian byte conversion. Opt-in fixed arrays, records and mixed aggregates have separate per-value array-slot and scalar-leaf caps; an optional source-loop body entry cap traps before excess iterations. KIR rejects hosted values and unsupported operations. An opt-in ELF object audit command checks machine identity, exported entry, undefined symbols, writable static storage and optional per-function static-frame limits. Clang-built representative scalar, aggregate and control-flow objects pass the core audit and match handwritten Go.", "Mandatory target-build object audits, owned aggregates, total stack and execution-time bounds, hardware contracts and cross-target execution evidence.", "freestanding_source_test.go", "TestCPPFrontendFreestandingSource", "lower.cpp"},
		"cpp-foreign-functions":    {syntaxPartial, "Named import cpp from explicit checked binding catalogs, local aliases, scalar/fixed-array/explicit-string/void signatures (string views, values, const references, checked C strings and owning results) and trusted call-scoped const-ref and read-only dynamic/fixed-extent span arguments; source type checking, hosted KIR lowering and native-library call sequencing. Dynamic/fixed read-only span results copy into fixed arrays under explicit lifetime contracts, checking dynamic lengths before access. Explicit const-ref-copy results materialize independent scalar/string/fixed-array values under an until-copy contract. Explicit string-view-copy results materialize owning strings under a trusted until-copy lifetime contract. Length-delimited string buffers preserve embedded NUL with automatic byte counts. Read-only scalar buffers expand to pointer and element-count arguments. Explicit owning string-array arguments/results and call-scoped array const references preserve independent values. Explicit dynamic/fixed array spans support read-only string and nested string-array views. Explicit scalar/string/fixed-array type and typed integer/boolean constant arguments select concrete native function-template specializations.", "Automatic header discovery, C++ class/general-owner signatures, mutable/reference-result contracts, general template discovery and arbitrary native type/template-template arguments, exception mapping and Koichiro-verified borrow contracts.", "cpp_import_test.go", "TestCPPFrontendCPPImportDifferential", "parser.cpp"},
		"strings":                  {syntaxPartial, "Hosted owning byte strings: escaped literals, aliases, locals, direct parameters/results/defaults, concatenation, equality, length, checked byte indexing and slices, search and prefix/suffix tests; RAII C++ values with explicit hosted memory metadata.", "Unicode character operations, tagged/raw templates, aggregate/floating-point interpolation and floating-point conversions, portable C string ABI and escaping captures, allocator budgets, fixed-capacity/freestanding strings and copy optimization.", "strings_test.go", "TestCPPFrontendStringsDifferential", "strings.cpp"},
		"cpp-low-level-memory":     {syntaxPartial, "Type-only sizeOf/alignOf queries for concrete values and offsetOf for checked nested record field paths, evaluated by the target C++ compiler with no runtime operand; same-sized integer/uint8-array bitCast values with native byte order and explicit LE/BE integer byte encoding/decoding; staticAssert checks constant/layout conditions during target C++ compilation.", "Packed/foreign layouts, pointer operations, MMIO/volatile, atomics and target intrinsic contracts; cross-target execution evidence.", "layout_queries_test.go", "TestCPPFrontendLayoutQueriesDifferential", "layout_queries.cpp"},
		"cpp-native-intrinsics":    {syntaxPartial, "Checked population/zero counts, left/right rotation, bit/byte reversal, bit width, checked power-of-two rounding and single-bit predicates on unsigned 8/16/32/64-bit values; exact-width results, normalized signed/unsigned counts and single evaluation in C++20 output.", "Broader native operations, target-specific instructions and intrinsic safety/resource contracts; retained Go output rejects these operations.", "bit_transform_test.go", "TestCPPFrontendBitTransformDifferential", "bit_operations.cpp"},
		"machine-width-integers":   {syntaxPartial, "Explicit 32/64-bit pointer-width isize/usize/uintptr aliases, conversions and aggregate/callable composition; ILP32/LP64/LLP64 c_int/c_uint/c_long/c_ulong aliases, KIR target metadata and C++ implementation/header static checks. Clang cross-target compile checks exercise i686 Linux, x86-64 Linux and x86-64 Windows data models.", "General int/uint, nominal C++ type identity, pointer conversions, native ILP32/LLP64 execution evidence and full target profiles.", "target_width_test.go", "TestCPPFrontendTargetWidthDifferential", "type_aliases.cpp"},
		"aggregates":               {syntaxPartial, "Structural value records with aliases, inline types and shorthand literals; nested reads, copies, whole-value and mixed field/index writes, integer and lazy boolean/callback updates, fixed record arrays, integer/boolean-leaf value equality, callback fields, immutable captures and function parameters/results.", "General conditional constructor initialization, general destructors, shared identity, multiple inheritance, managed/reference fields, callback/reference equality and foreign layouts.", "records_test.go", "TestCPPFrontendRecordsDifferential", "records.cpp"},
		"closures-function-values": {syntaxPartial, "Capture-free named/local expression and block arrows, reusable signature aliases, callbacks/defaults, computed/chained calls, fixed callable arrays, lazy selection, contextual null with checked invocation and immediate const captures.", "Escaping/mutable captures and closure lifetimes, static non-null refinement and foreign callback contracts.", "function_values_test.go", "TestCPPFrontendFunctionValuesDifferential", "function_types.cpp"},
		"range-loops":              {syntaxPartial, "Fixed-array and byte-string for-of loops with one-time snapshots, optional index bindings via entries(), nested loops and break/continue/return; arrays also support nested array/record patterns.", "Slices/maps, Unicode iteration, default bindings and user-defined iterators.", "range_loops_test.go", "TestCPPFrontendRangeLoopsDifferential", "range_lower.cpp"},
		"arrays":                   {syntaxPartial, "Fixed scalar/callback/record arrays up to rank eight: nested literals, aliases, checked reads/writes, subarray replacement, integer and short-circuit boolean updates, integer/boolean-leaf value equality including records, len, ordered fixed-array concat/repeat/slice, map/reduce/reduceRight/every/some/findIndex/findLastIndex/countIf with optional int64 callback indices, value copies and function parameters/results.", "Owned/reference elements, general iterators and target storage budgets.", "arrays_test.go", "TestCPPFrontendArraysDifferential", "arrays.cpp"},
		"boolean-values":           {syntaxSupported, "Boolean literals, signatures, locals and operators.", "", "boolean_scope_test.go", "TestCPPFrontendBooleanScopeDifferential", "scalar_types.cpp"},
		"fixed-width-integers":     {syntaxSupported, "Signed/unsigned 8/16/32/64-bit scalar values.", "", "fixed_width_test.go", "TestCPPFrontendFixedWidthDifferential", "scalar_types.cpp"},
		"constants":                {syntaxPartial, "Scalar literals, local read-only runtime snapshots and typed module constants with dependency-ordered fixed-width expression evaluation, checked cycles and lazy branches.", "Callable constants, callback-based constant evaluation, exported/cross-module constants and general compile-time function/layout evaluation.", "declaration_lists_test.go", "TestCPPFrontendDeclarationListsDifferential", "check.cpp"},
		"local-bindings":           {syntaxPartial, "Typed/inferred scalar, fixed-array and record declarations, assignment, declaration lists, nested array/record destructuring declarations/reassignment with fixed-array/record rest and renamed fields and value snapshots.", "Dereference/general addressable targets and default patterns.", "declaration_lists_test.go", "TestCPPFrontendDeclarationListsDifferential", "check.cpp"},
		"numeric-operations":       {syntaxPartial, "Fixed-width operators, conversions, strict equality and min/max.", "Floating/complex and machine-width values; aggregate effects.", "integer_operators_test.go", "TestCPPFrontendIntegerOperatorsDifferential", "operators.cpp"},
		"named-types":              {syntaxPartial, "Transparent module-level scalar/fixed-array/function/record aliases with checked forward dependencies and composed type limits.", "Native C++ nominal ABI types, generic and local aliases.", "type_aliases_test.go", "TestCPPFrontendTypeAliasesDifferential", "type_aliases.cpp"},
		"direct-functions":         {syntaxPartial, "Scalar/fixed-array/record/void direct calls, recursion, nested array/record parameter patterns, whole-parameter defaults, top-level typed arrows, trailing commas and explicit scalar/string/fixed-array native C++ library exports.", "Owned signatures, escaping capturing functions, general-resource and record-bearing callback public library interfaces and void executable entry.", "trailing_commas_test.go", "TestCPPFrontendTrailingCommasDifferential", "parser.cpp"},
		"portable-generics":        {syntaxPartial, "Private named functions support one or more type parameters in direct scalar positions, fixed-array element positions (including nested fixed-array shapes), and owning dynamic-array element positions. Concrete arguments and inference from direct arguments are checked. Generic owning arrays support parameters, results, identity, append, and checked read/write results whose record fields carry the type parameter on the C++ backend; their storage remains unavailable to Go output. `T extends integer`, `T extends signedInteger` and `T extends unsignedInteger` enable checked integer operations with checked constraint forwarding; `T extends comparable` enables equality/inequality over booleans, fixed-width integers, owning byte strings, fixed arrays and records, including nested record/array values. String and floating-point comparable specializations are C++-only. Constraints lower through KIR to C++20 concepts and Go type sets. Fixed-array and scalar/boolean/record/heterogeneous cases are compared with handwritten Go; dynamic-array generic C++ results are compared with an independent handwritten Go oracle.", "Additional constraints and operators, generic function values, exports/methods, additional default initializer forms, nested generic containers, inference from result context and polymorphic recursion. Comparable excludes owning dynamic arrays and callback-bearing values; Go output continues to reject owning dynamic arrays and floating-point KIR.", "generics_test.go", "TestCPPFrontendPortableComparableGenerics", "parser.cpp"},
		"blocks-conditionals":      {syntaxPartial, "Lexical blocks, if/else with declaration/action initializers and conditional selection of scalar, fixed-array, callable and record values.", "Owned values and lifetime cleanup.", "control_test.go", "TestCPPFrontendControlDifferential", "check.cpp"},
		"returns":                  {syntaxPartial, "Scalar/fixed-array/record and bare void returns with branch/switch exit analysis.", "Owned and multiple-result transfers and cleanup.", "switch_test.go", "TestCPPFrontendSwitchDifferential", "control_flow.cpp"},
		"while-loops":              {syntaxPartial, "Scalar while/do loops and nested scopes.", "Aggregate/owned loop-carried values and general guaranteed-return analysis.", "do_loop_test.go", "TestCPPFrontendDoLoopDifferential", "do_lower.cpp"},
		"for-loops":                {syntaxPartial, "Scalar for loops with action lists, omitted clauses and continue updates.", "Aggregate/owned loop values and general guaranteed-return analysis.", "for_test.go", "TestCPPFrontendForDifferential", "for_lower.cpp"},
		"loop-jumps":               {syntaxPartial, "Unlabeled and loop-labeled break/continue across nested for/while/do/for-of loops, switches and lexical scopes. Checked labels lower to structured KIR with function-local routing state only for nonlocal targets; updates, conditions, snapshots and automatic string cleanup are preserved.", "Block/switch labels, arbitrary goto and general resource-owner/borrow backedges.", "labeled_loops_test.go", "TestCPPFrontendLabeledLoopsDifferential", "labeled_loops.cpp"},
		"switches":                 {syntaxPartial, "Scalar and hosted string value switches, declaration/action initializers, runtime labels, fallthrough and braced case scopes.", "Type/aggregate switches and shared unbraced case bindings.", "switch_test.go", "TestCPPFrontendSwitchDifferential", "check.cpp"},
		"c-abi-exports":            {syntaxPartial, "Scalar executable entry plus selected export c library functions/arrows, fixed-width and byte-transport boolean signatures, and nonempty by-value structural records containing fixed-width scalars or other such records. C11-compatible header output and native C++ namespace coexistence. Static packages include selected C headers. Linux x86-64 shared packages restrict and verify dynamic exports.", "Array, union, packed record, pointer and resource ABI contracts, export aliases and cross-target execution evidence.", "cabi_library_test.go", "TestCPPFrontendCABILibraryDifferential", "library_exports.cpp"},
	}
	for i := range rows {
		old := rows[i]
		row := pendingBackend(old.ID, old.Goal)
		row.Scope = "Not connected from the new C++ source frontend."
		if c, ok := connected[row.ID]; ok {
			row.Status = c.status
			row.SourceStatus = c.status
			row.Scope = c.scope
			row.Remaining = c.remaining
			row.Implementation = []string{"frontend/cpp/" + c.implementation}
			row.Evidence = []backendEvidence{{"internal/cppfrontendtest/" + c.file, c.test}}
			if row.ID == "portable-generics" {
				row.Implementation = append(row.Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendPortableIntegerGenerics"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendSignedUnsignedIntegerGenerics"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendComparableFloatGenericsCPPOnly"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendPortableGenericsDifferential"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendPortableGenericsRejections"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendFixedArrayGenericParameters"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendGenericDynamicArrayParameters"},
					backendEvidence{"internal/cppfrontendtest/generics_test.go", "TestCPPFrontendGenericDynamicArrayRejections"},
				)
			}
			if row.ID == "methods" {
				row.Implementation = append(row.Implementation, "frontend/cpp/overload_selection.cpp")
				row.Scope += " Same-receiver fixed overloads check arity and rank arithmetic conversions, reject ambiguous defaults and select saved method references through complete function type annotations."
				row.Implementation = append(row.Implementation, "frontend/cpp/method_overloads.cpp")
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/method_arguments_test.go", "TestCPPFrontendMethodArgumentsDifferential"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_test.go", "TestCPPFrontendMethodArgumentsNativeMemory"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_test.go", "TestCPPFrontendMethodArgumentsLowering"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_validation_test.go", "TestCPPFrontendMethodArgumentsRejections"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_validation_test.go", "TestCPPFrontendMethodArgumentsTraps"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_validation_test.go", "TestCPPFrontendMethodArgumentsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_composition_test.go", "TestCPPFrontendMethodArgumentsBytes"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_composition_test.go", "TestCPPFrontendMethodArgumentsEvaluationOrder"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_composition_test.go", "TestCPPFrontendMethodArgumentsLibrary"},
					backendEvidence{"internal/cppfrontendtest/method_arguments_composition_test.go", "TestCPPFrontendMethodArgumentsFreestanding"})
				row.Scope += " Nested immutable arrows can capture method bindings or aliases, retain their saved receiver/default adapters and deduplicate shared saved values."
				row.Implementation = append(row.Implementation, "frontend/cpp/capture_environments.cpp")
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/nested_callables_test.go", "TestCPPFrontendNestedCallablesDifferential"},
					backendEvidence{"internal/cppfrontendtest/nested_callables_composition_test.go", "TestCPPFrontendNestedCallablesBytes"})
				row.Implementation = append(row.Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/default_parameters.cpp", "frontend/cpp/local_arrows.cpp", "frontend/cpp/capture_lower.cpp", "frontend/cpp/bound_methods.cpp")
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/value_methods_test.go", "TestCPPFrontendValueMethodsLowering"},
					backendEvidence{"internal/cppfrontendtest/value_methods_test.go", "TestCPPFrontendValueMethodsRejections"},
					backendEvidence{"internal/cppfrontendtest/value_methods_test.go", "TestCPPFrontendValueMethodsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/value_methods_memory_test.go", "TestCPPFrontendValueMethodsNativeMemory"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_test.go", "TestCPPFrontendValueMethodOverloadsDifferential"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_test.go", "TestCPPFrontendValueMethodOverloadsLowering"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_test.go", "TestCPPFrontendValueMethodDeepChains"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_validation_test.go", "TestCPPFrontendValueMethodOverloadRejections"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_validation_test.go", "TestCPPFrontendValueMethodOverloadsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/value_methods_memory_test.go", "TestCPPFrontendValueMethodOverloadsNativeMemory"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_library_test.go", "TestCPPFrontendValueMethodOverloadsLibrary"},
					backendEvidence{"internal/cppfrontendtest/value_method_overloads_freestanding_test.go", "TestCPPFrontendValueMethodOverloadsFreestanding"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_test.go", "TestCPPFrontendBoundMethodsDifferential"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_test.go", "TestCPPFrontendBoundMethodsLowering"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_test.go", "TestCPPFrontendBoundMethodsNativeMemory"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_validation_test.go", "TestCPPFrontendBoundMethodsRejections"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_validation_test.go", "TestCPPFrontendBoundMethodsTraps"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_validation_test.go", "TestCPPFrontendBoundMethodsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_composition_test.go", "TestCPPFrontendBoundMethodsBytes"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_composition_test.go", "TestCPPFrontendBoundMethodsEvaluationOrder"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_composition_test.go", "TestCPPFrontendBoundMethodsLibrary"},
					backendEvidence{"internal/cppfrontendtest/bound_methods_composition_test.go", "TestCPPFrontendBoundMethodsFreestanding"})
			}
			if row.ID == "cpp-foreign-functions" {
				row.Scope += " Explicit out-fields/out-fields-status reference fields also accept exact native std::string&. Wrapper-initialized empty owning strings compose with multiple outputs, integer/bool statuses, scalar and fixed-buffer fields, source/native argument ordering, independent result copies and public library clients. String byte lengths and allocation are not bounded by aggregate shape units; C linkage, default/pointer/buffer string outputs and character-owner transfers remain rejected."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/output_strings_test.go", "TestCPPFrontendOutputStringsDifferential"},
					backendEvidence{"internal/cppfrontendtest/output_strings_test.go", "TestCPPFrontendOutputStringsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/output_strings_library_test.go", "TestCPPFrontendOutputStringsLibrary"},
					backendEvidence{"internal/cppfrontendtest/output_strings_validation_test.go", "TestCPPFrontendOutputStringsRejections"},
					backendEvidence{"internal/cppfrontendtest/output_strings_validation_test.go", "TestCPPFrontendOutputStringsSignatures"})
				row.Scope += " Exact C++ bool mutable/output storage and native bool statuses compose with all seven snapshot transports, scalar/buffer outputs and mixed field outputs. Original values, unwritten/partial/full writes, false statuses, 0/4095/4096 capacity boundaries, owning string values, source argument order and independent public library clients are checked without integer coercion or packed bool storage. C linkage remains fixed-width-integer-only for these storage/status contracts."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/boolean_values_test.go", "TestCPPFrontendBooleanValues"},
					backendEvidence{"internal/cppfrontendtest/boolean_owning_test.go", "TestCPPFrontendBooleanOwningAndOrder"},
					backendEvidence{"internal/cppfrontendtest/boolean_owning_test.go", "TestCPPFrontendBooleanCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/boolean_library_test.go", "TestCPPFrontendBooleanLibrary"},
					backendEvidence{"internal/cppfrontendtest/boolean_validation_test.go", "TestCPPFrontendBooleanRejections"},
					backendEvidence{"internal/cppfrontendtest/boolean_validation_test.go", "TestCPPFrontendBooleanSignatures"})
				row.Scope += " All seven mutable snapshot adapters have explicit -status forms returning a structural {status, value} record. Exact native integer and C++ bool status types, untouched/partial/full writes regardless of code sign or truth value, owning string/bool/nested span values, 0/4095 aggregate capacities, independent copies, source-order evaluation and expanded argument permutations are checked through generated applications and separately compiled public clients. C linkage remains restricted to integer scalar/pointer buffers; status records are wrapper values, not a native struct ABI."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/inout_status_test.go", "TestCPPFrontendInOutStatusDifferential"},
					backendEvidence{"internal/cppfrontendtest/inout_status_test.go", "TestCPPFrontendInOutStatusIndependentCodes"},
					backendEvidence{"internal/cppfrontendtest/inout_status_test.go", "TestCPPFrontendInOutStatusOwningAndOrder"},
					backendEvidence{"internal/cppfrontendtest/inout_status_test.go", "TestCPPFrontendInOutStatusCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/inout_status_validation_test.go", "TestCPPFrontendInOutStatusRejections"},
					backendEvidence{"internal/cppfrontendtest/inout_status_validation_test.go", "TestCPPFrontendInOutStatusSignatures"},
					backendEvidence{"internal/cppfrontendtest/inout_status_validation_test.go", "TestCPPFrontendInOutStatusLibrary"})
				row.Scope += " Explicit inout-span/inout-span-fixed results lend a wrapper-local owning fixed-array snapshot as a mutable C++ span, then return its updated value. Dynamic/fixed extents, empty arrays, all integer widths, bool and nested owning-string arrays compose with exact noexcept/void signatures, partial updates, native argument permutations and separately compiled public library clients. Caller arrays and other borrowed argument snapshots remain independent under trusted noescape contracts; spans never become escaping source values."
				row.Implementation = append(row.Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/inout_span_test.go", "TestCPPFrontendInOutSpansDifferential"},
					backendEvidence{"internal/cppfrontendtest/inout_span_test.go", "TestCPPFrontendInOutSpansStrings"},
					backendEvidence{"internal/cppfrontendtest/inout_span_test.go", "TestCPPFrontendInOutSpansEvaluationOrder"},
					backendEvidence{"internal/cppfrontendtest/inout_span_test.go", "TestCPPFrontendInOutSpansCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/inout_span_validation_test.go", "TestCPPFrontendInOutSpansRejections"},
					backendEvidence{"internal/cppfrontendtest/inout_span_validation_test.go", "TestCPPFrontendInOutSpansSignatures"},
					backendEvidence{"internal/cppfrontendtest/inout_span_validation_test.go", "TestCPPFrontendInOutSpansLibrary"})
				row.Scope += " Explicit inout-value/inout-buffer/inout-buffer-uncounted and C++ inout-ref/inout-array-ref contracts adapt native void functions that synchronously mutate a scalar or flat fixed-integer array. The wrapper returns an updated copy of its first value argument; original source values and unwritten array elements remain intact. Exact mutable pointer/reference, array-extent and capacity typing, C/C++ templates, native argument permutation, zero/4096 extents and trusted noescape compose without source pointer syntax or manual release."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/inout_test.go", "TestCPPFrontendInOutDifferential"},
					backendEvidence{"internal/cppfrontendtest/inout_test.go", "TestCPPFrontendInOutCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/inout_test.go", "TestCPPFrontendInOutLibrary"},
					backendEvidence{"internal/cppfrontendtest/inout_test.go", "TestCPPFrontendInOutRejections"},
					backendEvidence{"internal/cppfrontendtest/inout_signatures_test.go", "TestCPPFrontendInOutSignatures"})
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/inout_variant_signatures_test.go", "TestCPPFrontendInOutVariantSignatures"})
				row.Scope += " C++ mutable references also accept owning strings and flat fixed arrays of owning strings. The wrapper returns an independent value, preserving embedded NUL bytes and untouched elements; C storage/status contracts remain integer-only and pointer-shaped modes do not accept strings. String copies can allocate and native noescape/nonthrowing behavior remains a trusted contract."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/inout_string_test.go", "TestCPPFrontendInOutStringsDifferential"},
					backendEvidence{"internal/cppfrontendtest/inout_string_test.go", "TestCPPFrontendInOutStringsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/inout_string_test.go", "TestCPPFrontendInOutStringsRejections"},
					backendEvidence{"internal/cppfrontendtest/inout_string_signatures_test.go", "TestCPPFrontendInOutStringSignatures"})
				row.Scope += " Explicit optional flat fixed-integer arrays pass a nullable const T* alone or with an adjacent element count. Present empty arrays receive a call-scoped nonnull sentinel; absence passes null and a zero count. Input snapshots, immediate pointer-result copies, source evaluation order and native argument permutation compose under trusted noescape, nonthrowing and extent contracts. Optional arrays allow 0..4095 elements within the 4096-unit source aggregate budget."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/optional_array_input_test.go", "TestCPPFrontendOptionalArrayInputDifferential"},
					backendEvidence{"internal/cppfrontendtest/optional_array_input_test.go", "TestCPPFrontendOptionalArrayInputCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/optional_array_input_test.go", "TestCPPFrontendOptionalArrayInputLibrary"},
					backendEvidence{"internal/cppfrontendtest/optional_array_input_test.go", "TestCPPFrontendOptionalArrayInputRejections"},
					backendEvidence{"internal/cppfrontendtest/optional_array_input_signatures_test.go", "TestCPPFrontendOptionalArrayInputSignatures"})
				row.Scope += " Explicit scalar, optional-scalar and uncounted fixed-array pointer inputs borrow wrapper-local fixed-integer snapshots as one const T* argument. Optional absence and zero array extent pass null; native read extents and noescape remain reviewed contracts. Exact native typing, C/C++ templates, immediate copies of returned input pointers and reordered output parameters compose without exposing raw pointers or requiring user release."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/pointer_input_test.go", "TestCPPFrontendPointerInputDifferential"},
					backendEvidence{"internal/cppfrontendtest/pointer_input_test.go", "TestCPPFrontendPointerInputCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/pointer_input_test.go", "TestCPPFrontendPointerInputLibrary"},
					backendEvidence{"internal/cppfrontendtest/pointer_input_test.go", "TestCPPFrontendPointerInputRejections"},
					backendEvidence{"internal/cppfrontendtest/pointer_input_signatures_test.go", "TestCPPFrontendPointerInputSignatures"})
				row.Scope += " Scalar pointer-copy modes materialize fixed-width integers with required null guards. Explicit optional scalar/array pointer-copy modes instead preserve null as {present:false,value:zero}, distinguish present zero/empty values and copy nonnull storage without ownership transfer. Optional arrays share a 4096-unit aggregate budget with the presence flag (0..4095 elements)."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/optional_pointer_test.go", "TestCPPFrontendOptionalPointerDifferential"},
					backendEvidence{"internal/cppfrontendtest/optional_pointer_test.go", "TestCPPFrontendOptionalPointerCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/optional_pointer_test.go", "TestCPPFrontendOptionalPointerLibrary"},
					backendEvidence{"internal/cppfrontendtest/optional_pointer_signatures_test.go", "TestCPPFrontendOptionalPointerSignatures"},
					backendEvidence{"internal/cppfrontendtest/optional_pointer_trap_test.go", "TestCPPFrontendOptionalPointerNullTraps"})
				row.Scope += " Explicit array-pointer-copy/array-const-pointer-copy results copy borrowed C/C++ integer storage into fixed arrays of 0..4096 elements under an until-copy lifetime and reviewed extent contract. Nonempty null results trap before reads, even for pure native calls; empty results retain the call without pointer access. Copies are independent of native storage and borrowed input snapshots."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/pointer_result_test.go", "TestCPPFrontendPointerResultDifferential"},
					backendEvidence{"internal/cppfrontendtest/pointer_result_test.go", "TestCPPFrontendPointerResultCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/pointer_result_test.go", "TestCPPFrontendPointerResultLibrary"},
					backendEvidence{"internal/cppfrontendtest/pointer_result_signatures_test.go", "TestCPPFrontendPointerResultSignatures"},
					backendEvidence{"internal/cppfrontendtest/pointer_result_trap_test.go", "TestCPPFrontendPointerResultNullTraps"})
				row.Scope += " Optional nativeArgumentOrder permutes all expanded input/output arguments, supporting output-first, interleaved and count-before-pointer C/C++ APIs without changing source evaluation order. Complete-permutation validation, exact native type selection and alias isolation remain enforced."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/argument_order_test.go", "TestCPPFrontendArgumentOrderDifferential"},
					backendEvidence{"internal/cppfrontendtest/argument_order_test.go", "TestCPPFrontendArgumentOrderCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/argument_order_test.go", "TestCPPFrontendArgumentOrderLibrary"},
					backendEvidence{"internal/cppfrontendtest/argument_order_signatures_test.go", "TestCPPFrontendArgumentOrderSignatures"})
				row.Scope += " Explicit per-field outputPassing modes combine scalar pointers, C++ mutable scalar references and multiple flat fixed-integer buffers in one initialized result record. Each buffer supplies its own pointer/capacity pair; zero extents and a combined 4096-unit source shape budget including status are checked. Modes survive serialization and alias isolation; references are rejected for C linkage."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/out_mixed_test.go", "TestCPPFrontendOutMixedDifferential"},
					backendEvidence{"internal/cppfrontendtest/out_mixed_test.go", "TestCPPFrontendOutMixedCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/out_mixed_test.go", "TestCPPFrontendOutMixedLibrary"},
					backendEvidence{"internal/cppfrontendtest/out_mixed_signatures_test.go", "TestCPPFrontendOutMixedSignatures"})
				row.Scope += " Explicit out-fields/out-fields-status contracts map 1..64 separately borrowed scalar output pointers to initialized source records, optionally preserving an integer status. Mandatory outputFields lists select native parameter order independently of canonical record order; differing integer widths, partial writes, copies, discarded calls and alias isolation are supported without importing native struct layouts."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/out_fields_test.go", "TestCPPFrontendOutFieldsDifferential"},
					backendEvidence{"internal/cppfrontendtest/out_fields_test.go", "TestCPPFrontendOutFieldsCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/out_fields_test.go", "TestCPPFrontendOutFieldsLibrary"},
					backendEvidence{"internal/cppfrontendtest/out_fields_signatures_test.go", "TestCPPFrontendOutFieldsSignatures"})
				row.Scope += " Explicit out-value-status/out-buffer-status modes preserve exact fixed-width native integer statuses and initialized scalar/flat-array outputs in source wrapper records, without interpreting success or importing a native record ABI. Status-bearing buffers allow 0..4095 elements within the existing aggregate budget; partial/unwritten output, copies and observable call order are preserved."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/out_status_test.go", "TestCPPFrontendOutStatusDifferential"},
					backendEvidence{"internal/cppfrontendtest/out_status_test.go", "TestCPPFrontendOutStatusCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/out_status_test.go", "TestCPPFrontendOutStatusLibrary"},
					backendEvidence{"internal/cppfrontendtest/out_status_signatures_test.go", "TestCPPFrontendOutStatusSignatures"})
				row.Scope += " Explicit out-value/out-buffer contracts adapt trailing native output pointers or pointer/capacity pairs into zero-initialized fixed-width integer or flat fixed-array results. C and C++ template paths support 0..4096 output elements, exact void native signatures and mandatory nonthrowing/noescape contracts without user allocation or release."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/out_result_test.go", "TestCPPFrontendOutResultDifferential"},
					backendEvidence{"internal/cppfrontendtest/out_result_test.go", "TestCPPFrontendOutResultCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/out_result_signatures_test.go", "TestCPPFrontendOutResultSignatures"})
				row.Scope += " Explicit C linkage includes compatible headers under extern C and accepts exact non-noexcept C signatures under mandatory trusted nonthrowing/noescape contracts. Fixed-width scalar/void, counted byte strings, checked C strings and read-only integer buffers interoperate with separately compiled C11 implementations and C++ templates in one source program."
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/c_import_test.go", "TestCPPFrontendCImportDifferential"},
					backendEvidence{"internal/cppfrontendtest/c_import_test.go", "TestCPPFrontendCImportCompilerMemory"},
					backendEvidence{"internal/cppfrontendtest/c_import_signatures_test.go", "TestCPPFrontendCImportSignatures"})
			}
			if row.ID == "closures-function-values" {
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/bound_captures_test.go", "TestCPPFrontendBoundCapturesDifferential"},
					backendEvidence{"internal/cppfrontendtest/bound_captures_test.go", "TestCPPFrontendBoundCaptureRejections"},
					backendEvidence{"internal/cppfrontendtest/optional_calls_test.go", "TestCPPFrontendOptionalCallsDifferential"},
					backendEvidence{"internal/cppfrontendtest/optional_calls_test.go", "TestCPPFrontendOptionalCallRejections"},
					backendEvidence{"internal/cppfrontendtest/immediate_captures_test.go", "TestCPPFrontendImmediateCapturesDifferential"},
					backendEvidence{"internal/cppfrontendtest/immediate_captures_test.go", "TestCPPFrontendImmediateCaptureRejections"},
					backendEvidence{"internal/cppfrontendtest/function_coalesce_test.go", "TestCPPFrontendFunctionCoalesceDifferential"},
					backendEvidence{"internal/cppfrontendtest/function_coalesce_test.go", "TestCPPFrontendFunctionCoalesceRejections"},
					backendEvidence{"internal/cppfrontendtest/local_arrow_blocks_test.go", "TestCPPFrontendLocalArrowBlocksDifferential"},
					backendEvidence{"internal/cppfrontendtest/local_arrow_blocks_test.go", "TestCPPFrontendLocalArrowBlockRejections"},
					backendEvidence{"internal/cppfrontendtest/local_arrows_test.go", "TestCPPFrontendLocalArrowsDifferential"},
					backendEvidence{"internal/cppfrontendtest/local_arrows_test.go", "TestCPPFrontendLocalArrowRejections"},
					backendEvidence{"internal/cppfrontendtest/function_aliases_test.go", "TestCPPFrontendFunctionAliasesDifferential"},
					backendEvidence{"internal/cppfrontendtest/nullable_functions_test.go", "TestCPPFrontendNullableFunctionsDifferential"},
					backendEvidence{"internal/cppfrontendtest/function_values_test.go", "TestCPPFrontendFunctionArrayCallbacks"},
					backendEvidence{"internal/cppfrontendtest/function_values_test.go", "TestCPPFrontendFunctionValueRejections"},
					backendEvidence{"internal/cppfrontendtest/function_values_test.go", "TestCPPFrontendFunctionTypeLimits"},
					backendEvidence{"internal/cppfrontendtest/callable_expressions_test.go", "TestCPPFrontendCallableExpressionsDifferential"},
					backendEvidence{"internal/cppfrontendtest/callable_expressions_test.go", "TestCPPFrontendCallableArrayComposition"},
					backendEvidence{"internal/cppfrontendtest/callable_expressions_test.go", "TestCPPFrontendCallableExpressionRejections"})
			}
			if row.ID == "arrays" || row.ID == "local-bindings" {
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/destructuring_test.go", "TestCPPFrontendDestructuringDifferential"},
					backendEvidence{"internal/cppfrontendtest/destructuring_test.go", "TestCPPFrontendDestructuringScopeAndCopies"},
					backendEvidence{"internal/cppfrontendtest/destructuring_test.go", "TestCPPFrontendDestructuringSingleEvaluation"})
			}
			if row.ID == "range-loops" {
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/indexed_range_test.go", "TestCPPFrontendIndexedRangeDifferential"},
					backendEvidence{"internal/cppfrontendtest/indexed_range_test.go", "TestCPPFrontendIndexedRangeControl"},
					backendEvidence{"internal/cppfrontendtest/indexed_range_test.go", "TestCPPFrontendIndexedRangeRejections"})
			}
			if row.ID == "arrays" || row.ID == "named-types" {
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/array_aliases_test.go", "TestCPPFrontendArrayAliasesDifferential"},
					backendEvidence{"internal/cppfrontendtest/array_aliases_test.go", "TestCPPFrontendArrayAliasResolution"},
					backendEvidence{"internal/cppfrontendtest/array_aliases_test.go", "TestCPPFrontendArrayAliasRejections"})
			}
			if row.ID == "arrays" {
				row.Evidence = append(row.Evidence,
					backendEvidence{"internal/cppfrontendtest/array_logical_test.go", "TestCPPFrontendArrayLogicalDifferential"},
					backendEvidence{"internal/cppfrontendtest/array_logical_test.go", "TestCPPFrontendArrayLogicalSingleEvaluation"},
					backendEvidence{"internal/cppfrontendtest/array_equality_test.go", "TestCPPFrontendArrayEqualityDifferential"},
					backendEvidence{"internal/cppfrontendtest/array_equality_test.go", "TestCPPFrontendArrayEqualityWidths"},
					backendEvidence{"internal/cppfrontendtest/array_updates_test.go", "TestCPPFrontendArrayUpdatesDifferential"},
					backendEvidence{"internal/cppfrontendtest/array_updates_test.go", "TestCPPFrontendArrayUpdateWidths"},
					backendEvidence{"internal/cppfrontendtest/nested_arrays_test.go", "TestCPPFrontendNestedArraysDifferential"},
					backendEvidence{"internal/cppfrontendtest/nested_arrays_test.go", "TestCPPFrontendNestedArrayWidths"},
					backendEvidence{"internal/cppfrontendtest/nested_arrays_test.go", "TestCPPFrontendNestedArrayShapeLimits"})
			}
		}
		if row.ID == "aggregates" {
			row.Scope += " Native C++ exports accept and return public records and nested record arrays with readable field names, structural type aliases and field-wise owning adapters. Standard callback fields are supported, but record-bearing callback signatures, C ABI records and resource owners remain excluded."
			row.Implementation = append(row.Implementation, "frontend/cpp/library_exports.cpp")
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/library_records_test.go", "TestCPPFrontendLibraryRecordsDifferential"},
				backendEvidence{"internal/cppfrontendtest/library_records_names_test.go", "TestCPPFrontendLibraryRecordsNameLookup"},
				backendEvidence{"internal/cppfrontendtest/library_records_validation_test.go", "TestCPPFrontendLibraryRecordsRejections"},
				backendEvidence{"internal/cppfrontendtest/library_records_validation_test.go", "TestCPPFrontendLibraryRecordsCompilerMemory"})
			row.Scope += " Quoted identifier keys normalize across literals, inline types, aliases and renamed destructuring, including escaped duplicate detection and spread/rest composition."
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/record_quoted_test.go", "TestCPPFrontendRecordQuotedDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_quoted_test.go", "TestCPPFrontendRecordQuotedRejections"})
			row.Scope += " String-literal bracket keys provide static record reads, nested writes, compound updates and callable-field access without dynamic property lookup."
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/record_keys_test.go", "TestCPPFrontendRecordKeysDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_keys_test.go", "TestCPPFrontendRecordKeysRejections"},
				backendEvidence{"internal/cppfrontendtest/record_keys_test.go", "TestCPPFrontendRecordKeysSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/record_keys_test.go", "TestCPPFrontendRecordKeysTraps"})
			row.Scope += " Record literal spreads merge value snapshots in source order with statically typed last-field-wins overrides, independent nested copies and checked field/storage limits."
			row.Implementation = append(row.Implementation, "frontend/cpp/record_spread.cpp")
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/record_spread_test.go", "TestCPPFrontendRecordSpreadDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_spread_test.go", "TestCPPFrontendRecordSpreadRejections"},
				backendEvidence{"internal/cppfrontendtest/record_spread_test.go", "TestCPPFrontendRecordSpreadEvaluation"},
				backendEvidence{"internal/cppfrontendtest/record_spread_test.go", "TestCPPFrontendRecordSpreadTraps"},
				backendEvidence{"internal/cppfrontendtest/record_spread_test.go", "TestCPPFrontendRecordSpreadLimits"})
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/record_destructure_test.go", "TestCPPFrontendRecordDestructureDifferential"})
			row.Implementation = append(row.Implementation, "frontend/cpp/value_writes.cpp")
			row.Implementation = append(row.Implementation, "frontend/cpp/value_logical_lower.cpp")
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/record_values_test.go", "TestCPPFrontendRecordValuesDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_values_test.go", "TestCPPFrontendRecordValueRejections"},
				backendEvidence{"internal/cppfrontendtest/record_values_test.go", "TestCPPFrontendInlineRecordLimits"},
				backendEvidence{"internal/cppfrontendtest/record_values_test.go", "TestCPPFrontendRecordValueTraps"},
				backendEvidence{"internal/cppfrontendtest/record_logical_test.go", "TestCPPFrontendRecordLogicalDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_logical_test.go", "TestCPPFrontendRecordLogicalSelectors"},
				backendEvidence{"internal/cppfrontendtest/record_logical_test.go", "TestCPPFrontendRecordLogicalRejections"},
				backendEvidence{"internal/cppfrontendtest/record_logical_test.go", "TestCPPFrontendRecordLogicalTraps"},
				backendEvidence{"internal/cppfrontendtest/record_writes_test.go", "TestCPPFrontendRecordWritesDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_writes_test.go", "TestCPPFrontendRecordWriteWidths"},
				backendEvidence{"internal/cppfrontendtest/record_writes_test.go", "TestCPPFrontendRecordWriteSelectors"},
				backendEvidence{"internal/cppfrontendtest/record_writes_test.go", "TestCPPFrontendRecordWriteRejections"},
				backendEvidence{"internal/cppfrontendtest/records_test.go", "TestCPPFrontendRecordRejections"},
				backendEvidence{"internal/cppfrontendtest/records_test.go", "TestCPPFrontendRecordLimits"},
				backendEvidence{"internal/cppfrontendtest/records_test.go", "TestCPPFrontendRecordTraps"})
		}
		if row.ID == "local-bindings" || row.ID == "direct-functions" || row.ID == "named-types" || row.ID == "returns" {
			row.Scope += " Complete source statements and declarations allow omitted semicolons at newline, closing-brace or EOF boundaries. Calls and expressions continue across lines; return/break/continue have restricted newline boundaries. Record members accept newline separators; for and conditional header separators remain explicit."
			row.Implementation = append(row.Implementation, "frontend/cpp/terminators.hpp", "frontend/cpp/lexer.cpp")
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/terminators_test.go", "TestCPPFrontendOptionalTerminatorsForms"},
				backendEvidence{"internal/cppfrontendtest/terminators_test.go", "TestCPPFrontendOptionalTerminatorsDifferential"},
				backendEvidence{"internal/cppfrontendtest/terminators_test.go", "TestCPPFrontendOptionalTerminatorsRejections"},
				backendEvidence{"internal/cppfrontendtest/terminators_test.go", "TestCPPFrontendOptionalTerminatorsNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/terminators_test.go", "TestCPPFrontendOptionalTerminatorsCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/terminators_test.go", "TestCPPFrontendOptionalTerminatorsLibrary"},
				backendEvidence{"internal/cppfrontendtest/terminators_composition_test.go", "TestCPPFrontendOptionalTerminatorsBytes"},
				backendEvidence{"internal/cppfrontendtest/terminators_composition_test.go", "TestCPPFrontendOptionalTerminatorsNativeImports"})
		}
		switch row.ID {
		case "local-bindings":
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/record_destructure_test.go", "TestCPPFrontendRecordDestructureDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_destructure_test.go", "TestCPPFrontendRecordDestructureRejections"},
				backendEvidence{"internal/cppfrontendtest/record_destructure_test.go", "TestCPPFrontendRecordDestructureSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/record_destructure_test.go", "TestCPPFrontendRecordDestructureTraps"})
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/records_test.go", "TestCPPFrontendRecordsDifferential"})
		case "arrays", "named-types", "direct-functions", "returns", "blocks-conditionals", "closures-function-values":
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/records_test.go", "TestCPPFrontendRecordsDifferential"})
		}
		rows[i] = row
		if row.ID == "loop-jumps" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/labeled_loops_test.go", "TestCPPFrontendLabeledLoopsFreestanding"},
				backendEvidence{"internal/cppfrontendtest/labeled_loops_memory_test.go", "TestCPPFrontendLabeledLoopsEvaluationAndMemory"},
				backendEvidence{"internal/cppfrontendtest/labeled_loops_memory_test.go", "TestCPPFrontendLabeledLoopsCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/labeled_loops_validation_test.go", "TestCPPFrontendLabeledLoopRejections"},
				backendEvidence{"internal/cppfrontendtest/labeled_loops_validation_test.go", "TestCPPFrontendLabeledLoopScopeAndLimits"},
				backendEvidence{"internal/cppfrontendtest/switch_test.go", "TestCPPFrontendSwitchDifferential"})
		}
		if row.ID == "strings" {
			rows[i].Scope += " Typed backtick templates support multiline/escaped byte text, nested interpolation of strings/integers/booleans, ordinary expression composition and left-to-right exactly-once evaluation. Lowering reuses hosted KIR operations with balanced concatenations; native call counts and full-byte Go comparisons verify behavior."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/template_literals.cpp", "frontend/cpp/lexer.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/template_literals_test.go", "TestCPPFrontendTemplateLiteralsDifferential"},
				backendEvidence{"internal/cppfrontendtest/template_literals_test.go", "TestCPPFrontendTemplateLiteralEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/template_literal_validation_test.go", "TestCPPFrontendTemplateLiteralRejections"},
				backendEvidence{"internal/cppfrontendtest/template_literal_validation_test.go", "TestCPPFrontendTemplateLiteralLimits"},
				backendEvidence{"internal/cppfrontendtest/template_literal_validation_test.go", "TestCPPFrontendTemplateLiteralCompilerMemory"})
		}
		if row.ID == "constants" || row.ID == "global-initialization" || row.ID == "cpp-native-intrinsics" {
			rows[i].Scope += " Sixteen existing integer builtins also fold in module constants: min/max, bit counts/shapes/rotations/reversal and saturating arithmetic, with runtime-equivalent widths, lazy enclosing branches and compile-time bitCeil overflow rejection. Results compose with named array extents, defaults, static assertions and native library output; user-defined calls remain unsupported."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_intrinsics.cpp", "frontend/cpp/constant_integer.hpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_intrinsics_test.go", "TestCPPFrontendConstantIntrinsicsDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_intrinsics_test.go", "TestCPPFrontendConstantIntrinsicRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_intrinsics_test.go", "TestCPPFrontendConstantIntrinsicExtents"},
				backendEvidence{"internal/cppfrontendtest/constant_intrinsics_test.go", "TestCPPFrontendConstantIntrinsicLibrary"},
				backendEvidence{"internal/cppfrontendtest/constant_intrinsics_test.go", "TestCPPFrontendConstantIntrinsicsCompilerMemory"})
		}
		if row.ID == "constants" || row.ID == "global-initialization" || row.ID == "strings" {
			rows[i].Scope += " Byte-string module constants fold concatenation, integer/boolean template interpolation, byte length/index/slice, search, comparisons, literal replacement and base-2-through-36 integer formatting with a 65536-byte intermediate/result cap. Forward references, lazy evaluation, defaults, captures and native library results compose; scalar-only uses can disappear into freestanding constants without a live string runtime."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_strings.cpp", "frontend/cpp/constant_evaluation.cpp", "frontend/cpp/module_constants.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_strings_test.go", "TestCPPFrontendConstantStringsDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_strings_composition_test.go", "TestCPPFrontendConstantStringsComposition"},
				backendEvidence{"internal/cppfrontendtest/constant_strings_composition_test.go", "TestCPPFrontendConstantStringsFreestanding"},
				backendEvidence{"internal/cppfrontendtest/constant_strings_composition_test.go", "TestCPPFrontendConstantStringsLibrary"},
				backendEvidence{"internal/cppfrontendtest/constant_strings_validation_test.go", "TestCPPFrontendConstantStringsRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_strings_validation_test.go", "TestCPPFrontendConstantStringsCapacity"},
				backendEvidence{"internal/cppfrontendtest/constant_strings_validation_test.go", "TestCPPFrontendConstantStringsCompilerMemory"})
		}
		if row.ID == "arrays" || row.ID == "aggregates" || row.ID == "constants" || row.ID == "global-initialization" {
			rows[i].Scope += " Comparable fixed-array/record module constants support nesting, forward aliases/references, field/index projection, structural equality, spread, concat/repeat/slice/flat/reversed/withElement/default sort and value search. Folded values compose with copies, defaults, captures, native record APIs and freestanding tables. Declared constant array shapes accept literal or jointly resolved named extents; intermediate aggregate expansion is capped at 65536 value nodes and 65536 total copied string bytes."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_aggregates.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/module_constants.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_aggregates_test.go", "TestCPPFrontendConstantAggregatesDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_composition_test.go", "TestCPPFrontendConstantAggregatesComposition"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_composition_test.go", "TestCPPFrontendConstantAggregatesFreestanding"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_composition_test.go", "TestCPPFrontendConstantAggregatesLibrary"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_validation_test.go", "TestCPPFrontendConstantAggregatesRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_validation_test.go", "TestCPPFrontendConstantAggregatesLimits"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_validation_test.go", "TestCPPFrontendConstantAggregatesNodeBudget"},
				backendEvidence{"internal/cppfrontendtest/constant_aggregate_validation_test.go", "TestCPPFrontendConstantAggregatesCompilerMemory"})
		}
		if row.ID == "arrays" || row.ID == "strings" || row.ID == "constants" || row.ID == "global-initialization" || row.ID == "cpp-low-level-memory" {
			rows[i].Scope += " Six byte-conversion operations fold string/fixed-byte-array and explicit LE/BE integer conversions before KIR emission, including pure builder bounds, aliases and forward dependencies. Exact lengths, all byte values and fixed-width signed bit patterns are preserved; native-layout bitCast remains runtime-only."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_bytes.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_bytes_test.go", "TestCPPFrontendConstantByteOrderDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_bytes_test.go", "TestCPPFrontendConstantStringBytesDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_bytes_composition_test.go", "TestCPPFrontendConstantBytesFreestanding"},
				backendEvidence{"internal/cppfrontendtest/constant_bytes_composition_test.go", "TestCPPFrontendConstantBytesCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/constant_bytes_validation_test.go", "TestCPPFrontendConstantBytesRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_bytes_validation_test.go", "TestCPPFrontendConstantBytesCapacity"})
		}
		if row.ID == "arrays" || row.ID == "named-types" || row.ID == "constants" || row.ID == "global-initialization" {
			rows[i].Scope += " Checked add/subtract/multiply and integer parsing fold into typed result records with runtime-equivalent overflow/success flags and values; projections compose with constants, named extents, pure builder bounds and freestanding configuration."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_checked.cpp", "frontend/cpp/constant_strings.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/checked_constants_test.go", "TestCPPFrontendCheckedConstantsDifferential"},
				backendEvidence{"internal/cppfrontendtest/parsed_constants_test.go", "TestCPPFrontendParsedConstantsDifferential"},
				backendEvidence{"internal/cppfrontendtest/result_constants_composition_test.go", "TestCPPFrontendResultConstantsFreestanding"},
				backendEvidence{"internal/cppfrontendtest/result_constants_composition_test.go", "TestCPPFrontendResultConstantsRejections"},
				backendEvidence{"internal/cppfrontendtest/result_constants_composition_test.go", "TestCPPFrontendResultConstantsCompilerMemory"})
			rows[i].Scope += " Fixed-array repeat/slice bounds and flat depth accept named integer constants and pure typed constant expressions, normalized to canonical i64 bounds; runtime dependencies are rejected even in dormant branches, while source/value evaluation remains exactly once including empty results."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_bounds.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsWidths"},
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsFreestanding"},
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsTraps"},
				backendEvidence{"internal/cppfrontendtest/constant_bounds_test.go", "TestCPPFrontendConstantBoundsCompilerMemory"})
			if row.ID == "arrays" {
				rows[i].Scope += " The bounded freestanding profile admits repeat/slice/flat while checking source and intermediate caps; generated builders assign all output elements without redundant scalar zero-initialization."
			}
			rows[i].Scope += " A shared iterative type/value resolver supports named extents in module constant declarations, forward alias conversions and alternating aggregate/scalar/type dependencies without guessed placeholders; unused and lazy-branch cycles are rejected."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/module_resolution.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/parser.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/module_resolution_test.go", "TestCPPFrontendModuleResolutionDifferential"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_test.go", "TestCPPFrontendModuleResolutionFreestanding"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_test.go", "TestCPPFrontendModuleResolutionDeclarationOrder"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_test.go", "TestCPPFrontendModuleResolutionAlternatingChain"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_library_test.go", "TestCPPFrontendModuleResolutionLibrary"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_library_test.go", "TestCPPFrontendModuleResolutionTargetWidths"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_validation_test.go", "TestCPPFrontendModuleResolutionRejections"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_validation_test.go", "TestCPPFrontendModuleResolutionBoundaries"},
				backendEvidence{"internal/cppfrontendtest/module_resolution_validation_test.go", "TestCPPFrontendModuleResolutionCompilerMemory"})
			rows[i].Scope += " Integer module constants also determine fixed-array extents in aliases, nested types, signatures and native library headers, with forward dependencies and existing shape limits; stringToBytes accepts the same named lengths."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_extents.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_extents_test.go", "TestCPPFrontendConstantExtentsDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_extents_test.go", "TestCPPFrontendConstantExtentResolution"},
				backendEvidence{"internal/cppfrontendtest/constant_extents_test.go", "TestCPPFrontendConstantExtentRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_extents_test.go", "TestCPPFrontendConstantExtentsLibrary"},
				backendEvidence{"internal/cppfrontendtest/constant_extents_test.go", "TestCPPFrontendConstantExtentsCompilerMemory"})
			rows[i].Scope += " Pure typed expressions also determine type extents and stringToBytes lengths directly: arithmetic, integer intrinsics, checked-result fields and string/aggregate projections share existing parsing, type checking and folding. Forward type/value dependencies, lazy evaluation, canonical literal KIR shapes and independent owned-value copies are preserved; recursive type-expression parsing is bounded."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_extents.hpp", "frontend/cpp/check.cpp", "frontend/cpp/constant_bounds.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsDifferential"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsStrings"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsNativeImports"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsLibrary"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsForms"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsDeclarationOrder"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsAliasConversions"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_test.go", "TestCPPFrontendExtentExpressionsCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_validation_test.go", "TestCPPFrontendExtentExpressionsRejections"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_validation_test.go", "TestCPPFrontendExtentExpressionsBuiltinShadowing"},
				backendEvidence{"internal/cppfrontendtest/extent_expressions_validation_test.go", "TestCPPFrontendExtentExpressionsLimits"})
		}
		if row.ID == "global-initialization" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/global_constants_test.go", "TestCPPFrontendGlobalConstantsLibrary"},
				backendEvidence{"internal/cppfrontendtest/global_constants_test.go", "TestCPPFrontendGlobalConstantsRejections"})
		}
		if row.ID == "global-initialization" || row.ID == "constants" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/module_constants.cpp", "frontend/cpp/constant_evaluation.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constant_expressions_test.go", "TestCPPFrontendConstantExpressionsDifferential"},
				backendEvidence{"internal/cppfrontendtest/constant_expressions_test.go", "TestCPPFrontendConstantExpressionRejections"},
				backendEvidence{"internal/cppfrontendtest/constant_expressions_test.go", "TestCPPFrontendConstantDependencyChain"},
				backendEvidence{"internal/cppfrontendtest/constant_expressions_test.go", "TestCPPFrontendConstantExpressionsCompilerMemory"})
		}
		if row.ID == "cpp-freestanding" {
			rows[i].Scope += " Scope-bound immutable value callables and nested bound-method composition lower to direct calls with explicit bounded value environments, without runtime callable storage; their default adapters and lifted functions remain visible to source call-depth checking."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/capture_environments.cpp", "frontend/cpp/capture_lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/nested_callables_composition_test.go", "TestCPPFrontendNestedCallablesFreestanding"})
			rows[i].Scope += " Nested fixed-array element assignments and compound updates check every index expression against the freestanding profile."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/constant_extents_test.go", "TestCPPFrontendConstantExtentsDifferential"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/for_lower.cpp", "internal/sourcecompiler/freestanding.go", "internal/sourcecompiler/freestanding_loops.go", "internal/sourcecompiler/driver.go", "tools/kir-source/main.go", "internal/freestandingaudit/audit.go", "internal/freestandingaudit/stack.go", "tools/kir-audit/main.go")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/freestanding_arrays_test.go", "TestCPPFrontendFreestandingArrays"},
				backendEvidence{"internal/cppfrontendtest/freestanding_arrays_test.go", "TestCPPFrontendFreestandingNestedArrays"},
				backendEvidence{"internal/cppfrontendtest/freestanding_records_test.go", "TestCPPFrontendFreestandingRecords"},
				backendEvidence{"internal/cppfrontendtest/freestanding_mixed_test.go", "TestCPPFrontendFreestandingMixedAggregates"},
				backendEvidence{"internal/cppfrontendtest/freestanding_control_test.go", "TestCPPFrontendFreestandingSwitch"},
				backendEvidence{"internal/cppfrontendtest/freestanding_control_test.go", "TestCPPFrontendFreestandingSelectMinMax"},
				backendEvidence{"internal/cppfrontendtest/freestanding_control_test.go", "TestCPPFrontendFreestandingSelectArray"},
				backendEvidence{"internal/cppfrontendtest/freestanding_bits_test.go", "TestCPPFrontendFreestandingBits"},
				backendEvidence{"internal/cppfrontendtest/freestanding_arithmetic_test.go", "TestCPPFrontendFreestandingArithmetic"},
				backendEvidence{"internal/cppfrontendtest/freestanding_layout_test.go", "TestCPPFrontendFreestandingLayoutAndBytes"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/freestanding_loop_budget_test.go", "TestCPPFrontendFreestandingLoopBudget"},
				backendEvidence{"internal/cppfrontendtest/freestanding_audit_test.go", "TestCPPFrontendFreestandingObjectAudit"})
		}
		if row.ID == "cpp-bounded-work" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/for_lower.cpp", "internal/sourcecompiler/freestanding_calls.go", "internal/sourcecompiler/freestanding_loops.go", "internal/sourcecompiler/driver.go", "tools/kir-source/main.go", "internal/freestandingaudit/stack.go", "tools/kir-audit/main.go")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/freestanding_loop_budget_test.go", "TestCPPFrontendFreestandingLoopBudget"},
				backendEvidence{"internal/cppfrontendtest/freestanding_audit_test.go", "TestCPPFrontendFreestandingObjectAudit"})
		}
		if row.ID == "cpp-foreign-functions" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/main.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/cpp_import_span_result_test.go", "TestCPPFrontendCPPImportSpanResultSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_span_result_trap_test.go", "TestCPPFrontendCPPImportSpanResultTrap"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_reference_result_test.go", "TestCPPFrontendCPPImportReferenceResultSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_view_result_test.go", "TestCPPFrontendCPPImportViewResultSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_string_buffer_test.go", "TestCPPFrontendCPPImportStringBufferSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_buffer_test.go", "TestCPPFrontendCPPImportBufferSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_string_result_test.go", "TestCPPFrontendCPPImportStringResultSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_string_result_test.go", "TestCPPFrontendCPPImportStringParameterSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_template_test.go", "TestCPPFrontendCPPImportTemplateSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_template_test.go", "TestCPPFrontendCPPImportTemplateConstantSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_fixed_span_test.go", "TestCPPFrontendCPPImportFixedSpanSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_c_string_test.go", "TestCPPFrontendCPPImportCStringSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_c_string_test.go", "TestCPPFrontendCPPImportCStringNULTrap"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_array_value_test.go", "TestCPPFrontendCPPImportArrayValueSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_string_template_test.go", "TestCPPFrontendCPPImportStringTemplateSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_array_span_test.go", "TestCPPFrontendCPPImportArraySpanSignature"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_test.go", "TestCPPFrontendCPPImportRejections"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_test.go", "TestCPPFrontendCPPImportLibrary"},
				backendEvidence{"internal/cppfrontendtest/cpp_import_memory_test.go", "TestCPPFrontendCPPImportCompilerMemory"})
		}
		if row.ID == "direct-functions" || row.ID == "closures-function-values" {
			rows[i].Scope += " Ordinary fixed-parameter overloads check arity and rank exact matches, promotions and arithmetic conversions with left-to-right contextual typing. Concrete function type contexts select native pointers in bindings, callback parameters, returned functions, arrays/records and conditional/null-coalescing expressions; direct defaults, recursion, lexical shadowing and void signatures compose without runtime overload dispatch."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/function_overloads.cpp", "frontend/cpp/overload_selection.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/function_overloads_test.go", "TestCPPFrontendFunctionOverloadsDifferential"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_test.go", "TestCPPFrontendFunctionOverloadsLowering"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_test.go", "TestCPPFrontendFunctionOverloadsNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_validation_test.go", "TestCPPFrontendFunctionOverloadsRejections"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_validation_test.go", "TestCPPFrontendFunctionOverloadsTraps"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_validation_test.go", "TestCPPFrontendFunctionOverloadsCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_composition_test.go", "TestCPPFrontendFunctionOverloadsBytes"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_composition_test.go", "TestCPPFrontendFunctionOverloadsEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_composition_test.go", "TestCPPFrontendFunctionOverloadsLibrary"},
				backendEvidence{"internal/cppfrontendtest/function_overloads_composition_test.go", "TestCPPFrontendFunctionOverloadsFreestanding"})
			rows[i].Scope += " Nested initialized bound-callable captures flatten saved environments, preserve known targets and defaults, deduplicate common saved variables and lower direct invocations without runtime callable storage. Each lifted function permits at most 64 captured value parameters; mutable/shared/escaping environments remain unsupported."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/capture_environments.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/nested_callables_test.go", "TestCPPFrontendNestedCallablesDifferential"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_test.go", "TestCPPFrontendNestedCallableEnvironmentDeduplication"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_test.go", "TestCPPFrontendNestedCallablesNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_validation_test.go", "TestCPPFrontendNestedCallablesRejections"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_validation_test.go", "TestCPPFrontendNestedCallableCapacity"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_validation_test.go", "TestCPPFrontendNestedCallablesTraps"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_validation_test.go", "TestCPPFrontendNestedCallablesCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_composition_test.go", "TestCPPFrontendNestedCallablesBytes"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_composition_test.go", "TestCPPFrontendNestedCallablesEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_composition_test.go", "TestCPPFrontendNestedCallablesLibrary"},
				backendEvidence{"internal/cppfrontendtest/nested_callables_composition_test.go", "TestCPPFrontendNestedCallablesFreestanding"})
			rows[i].Scope += " Native library APIs accept and return concrete noexcept function pointers, including callback arrays and higher-order scalar/string/array signatures. Separate-object clients exercise nullable forwarding, returned-function lifetime and owning byte strings; C ABI callbacks and record-bearing callback signatures remain rejected."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/library_exports.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/library_callbacks_test.go", "TestCPPFrontendLibraryCallbacksDifferential"},
				backendEvidence{"internal/cppfrontendtest/library_callbacks_validation_test.go", "TestCPPFrontendLibraryCallbacksRejections"},
				backendEvidence{"internal/cppfrontendtest/library_callbacks_validation_test.go", "TestCPPFrontendLibraryCallbacksNativeContract"},
				backendEvidence{"internal/cppfrontendtest/library_callbacks_validation_test.go", "TestCPPFrontendLibraryCallbacksCompilerMemory"})
			rows[i].Scope += " Default adapters preserve initialized const captures from both default expressions and bodies, including lexical shadowing; captured callables remain nonescaping."
			rows[i].Scope += " Further scope-bound const aliases preserve immutable captured environments and default adapters, with direct calls and synchronous array callbacks; general escaping remains rejected."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/capture_lower.cpp", "frontend/cpp/default_parameters.cpp")
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/bound_methods.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/captured_defaults_test.go", "TestCPPFrontendCapturedDefaultsDifferential"},
				backendEvidence{"internal/cppfrontendtest/captured_defaults_test.go", "TestCPPFrontendCapturedDefaultsRejections"},
				backendEvidence{"internal/cppfrontendtest/captured_defaults_test.go", "TestCPPFrontendCapturedDefaultsTraps"},
				backendEvidence{"internal/cppfrontendtest/bound_methods_test.go", "TestCPPFrontendBoundMethodsDifferential"})
		}
		if row.ID == "direct-functions" {
			rows[i].Scope += " Local arrows support trailing defaults through const bindings, immutable aliases and immediate invocation; runtime function-pointer signatures remain full-arity."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/default_parameters.cpp", "frontend/cpp/local_arrows.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/local_defaults_test.go", "TestCPPFrontendLocalDefaultsDifferential"},
				backendEvidence{"internal/cppfrontendtest/local_defaults_test.go", "TestCPPFrontendLocalDefaultsRejections"},
				backendEvidence{"internal/cppfrontendtest/local_defaults_test.go", "TestCPPFrontendLocalDefaultsTraps"})
		}
		if row.ID == "direct-functions" {
			rows[i].Scope += " Call statements, void arrow expressions and action initializers share builtin/generic-call recognition, retaining evaluation and checks when results are discarded."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/call_expressions.hpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/builtin_statements_test.go", "TestCPPFrontendBuiltinStatementsDifferential"},
				backendEvidence{"internal/cppfrontendtest/builtin_statements_test.go", "TestCPPFrontendBuiltinStatementsRejections"},
				backendEvidence{"internal/cppfrontendtest/builtin_statements_test.go", "TestCPPFrontendBuiltinStatementsTraps"},
				backendEvidence{"internal/cppfrontendtest/builtin_statements_test.go", "TestCPPFrontendBuiltinStatementsSingleEvaluation"})
		}
		if row.ID == "arrays" {
			rows[i].Scope += " Array literal spreads compose fixed-array value segments in source order with contextual literals, independent copies and checked segment/shape limits."
			rows[i].Scope += " Predicate find/findLast return checked {ok,value} element copies; findOr/findLastOr require eager exactly typed fallbacks. Indexed predicates, immutable captures, owning/mixed aggregates and callable elements retain ordered snapshots and short-circuit traversal. Hosted callback operations do not add compile-time callback execution or freestanding support."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_find.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/capture_lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_find_test.go", "TestCPPFrontendArrayFindDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_find_test.go", "TestCPPFrontendArrayFindNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/array_find_test.go", "TestCPPFrontendArrayFindValues"},
				backendEvidence{"internal/cppfrontendtest/array_find_test.go", "TestCPPFrontendArrayFindEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/array_find_test.go", "TestCPPFrontendArrayFindFunctions"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindRejections"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindNormalStops"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindWidths"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindCallContexts"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindLimits"},
				backendEvidence{"internal/cppfrontendtest/array_find_validation_test.go", "TestCPPFrontendArrayFindSingleEvaluation"})
			rows[i].Scope += " Fixed-shape toSpliced inserts/removes/replaces elements with pure constant bounds, exact element checks, eager ordered snapshots, folded constants and bounded freestanding support."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_splice.cpp", "frontend/cpp/constant_aggregates.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_splice_test.go", "TestCPPFrontendArraySpliceDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_splice_test.go", "TestCPPFrontendArraySpliceStrings"},
				backendEvidence{"internal/cppfrontendtest/array_splice_test.go", "TestCPPFrontendArraySpliceEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/array_splice_test.go", "TestCPPFrontendArraySpliceFreestanding"},
				backendEvidence{"internal/cppfrontendtest/array_splice_test.go", "TestCPPFrontendArraySpliceConstants"},
				backendEvidence{"internal/cppfrontendtest/array_splice_test.go", "TestCPPFrontendArraySpliceCallContexts"},
				backendEvidence{"internal/cppfrontendtest/array_splice_validation_test.go", "TestCPPFrontendArraySpliceWidths"},
				backendEvidence{"internal/cppfrontendtest/array_splice_validation_test.go", "TestCPPFrontendArraySpliceRejections"},
				backendEvidence{"internal/cppfrontendtest/array_splice_validation_test.go", "TestCPPFrontendArraySpliceLimits"},
				backendEvidence{"internal/cppfrontendtest/array_splice_validation_test.go", "TestCPPFrontendArraySpliceSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_splice_validation_test.go", "TestCPPFrontendArraySpliceNormalStops"},
				backendEvidence{"internal/cppfrontendtest/array_splice_validation_test.go", "TestCPPFrontendArraySpliceCompilerMemory"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_spread.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_spread_test.go", "TestCPPFrontendArraySpreadDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_spread_test.go", "TestCPPFrontendArraySpreadRejections"},
				backendEvidence{"internal/cppfrontendtest/array_spread_test.go", "TestCPPFrontendArraySpreadSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_spread_test.go", "TestCPPFrontendArraySpreadTraps"},
				backendEvidence{"internal/cppfrontendtest/array_spread_test.go", "TestCPPFrontendArraySpreadLimits"})
			rows[i].Scope += " Value-based includes/indexOf/lastIndexOf support comparable scalar, string, nested-array and record elements with ordered snapshots."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_algorithms.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_value_search_test.go", "TestCPPFrontendArrayValueSearchDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_value_search_test.go", "TestCPPFrontendArrayValueSearchRejections"},
				backendEvidence{"internal/cppfrontendtest/array_value_search_test.go", "TestCPPFrontendArrayValueSearchSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_value_search_test.go", "TestCPPFrontendArrayValueSearchEagerNeedle"})
			rows[i].Scope += " Optional int64 starts use inclusive forward/reverse search, end-relative negatives and overflow-safe clamping, consistently at runtime and in module constants."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_aggregates.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_search_start_test.go", "TestCPPFrontendArraySearchStartDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_test.go", "TestCPPFrontendArraySearchStartValues"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_test.go", "TestCPPFrontendArraySearchStartFreestanding"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_test.go", "TestCPPFrontendArraySearchStartEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_test.go", "TestCPPFrontendArraySearchStartConstants"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_test.go", "TestCPPFrontendArraySearchStartWidths"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_validation_test.go", "TestCPPFrontendArraySearchStartRejections"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_validation_test.go", "TestCPPFrontendArraySearchStartSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_validation_test.go", "TestCPPFrontendArraySearchStartNormalStops"},
				backendEvidence{"internal/cppfrontendtest/array_search_start_validation_test.go", "TestCPPFrontendArraySearchStartCompilerMemory"})
		}
		if row.ID == "range-loops" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/string_range_test.go", "TestCPPFrontendStringRangeDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_range_test.go", "TestCPPFrontendStringRangeRejections"},
				backendEvidence{"internal/cppfrontendtest/string_range_test.go", "TestCPPFrontendStringRangeSingleEvaluation"})
		}
		if row.ID == "strings" {
			rows[i].Scope += " Byte-wise for-of and entries iteration retain owning snapshots; lastIndexOf returns the final literal match, including overlaps and empty needles."
			rows[i].Scope += " Relational operators compare unsigned byte strings lexicographically, including embedded zeroes and prefix ordering."
			rows[i].Scope += " String switches preserve one-time subject snapshots, lazy runtime cases, default selection, fallthrough and loop control."
			rows[i].Scope += " Base-2-through-36 formatInteger and checked parseInteger<T> cover all eight fixed integer types with explicit success/value results and overflow rejection."
			rows[i].Scope += " Mutable string elements/fields support += with single-evaluation selectors/RHS and checked mixed paths."
			rows[i].Scope += " Owning strings compose with fixed arrays and records, independent copies/updates, equality, destructuring, iteration and array algorithms including string folds."
			rows[i].Scope += " String-valued callbacks support function selection, forwarding, defaults, containers of callbacks and nonescaping const captures; nested signatures require hosted memory."
			rows[i].Scope += " Byte substring includes and literal replace/replaceAll support non-overlapping matches and empty-search byte boundaries."
			rows[i].Scope += " String includes/indexOf/lastIndexOf/startsWith/endsWith accept optional exact int64 byte positions, clamp signed extremes, preserve eager ordered snapshots and fold consistently in module constants."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_strings.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/string_search_position_test.go", "TestCPPFrontendStringSearchPositionDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_search_position_test.go", "TestCPPFrontendStringSearchPositionEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/string_search_position_test.go", "TestCPPFrontendStringSearchPositionConstants"},
				backendEvidence{"internal/cppfrontendtest/string_search_position_validation_test.go", "TestCPPFrontendStringSearchPositionRejections"},
				backendEvidence{"internal/cppfrontendtest/string_search_position_validation_test.go", "TestCPPFrontendStringSearchPositionSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_search_position_validation_test.go", "TestCPPFrontendStringSearchPositionNormalStops"},
				backendEvidence{"internal/cppfrontendtest/string_search_position_validation_test.go", "TestCPPFrontendStringSearchPositionCompilerMemory"})
			rows[i].Scope += " Exact byte-preserving conversion to/from fixed uint8 arrays supports native C++ array API boundaries; explicit stringToBytes<N> requires the requested length at runtime."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/string_radix_test.go", "TestCPPFrontendStringRadixDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_radix_test.go", "TestCPPFrontendStringRadixWidths"},
				backendEvidence{"internal/cppfrontendtest/string_radix_test.go", "TestCPPFrontendStringRadixRejections"},
				backendEvidence{"internal/cppfrontendtest/string_radix_test.go", "TestCPPFrontendStringRadixTraps"},
				backendEvidence{"internal/cppfrontendtest/string_radix_test.go", "TestCPPFrontendStringRadixSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_range_test.go", "TestCPPFrontendStringRangeDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_range_test.go", "TestCPPFrontendStringRangeRejections"},
				backendEvidence{"internal/cppfrontendtest/string_range_test.go", "TestCPPFrontendStringRangeSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_search_last_test.go", "TestCPPFrontendStringSearchLastDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_search_last_test.go", "TestCPPFrontendStringSearchLastRejections"},
				backendEvidence{"internal/cppfrontendtest/string_search_last_test.go", "TestCPPFrontendStringSearchLastSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_search_last_test.go", "TestCPPFrontendStringSearchLastShadowing"},
				backendEvidence{"internal/cppfrontendtest/string_order_test.go", "TestCPPFrontendStringOrderDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_order_test.go", "TestCPPFrontendStringOrderPrefixes"},
				backendEvidence{"internal/cppfrontendtest/string_order_test.go", "TestCPPFrontendStringOrderRejections"},
				backendEvidence{"internal/cppfrontendtest/string_order_test.go", "TestCPPFrontendStringOrderSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_switch_test.go", "TestCPPFrontendStringSwitchDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_switch_test.go", "TestCPPFrontendStringSwitchLazyCases"},
				backendEvidence{"internal/cppfrontendtest/string_switch_test.go", "TestCPPFrontendStringSwitchRejections"},
				backendEvidence{"internal/cppfrontendtest/string_switch_test.go", "TestCPPFrontendStringSwitchSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_switch_test.go", "TestCPPFrontendStringSwitchTraps"},
				backendEvidence{"internal/cppfrontendtest/string_integer_test.go", "TestCPPFrontendStringIntegerWidths"},
				backendEvidence{"internal/cppfrontendtest/string_integer_test.go", "TestCPPFrontendStringIntegerComposition"},
				backendEvidence{"internal/cppfrontendtest/string_integer_test.go", "TestCPPFrontendStringIntegerRejections"},
				backendEvidence{"internal/cppfrontendtest/string_integer_test.go", "TestCPPFrontendStringIntegerSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_updates_test.go", "TestCPPFrontendStringUpdatesDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_updates_test.go", "TestCPPFrontendStringUpdatesSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_updates_test.go", "TestCPPFrontendStringUpdatesRejections"},
				backendEvidence{"internal/cppfrontendtest/string_updates_test.go", "TestCPPFrontendStringUpdatesTraps"},
				backendEvidence{"internal/cppfrontendtest/string_aggregates_test.go", "TestCPPFrontendStringAggregatesDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_aggregates_test.go", "TestCPPFrontendStringAggregateAlgorithms"},
				backendEvidence{"internal/cppfrontendtest/string_aggregates_test.go", "TestCPPFrontendStringAggregateRejections"},
				backendEvidence{"internal/cppfrontendtest/string_aggregates_test.go", "TestCPPFrontendStringAggregateTraps"},
				backendEvidence{"internal/cppfrontendtest/string_callbacks_test.go", "TestCPPFrontendStringCallbacksDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_callbacks_test.go", "TestCPPFrontendStringCallbacksPolicy"},
				backendEvidence{"internal/cppfrontendtest/string_callbacks_test.go", "TestCPPFrontendStringCallbacksRejections"},
				backendEvidence{"internal/cppfrontendtest/string_callbacks_test.go", "TestCPPFrontendStringCallbacksNilTrap"},
				backendEvidence{"internal/cppfrontendtest/string_replace_test.go", "TestCPPFrontendStringReplaceDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_replace_test.go", "TestCPPFrontendStringReplaceRejections"},
				backendEvidence{"internal/cppfrontendtest/string_replace_test.go", "TestCPPFrontendStringReplaceSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/string_replace_test.go", "TestCPPFrontendStringReplaceShadowing"},
				backendEvidence{"internal/cppfrontendtest/string_bytes_test.go", "TestCPPFrontendStringBytesDifferential"},
				backendEvidence{"internal/cppfrontendtest/string_bytes_test.go", "TestCPPFrontendStringBytesRejections"},
				backendEvidence{"internal/cppfrontendtest/string_bytes_test.go", "TestCPPFrontendStringBytesTraps"},
				backendEvidence{"internal/cppfrontendtest/library_arrays_test.go", "TestCPPFrontendLibraryArraysDifferential"},
				backendEvidence{"internal/cppfrontendtest/strings_test.go", "TestCPPFrontendStringsRejections"},
				backendEvidence{"internal/cppfrontendtest/strings_test.go", "TestCPPFrontendStringsTraps"},
				backendEvidence{"internal/cppfrontendtest/strings_test.go", "TestCPPFrontendStringsSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/strings_memory_test.go", "TestCPPFrontendStringsGeneratedMemory"})
		}
		if row.ID == "arrays" {
			rows[i].Scope += " Non-mutating toReversed and bounds-checked withElement preserve fixed-array shapes and value copies, including nested arrays, records and callbacks."
			rows[i].Scope += " Unary toSorted returns ascending copies of fixed integer, boolean and byte-string arrays using native C++ sorting. toSortedBy stably orders scalar, aggregate and callable elements by once-evaluated scalar/string keys, with optional indices and const captures. Two-argument toSorted accepts signed-integer comparators for all concrete fixed-array elements and const captures. Deterministic bounded index merging preserves stable ties without passing user comparators to native sort; contradictory/stateful callbacks retain memory-safe traversal and a fixed comparison bound."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_test.go", "TestCPPFrontendArraySortCompareDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_test.go", "TestCPPFrontendArraySortCompareWidths"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_order_test.go", "TestCPPFrontendArraySortCompareOrdering"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_order_test.go", "TestCPPFrontendArraySortCompareCapacity"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_validation_test.go", "TestCPPFrontendArraySortCompareRejections"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_validation_test.go", "TestCPPFrontendArraySortCompareTraps"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_validation_test.go", "TestCPPFrontendArraySortCompareShadowing"},
				backendEvidence{"internal/cppfrontendtest/array_sort_compare_validation_test.go", "TestCPPFrontendArraySortCompareCompilerMemory"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_copy.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_sort_test.go", "TestCPPFrontendArraySortDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_sort_test.go", "TestCPPFrontendArraySortWidths"},
				backendEvidence{"internal/cppfrontendtest/array_sort_test.go", "TestCPPFrontendArraySortRejections"},
				backendEvidence{"internal/cppfrontendtest/array_sort_test.go", "TestCPPFrontendArraySortEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_sort_test.go", "TestCPPFrontendArraySortCapacity"},
				backendEvidence{"internal/cppfrontendtest/array_copy_test.go", "TestCPPFrontendArrayCopyDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_copy_test.go", "TestCPPFrontendArrayCopyRejections"},
				backendEvidence{"internal/cppfrontendtest/array_copy_test.go", "TestCPPFrontendArrayCopyTraps"},
				backendEvidence{"internal/cppfrontendtest/array_copy_test.go", "TestCPPFrontendArrayCopySingleEvaluation"})
		}
		if row.ID == "numeric-operations" {
			rows[i].Scope += " Mixed concrete integer arithmetic, bitwise operations and comparisons use the promoted C++ common type. Homogeneous fixed-width operations and integer shifts retain their original width."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/integer_promotion_test.go", "TestCPPFrontendMixedIntegerPromotions"},
				backendEvidence{"internal/cppfrontendtest/integer_promotion_test.go", "TestCPPFrontendIntegerPromotionMatrix"},
				backendEvidence{"internal/cppfrontendtest/unscoped_enums_test.go", "TestCPPFrontendUnscopedEnumOperators"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/integer_promotion.cpp")
		}
		if row.ID == "numeric-operations" || row.ID == "cpp-native-intrinsics" {
			rows[i].Scope += " saturatingAdd/saturatingSub/saturatingMul clamp fixed-width results to their representable bounds."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/saturating_arithmetic_test.go", "TestCPPFrontendSaturatingArithmeticDifferential"},
				backendEvidence{"internal/cppfrontendtest/saturating_arithmetic_test.go", "TestCPPFrontendSaturatingArithmeticComposition"},
				backendEvidence{"internal/cppfrontendtest/saturating_arithmetic_test.go", "TestCPPFrontendSaturatingArithmeticRejections"},
				backendEvidence{"internal/cppfrontendtest/saturating_arithmetic_test.go", "TestCPPFrontendSaturatingArithmeticSingleEvaluation"})
		}
		if row.ID == "numeric-operations" || row.ID == "cpp-native-intrinsics" {
			rows[i].Scope += " checkedAdd/checkedSub/checkedMul return wrapped fixed-width values with independently reported overflow."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/checked_arithmetic.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/checked_arithmetic_test.go", "TestCPPFrontendCheckedArithmeticDifferential"},
				backendEvidence{"internal/cppfrontendtest/checked_arithmetic_test.go", "TestCPPFrontendCheckedArithmeticComposition"},
				backendEvidence{"internal/cppfrontendtest/checked_arithmetic_test.go", "TestCPPFrontendCheckedArithmeticRejections"},
				backendEvidence{"internal/cppfrontendtest/checked_arithmetic_test.go", "TestCPPFrontendCheckedArithmeticSingleEvaluation"})
		}
		if row.ID == "returns" || row.ID == "blocks-conditionals" || row.ID == "cpp-low-level-memory" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/fail_stop_test.go", "TestCPPFrontendFailStopDifferential"},
				backendEvidence{"internal/cppfrontendtest/fail_stop_test.go", "TestCPPFrontendFailStopTraps"},
				backendEvidence{"internal/cppfrontendtest/fail_stop_test.go", "TestCPPFrontendFailStopRejections"},
				backendEvidence{"internal/cppfrontendtest/fail_stop_test.go", "TestCPPFrontendFailStopSingleEvaluation"})
		}
		if row.ID == "cpp-low-level-memory" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/static_assertions.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/static_assertions_test.go", "TestCPPFrontendStaticAssertionsDifferential"},
				backendEvidence{"internal/cppfrontendtest/static_assertions_test.go", "TestCPPFrontendStaticAssertionsCompileFailure"},
				backendEvidence{"internal/cppfrontendtest/static_assertions_test.go", "TestCPPFrontendStaticAssertionsRejections"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/byte_order.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/byte_order_test.go", "TestCPPFrontendByteOrderDifferential"},
				backendEvidence{"internal/cppfrontendtest/byte_order_test.go", "TestCPPFrontendByteOrderRejections"},
				backendEvidence{"internal/cppfrontendtest/byte_order_test.go", "TestCPPFrontendByteOrderSingleEvaluation"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/bit_cast_test.go", "TestCPPFrontendBitCastDifferential"},
				backendEvidence{"internal/cppfrontendtest/bit_cast_test.go", "TestCPPFrontendBitCastRejections"},
				backendEvidence{"internal/cppfrontendtest/bit_cast_test.go", "TestCPPFrontendBitCastSingleEvaluation"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/layout_offsets_test.go", "TestCPPFrontendLayoutOffsetsDifferential"},
				backendEvidence{"internal/cppfrontendtest/layout_offsets_test.go", "TestCPPFrontendLayoutOffsetsRejections"})
		}
		if row.ID == "arrays" || row.ID == "direct-functions" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/library_arrays_test.go", "TestCPPFrontendLibraryArraysDifferential"},
				backendEvidence{"internal/cppfrontendtest/library_arrays_test.go", "TestCPPFrontendLibraryArraysRejections"})
		}
		if row.ID == "arrays" || row.ID == "closures-function-values" {
			rows[i].Scope += " All twelve callback-based fixed-array algorithms accept inline or scope-bound const captures via synchronous value environments, including nested algorithms and aggregate/string captures. flat copies one nesting level; flatMap composes checked mapping and flattening with fixed output shapes."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_flat.cpp")
			rows[i].Scope += " flat accepts compile-time integer depths 1..7 with checked intermediate shapes and one-time source evaluation."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_flat_depth_test.go", "TestCPPFrontendArrayFlatDepthDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_flat_depth_test.go", "TestCPPFrontendArrayFlatDepthRejections"},
				backendEvidence{"internal/cppfrontendtest/array_flat_depth_test.go", "TestCPPFrontendArrayFlatDepthEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_flat_depth_test.go", "TestCPPFrontendArrayFlatDepthTraps"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/capture_lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_flat_test.go", "TestCPPFrontendArrayFlatDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_flat_test.go", "TestCPPFrontendArrayFlatRejections"},
				backendEvidence{"internal/cppfrontendtest/array_flat_test.go", "TestCPPFrontendArrayFlatEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_flat_test.go", "TestCPPFrontendArrayFlatTraps"},
				backendEvidence{"internal/cppfrontendtest/array_flat_test.go", "TestCPPFrontendArrayFlatCapacity"},
				backendEvidence{"internal/cppfrontendtest/array_sort_by_test.go", "TestCPPFrontendArraySortByDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_sort_by_test.go", "TestCPPFrontendArraySortByWidths"},
				backendEvidence{"internal/cppfrontendtest/array_sort_by_test.go", "TestCPPFrontendArraySortByRejections"},
				backendEvidence{"internal/cppfrontendtest/array_sort_by_test.go", "TestCPPFrontendArraySortByEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_sort_by_test.go", "TestCPPFrontendArraySortByTraps"},
				backendEvidence{"internal/cppfrontendtest/array_sort_by_test.go", "TestCPPFrontendArraySortByCapacity"},
				backendEvidence{"internal/cppfrontendtest/array_captures_test.go", "TestCPPFrontendArrayCapturesDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_captures_test.go", "TestCPPFrontendArrayCapturesRejections"},
				backendEvidence{"internal/cppfrontendtest/array_captures_test.go", "TestCPPFrontendArrayCapturesTraps"})
			rows[i].Scope += " forEach accepts void callbacks with optional int64 indices, ordered value snapshots and empty-input/null-call semantics."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_indexed_test.go", "TestCPPFrontendArrayIndexedDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_indexed_test.go", "TestCPPFrontendArrayIndexedOrder"},
				backendEvidence{"internal/cppfrontendtest/array_indexed_test.go", "TestCPPFrontendArrayIndexedRejections"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_search_test.go", "TestCPPFrontendArraySearchDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_search_test.go", "TestCPPFrontendArraySearchOrder"},
				backendEvidence{"internal/cppfrontendtest/array_search_test.go", "TestCPPFrontendArraySearchRejections"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_algorithms.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_foreach_test.go", "TestCPPFrontendArrayForEachDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_foreach_test.go", "TestCPPFrontendArrayForEachRejections"},
				backendEvidence{"internal/cppfrontendtest/array_foreach_test.go", "TestCPPFrontendArrayForEachTraps"},
				backendEvidence{"internal/cppfrontendtest/array_foreach_test.go", "TestCPPFrontendArrayForEachSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/array_algorithms_test.go", "TestCPPFrontendArrayAlgorithmsDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_algorithms_test.go", "TestCPPFrontendArrayAlgorithmsShortCircuit"},
				backendEvidence{"internal/cppfrontendtest/array_algorithms_test.go", "TestCPPFrontendArrayAlgorithmsRejections"},
				backendEvidence{"internal/cppfrontendtest/array_algorithms_test.go", "TestCPPFrontendArrayAlgorithmsSingleEvaluation"})
		}
		if row.ID == "arrays" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_build.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_build_test.go", "TestCPPFrontendArrayBuildDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_build_test.go", "TestCPPFrontendArrayBuildRejections"},
				backendEvidence{"internal/cppfrontendtest/array_build_test.go", "TestCPPFrontendArrayBuildCapacity"},
				backendEvidence{"internal/cppfrontendtest/array_build_test.go", "TestCPPFrontendArrayBuildSingleEvaluation"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_concat_test.go", "TestCPPFrontendArrayConcatDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_concat_test.go", "TestCPPFrontendArrayConcatRejections"},
				backendEvidence{"internal/cppfrontendtest/array_concat_test.go", "TestCPPFrontendArrayConcatSingleEvaluation"})
		}
		if row.ID == "cpp-native-intrinsics" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/bit_shape_test.go", "TestCPPFrontendBitShapeDifferential"},
				backendEvidence{"internal/cppfrontendtest/bit_shape_test.go", "TestCPPFrontendBitShapePowers"},
				backendEvidence{"internal/cppfrontendtest/bit_shape_test.go", "TestCPPFrontendBitShapeTraps"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/bit_count_test.go", "TestCPPFrontendBitCountDifferential"},
				backendEvidence{"internal/cppfrontendtest/bit_transform_test.go", "TestCPPFrontendBitTransformCounts"},
				backendEvidence{"internal/cppfrontendtest/bit_transform_test.go", "TestCPPFrontendBitTransformRejections"},
				backendEvidence{"internal/cppfrontendtest/bit_transform_test.go", "TestCPPFrontendBitTransformSingleEvaluation"})
		}
		if row.ID == "local-bindings" || row.ID == "aggregates" || row.ID == "direct-functions" || row.ID == "range-loops" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/record_rest_test.go", "TestCPPFrontendRecordRestDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_rest_test.go", "TestCPPFrontendRecordRestRejections"},
				backendEvidence{"internal/cppfrontendtest/record_rest_test.go", "TestCPPFrontendRecordRestSingleEvaluation"})
		}
		if row.ID == "local-bindings" || row.ID == "arrays" || row.ID == "direct-functions" || row.ID == "range-loops" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/array_rest_test.go", "TestCPPFrontendArrayRestDifferential"},
				backendEvidence{"internal/cppfrontendtest/array_rest_test.go", "TestCPPFrontendArrayRestRejections"},
				backendEvidence{"internal/cppfrontendtest/array_rest_test.go", "TestCPPFrontendArrayRestSingleEvaluation"})
		}
		if row.ID == "machine-width-integers" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/main.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/target_width_test.go", "TestCPPFrontendTargetWidthProfiles"},
				backendEvidence{"internal/cppfrontendtest/target_width_test.go", "TestCPPFrontendTargetWidthRejections"},
				backendEvidence{"internal/cppfrontendtest/target_width_cross_abi_test.go", "TestCPPFrontendCrossTargetDataModels"})
		}
		if row.ID == "c-abi-exports" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/cabi_records_test.go", "TestCPPFrontendCABIRecordLayouts"})
		}
		if row.ID == "blocks-conditionals" || row.ID == "switches" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/condition_actions_test.go", "TestCPPFrontendConditionActionsDifferential"},
				backendEvidence{"internal/cppfrontendtest/condition_actions_test.go", "TestCPPFrontendConditionActionsRejections"},
				backendEvidence{"internal/cppfrontendtest/condition_actions_test.go", "TestCPPFrontendConditionActionsSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/condition_actions_test.go", "TestCPPFrontendConditionActionsTraps"})
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/scope_lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/scoped_condition_test.go", "TestCPPFrontendScopedConditionDifferential"},
				backendEvidence{"internal/cppfrontendtest/scoped_condition_test.go", "TestCPPFrontendScopedConditionRejections"},
				backendEvidence{"internal/cppfrontendtest/scoped_condition_test.go", "TestCPPFrontendScopedConditionSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/scoped_condition_test.go", "TestCPPFrontendScopedConditionTraps"})
		}
		if row.ID == "direct-functions" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/library_exports.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/library_test.go", "TestCPPFrontendLibraryDifferential"},
				backendEvidence{"internal/cppfrontendtest/library_test.go", "TestCPPFrontendLibraryRejections"})
		}
		if row.ID == "direct-functions" || row.ID == "strings" || row.ID == "arrays" {
			rows[i].Scope += " Native C++ library exports accept owning strings and nested fixed string arrays using standard public value types, self-contained headers and moved wrapper arguments. Separate-object clients verify lifetime, copy independence and exact bytes; C ABI restrictions remain unchanged."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/library_exports.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/library_strings_test.go", "TestCPPFrontendLibraryStringsDifferential"},
				backendEvidence{"internal/cppfrontendtest/library_strings_test.go", "TestCPPFrontendLibraryStringsRejections"},
				backendEvidence{"internal/cppfrontendtest/library_strings_test.go", "TestCPPFrontendLibraryStringsCompilerMemory"})
		}
		if row.ID == "direct-functions" || row.ID == "closures-function-values" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/parameter_patterns_test.go", "TestCPPFrontendParameterPatternsDifferential"},
				backendEvidence{"internal/cppfrontendtest/parameter_patterns_test.go", "TestCPPFrontendParameterPatternsRejections"},
				backendEvidence{"internal/cppfrontendtest/parameter_patterns_test.go", "TestCPPFrontendParameterPatternsTraps"})
		}
		if row.ID == "local-bindings" || row.ID == "range-loops" {
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/pattern_range_test.go", "TestCPPFrontendPatternRangeDifferential"},
				backendEvidence{"internal/cppfrontendtest/pattern_range_test.go", "TestCPPFrontendPatternRangeRejections"},
				backendEvidence{"internal/cppfrontendtest/pattern_range_test.go", "TestCPPFrontendPatternRangeSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/pattern_range_test.go", "TestCPPFrontendPatternRangeTraps"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/nested_patterns_test.go", "TestCPPFrontendNestedPatternsDifferential"},
				backendEvidence{"internal/cppfrontendtest/nested_patterns_test.go", "TestCPPFrontendNestedPatternsRejections"},
				backendEvidence{"internal/cppfrontendtest/nested_patterns_test.go", "TestCPPFrontendNestedPatternsTraps"})
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/record_patterns_test.go", "TestCPPFrontendRecordPatternsDifferential"},
				backendEvidence{"internal/cppfrontendtest/record_patterns_test.go", "TestCPPFrontendRecordPatternsRejections"},
				backendEvidence{"internal/cppfrontendtest/record_patterns_test.go", "TestCPPFrontendRecordPatternsTraps"})
		}
	}
	for i, row := range rows {
		if row.ID == "local-bindings" || row.ID == "arrays" || row.ID == "aggregates" {
			rows[i].Scope += " Destructuring reassignment accepts initialized mutable variable-rooted field, static-key and indexed targets, including mixed paths, nested patterns, fixed-array/record rest and for actions. The complete RHS is snapshotted before left-to-right target selection and writes; repeated targets retain the final write. Existing type, const and bounds checks use KIR checked value paths, with a 32-selector resource cap."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/destructure_targets.cpp", "frontend/cpp/destructure_lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/destructure_targets_test.go", "TestCPPFrontendDestructureTargetsDifferential"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_test.go", "TestCPPFrontendDestructureTargetsNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_test.go", "TestCPPFrontendDestructureTargetsIteration"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_test.go", "TestCPPFrontendDestructureTargetsFreestanding"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_test.go", "TestCPPFrontendDestructureTargetsStrings"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_order_test.go", "TestCPPFrontendDestructureTargetsEvaluationOrder"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_order_test.go", "TestCPPFrontendDestructureTargetsSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_order_test.go", "TestCPPFrontendDestructureTargetsWidths"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_order_test.go", "TestCPPFrontendDestructureTargetsTraps"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_validation_test.go", "TestCPPFrontendDestructureTargetsRejections"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_validation_test.go", "TestCPPFrontendDestructureTargetsLimits"},
				backendEvidence{"internal/cppfrontendtest/destructure_targets_validation_test.go", "TestCPPFrontendDestructureTargetsCompilerMemory"})
		}
	}
	for i, row := range rows {
		if row.ID == "aggregates" || row.ID == "named-types" || row.ID == "methods" {
			rows[i].Scope += " Class constructors and same-class methods support fixed overloads with arithmetic ranking, per-overload defaults, typed bound method selection and separately compiled named public wrappers. Duplicate signatures, field/member conflicts, ambiguous defaults and unmatched calls are rejected."
			rows[i].Scope += " Read-only class getters compute scalar, owning aggregate, nominal class and function values on each reached dot/static-key read. Receiver evaluation occurs once; callable getter results support direct invocation, saved values remain independent and constructor reads require complete field initialization. Getter-only writes, mutation from read-only methods/getters and invalid member collisions are rejected. Setter properties have their own checked replacement profile."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_getters.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppClassGetterEvidence()...)
			rows[i].Scope += " Individual readonly class fields permit constructor initialization/updates but reject later descendant path writes, including destructuring and loop actions. Aliases/nested nominal values retain policy; detached owning copies and whole-value replacement remain usable. The modifier adds no runtime storage and is not a native C++ const-field ABI."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_field_access.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppClassReadonlyEvidence()...)
			rows[i].Scope += " Class/alias-qualified static methods support numeric overload ranking and named-call defaults, contextual callbacks/aggregates, forward/recursive calls and owning factory results. Ordinary function values use full signatures without default-argument retention. Static selection creates no instance or shared state; instance/static conflicts, receivers and dynamic keys are rejected. Mutable/runtime static fields remain pending; each class accepts at most 64 static declarations."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_static_methods.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppClassStaticEvidence()...)
			rows[i].Scope += " Static getters compute scalar, owning aggregate, nominal class and function values once per reached class/alias dot or static-key read. Getter-produced functions retain indirect-call types/arity; callee-before-argument ordering, null optional calls, lazy coalescing and defaults are checked. Getters have no receiver/static storage, share the static declaration limit and reject writes and member conflicts."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_static_getters.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppClassStaticGetterEvidence()...)
			rows[i].Scope += " Public/readonly constructor parameter properties declare automatically owned fields and initialize them from checked parameters before user body actions, after declaration-order field defaults. Defaults, narrow widths, callbacks, owning aggregates and exact overloads retain normal checking. Repeated overload properties share a compatible field type and identical readonly policy; ordinary overloads must initialize all required fields. Explicit public member modifiers add no runtime metadata. Private/protected property access remains unsupported."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_parameter_properties.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppClassPropertiesEvidence()...)
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_factories.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/class_overloads_test.go", "TestCPPFrontendClassOverloadsDifferential"},
				backendEvidence{"internal/cppfrontendtest/class_overloads_test.go", "TestCPPFrontendClassOverloadsSyntax"},
				backendEvidence{"internal/cppfrontendtest/class_overloads_test.go", "TestCPPFrontendClassOverloadsMemory"},
				backendEvidence{"internal/cppfrontendtest/class_overloads_library_test.go", "TestCPPFrontendClassOverloadsLibrary"},
				backendEvidence{"internal/cppfrontendtest/class_overloads_validation_test.go", "TestCPPFrontendClassOverloadsRejections"},
				backendEvidence{"internal/cppfrontendtest/class_overloads_validation_test.go", "TestCPPFrontendClassOverloadsCompilerMemory"})
			rows[i].Scope += " Class-qualified source member identities coexist with free functions, constants and lexical bindings, including bound/captured member calls. Explicit constructor bodies apply declaration-order field defaults, reject incomplete-object reads/escapes and construct typed independent results. Complete decision trees initialize the same fresh field set; lazy branches preserve reached conditions and selected source order. Leaves support local declarations/calculations, const/TDZ/shadowing checks, calls, dependent field reads after initialization and subsequent updates. Prefix calculations can precede further complete nested groups with disjoint fresh fields. Local-only branches/blocks and while/for loops with break/continue retain lexical mutations; loops can update initialized fields but cannot first-initialize them. Private immediate functions snapshot unchanged initialized outer values and lexical captures as read-only parameters without changing user capture rules; written incoming fields use mutable value parameters and return updated state alongside fresh fields. Strings, arrays, callbacks and nominal class fields retain contextual types and automatic lifetime. Complete returns after initialization joins skip subsequent actions. General continuing control-flow initialization, partial or conditional-escape switch initialization and mixed constructor-return/continuing switch paths, and ordinary lexical-local writes across private initialization helpers remain pending. Leading this(...) chains nonthrowing constructors with copyable scalar, string, array, record and nested value-class fields, applies each overload’s defaults and rejects cycles."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_constructors.cpp", "frontend/cpp/class_initialization.cpp", "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/capture_lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/class_constructors_test.go", "TestCPPFrontendClassConstructorsDifferential"},
				backendEvidence{"internal/cppfrontendtest/class_constructors_test.go", "TestCPPFrontendClassConstructorsNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/class_constructors_test.go", "TestCPPFrontendClassMembersScope"},
				backendEvidence{"internal/cppfrontendtest/class_constructors_test.go", "TestCPPFrontendClassConstructorsDefaultsAndWidths"},
				backendEvidence{"internal/cppfrontendtest/class_constructor_delegation_test.go", "TestCPPFrontendClassConstructorDelegation"},
				backendEvidence{"internal/cppfrontendtest/class_constructor_delegation_test.go", "TestCPPFrontendClassConstructorDelegationValues"},
				backendEvidence{"internal/cppfrontendtest/class_constructor_delegation_test.go", "TestCPPFrontendClassConstructorDelegationRejections"},
				backendEvidence{"internal/cppfrontendtest/class_constructors_library_test.go", "TestCPPFrontendClassConstructorsLibrary"},
				backendEvidence{"internal/cppfrontendtest/class_constructors_validation_test.go", "TestCPPFrontendClassConstructorsRejections"},
				backendEvidence{"internal/cppfrontendtest/class_constructors_validation_test.go", "TestCPPFrontendClassConstructorsCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_test.go", "TestCPPFrontendClassInitializationDifferential"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_test.go", "TestCPPFrontendClassInitializationNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_test.go", "TestCPPFrontendClassInitializationSingleEvaluation"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_effects_test.go", "TestCPPFrontendClassInitializationNativeEffects"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_library_test.go", "TestCPPFrontendClassInitializationLibrary"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_validation_test.go", "TestCPPFrontendClassInitializationRejections"},
				backendEvidence{"internal/cppfrontendtest/class_initialization_validation_test.go", "TestCPPFrontendClassInitializationCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_leaves_test.go", "TestCPPFrontendConstructorLeavesDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_leaves_test.go", "TestCPPFrontendConstructorLeavesNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_leaves_effects_test.go", "TestCPPFrontendConstructorLeavesNativeEffects"},
				backendEvidence{"internal/cppfrontendtest/constructor_leaves_library_test.go", "TestCPPFrontendConstructorLeavesLibrary"},
				backendEvidence{"internal/cppfrontendtest/constructor_leaves_validation_test.go", "TestCPPFrontendConstructorLeavesRejections"},
				backendEvidence{"internal/cppfrontendtest/constructor_leaves_validation_test.go", "TestCPPFrontendConstructorLeavesCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_control_test.go", "TestCPPFrontendConstructorControlDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_control_test.go", "TestCPPFrontendConstructorControlNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_control_effects_test.go", "TestCPPFrontendConstructorControlNativeEffects"},
				backendEvidence{"internal/cppfrontendtest/constructor_control_library_test.go", "TestCPPFrontendConstructorControlLibrary"},
				backendEvidence{"internal/cppfrontendtest/constructor_control_validation_test.go", "TestCPPFrontendConstructorControlRejections"},
				backendEvidence{"internal/cppfrontendtest/constructor_control_validation_test.go", "TestCPPFrontendConstructorControlCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_completion_test.go", "TestCPPFrontendConstructorCompletionDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_completion_test.go", "TestCPPFrontendConstructorCompletionNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_completion_library_test.go", "TestCPPFrontendConstructorCompletionLibrary"},
				backendEvidence{"internal/cppfrontendtest/constructor_completion_validation_test.go", "TestCPPFrontendConstructorCompletionRejections"},
				backendEvidence{"internal/cppfrontendtest/constructor_completion_validation_test.go", "TestCPPFrontendConstructorCompletionCompilerMemory"})
			rows[i].Scope += " Non-fallthrough if arms, lexical blocks and switch cases can first-initialize branch-local fields and return the complete object, preserving lexical outer-local updates and skipping the remaining constructor. Independent path states reject incomplete returns, pre-initialization reads and sibling/following initialization leakage."
			rows[i].Scope += " Mixed completing/continuing if arms in either direction use a single reached guard and a scoped continuation; fresh-field groups may initialize subsets completed by later assignments, while fully initialized-field/ordinary lexical-local updates keep normal scopes. Conditions and short-circuit effects run once and branch-local shadowing/TDZs do not leak into the tail."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_continuations.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_test.go", "TestCPPFrontendConstructorContinuationsDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_test.go", "TestCPPFrontendConstructorContinuationsSyntax"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_test.go", "TestCPPFrontendConstructorContinuationsNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_effects_test.go", "TestCPPFrontendConstructorContinuationsNativeEffects"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_library_test.go", "TestCPPFrontendConstructorContinuationsLibrary"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_validation_test.go", "TestCPPFrontendConstructorContinuationsRejections"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_validation_test.go", "TestCPPFrontendConstructorContinuationsCompilerMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_regression_test.go", "TestCPPFrontendConstructorContinuationsFormerLeafDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_continuations_regression_test.go", "TestCPPFrontendConstructorContinuationsFormerLeafNativeMemory"})
			rows[i].Scope += " Fresh initialization groups can update existing strings, arrays, records, narrow scalars, booleans and callbacks, including nested groups and mixed completion continuations. Old-field write sets may differ across arms; untouched inputs retain their values, dependencies observe reached updates and source effects remain ordered."
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_test.go", "TestCPPFrontendConstructorFieldUpdatesDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_test.go", "TestCPPFrontendConstructorFieldUpdatesNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_regression_test.go", "TestCPPFrontendConstructorFieldUpdatesFormerDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_regression_test.go", "TestCPPFrontendConstructorFieldUpdatesFormerNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_effects_test.go", "TestCPPFrontendConstructorFieldUpdatesNativeEffects"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_library_test.go", "TestCPPFrontendConstructorFieldUpdatesLibrary"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_validation_test.go", "TestCPPFrontendConstructorFieldUpdatesRejections"},
				backendEvidence{"internal/cppfrontendtest/constructor_field_updates_validation_test.go", "TestCPPFrontendConstructorFieldUpdatesCompilerMemory"})
			rows[i].Scope += " Nominal source value classes support typed fields, generated field-order new construction with trailing field defaults, forward dependencies/aliases, read-only receiver methods and receiver-dependent defaults. Distinct class names retain exact source identity even with equal layouts, including overloads, callback signatures and nested arrays. Mutable local field paths and owning copies use existing KIR values; identity is erased only after checking. Separate-object exports expose structural public storage, not native C++ class ABI. General conditional initialization and shared reference identity remain pending."
			rows[i].Scope += " " + classInheritanceScope
			impl, tests := classInheritanceEvidence()
			rows[i].Implementation = append(rows[i].Implementation, impl...)
			rows[i].Evidence = append(rows[i].Evidence, tests...)
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/classes.cpp", "frontend/cpp/class_types.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/classes_test.go", "TestCPPFrontendClassesDifferential"},
				backendEvidence{"internal/cppfrontendtest/classes_test.go", "TestCPPFrontendClassesSyntaxDifferential"},
				backendEvidence{"internal/cppfrontendtest/classes_test.go", "TestCPPFrontendClassesLowering"},
				backendEvidence{"internal/cppfrontendtest/classes_test.go", "TestCPPFrontendClassesNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/classes_library_test.go", "TestCPPFrontendClassesLibrary"},
				backendEvidence{"internal/cppfrontendtest/classes_validation_test.go", "TestCPPFrontendClassesRejections"},
				backendEvidence{"internal/cppfrontendtest/classes_validation_test.go", "TestCPPFrontendClassesLimits"},
				backendEvidence{"internal/cppfrontendtest/classes_validation_test.go", "TestCPPFrontendClassesCompilerMemory"})
		}
	}
	for i, row := range rows {
		if row.ID == "aggregates" || row.ID == "named-types" || row.ID == "methods" || row.ID == "switches" {
			rows[i].Scope += " Complete constructor switches with a default initialize the same fresh field set on every case-entry path, retaining existing-field updates, owning values and callbacks. Empty labels, nonempty fallthrough, default-first/middle placement, terminal block/if breaks, nested switches, scoped initializers and mixed constructor completion continuations compose. Subjects and runtime labels preserve one-time/lazy source-order evaluation; case expansion is limited to 64 entries and 4096 statements. Partial/conditional switch escapes and mixed returning/continuing switch initialization remain unsupported."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_switch_initialization.cpp")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"internal/cppfrontendtest/constructor_switches_test.go", "TestCPPFrontendConstructorSwitchesDifferential"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_test.go", "TestCPPFrontendConstructorSwitchesNativeMemory"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_syntax_test.go", "TestCPPFrontendConstructorSwitchesSyntax"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_effects_test.go", "TestCPPFrontendConstructorSwitchesNativeEffects"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_library_test.go", "TestCPPFrontendConstructorSwitchesLibrary"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_validation_test.go", "TestCPPFrontendConstructorSwitchesRejections"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_validation_test.go", "TestCPPFrontendConstructorSwitchesLimits"},
				backendEvidence{"internal/cppfrontendtest/constructor_switches_validation_test.go", "TestCPPFrontendConstructorSwitchesCompilerMemory"})
		}
	}
	for i, row := range rows {
		switch row.ID {
		case "constants", "global-initialization", "named-types", "arrays", "aggregates", "methods", "cpp-freestanding":
			rows[i].Scope += " Typed static readonly class constants reuse dependency-ordered module folding for fixed-width integer, boolean, string and fixed aggregate values. Layout-independent class/alias qualification permits constants in self-sized instance fields and forward type/value dependencies; cycles and runtime/callable initializers are rejected. Defaults, callbacks, owning copies and public wrappers compose without static runtime storage or synthetic accessor functions. Methods/getters/constants share a 64-static-declaration cap separate from 64 instance fields. A bounded scalar-table core matches handwritten Go and passes undefined-symbol/writable-static-storage object audits. Mutable or runtime-initialized static fields remain pending."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_static_constants.cpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/constant_extents.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppClassConstantEvidence()...)
		}
	}
	connectCPPSourceDecisionConditions(rows)
	connectCPPSourceNumericConditions(rows)
	connectCPPSourceFloatingPoint(rows)
	connectCPPSourceFloatingClassification(rows)
	connectCPPSourceFloatingBits(rows)
	connectCPPSourceFloatingInteger(rows)
	connectCPPSourceFloatingMath(rows)
	connectCPPSourceComplexValues(rows)
	connectCPPSourceDynamicArrays(rows)
	connectCPPSourceDynamicCollections(rows)
	connectCPPSourceDynamicIteration(rows)
	connectCPPSourceGenericLoops(rows)
	connectCPPSourceDynamicAlgorithms(rows)
	connectCPPSourceDynamicSelection(rows)
	connectCPPSourceDynamicSort(rows)
	connectCPPSourceDynamicFlatMap(rows)
	connectCPPSourceDynamicValues(rows)
	connectCPPSourceDynamicExtract(rows)
	connectCPPDynamicSplice(rows, true)
	connectCPPSourceMaps(rows)
	connectCPPSourceMapSelection(rows)
	connectCPPSourceMapEdit(rows)
	connectCPPMapSnapshots(rows, true)
	connectCPPMapBulk(rows, true)
	connectCPPValueCollections(rows, true)
	connectCPPMapRanges(rows, true)
	connectCPPMapPairs(rows, true)
	connectCPPSourceTypeDelimiters(rows)
	connectCPPSourceModules(rows)
	connectCPPSourceModuleConstants(rows)
	connectCPPSourceModuleReexports(rows)
	connectCPPSourceLocalModuleExports(rows)
	connectCPPSourceImportedModuleTypes(rows)
	connectCPPSourceStarModuleExports(rows)
	connectCPPSourceDefaultModuleExports(rows)
	connectCPPSourceNamespaceImports(rows)
	connectCPPSourceStandardLibrary(rows)
	connectCPPSourceExecutableEntries(rows)
	connectCPPSourceMultipleResults(rows)
	connectCPPSourceVariadics(rows)
	connectCPPGenericRest(rows, true)
	connectCPPRestDefaults(rows, true)
	connectCPPGenericDefaults(rows, true)
	connectCPPSourceModuleGenerics(rows)
	connectCPPSourceModuleOverloads(rows)
	connectCPPSourceNamespaceExports(rows)
	connectCPPGenericFunctionValues(rows, true)
	connectCPPSourceTypeParameterDefaults(rows)
	connectCPPGenericDefer(rows, true)
	connectCPPStringAppend(rows, true)
	connectCPPSourceOwnedValues(rows)
	connectCPPSourceBorrows(rows)
	connectCPPSourceReferences(rows)
	connectCPPSourceNativeObjects(rows)
	connectCPPSourceBoundedBoxes(rows)
	connectCPPSourceSharedBoxes(rows)
	connectCPPSourceInterfaces(rows)
	connectCPPSourceRestOverloads(rows)
	connectCPPOrderedNumeric(rows, true)
	connectCPPNumericConstraints(rows, true)
	connectCPPGenericUpdates(rows, true)
	connectCPPGenericBuiltins(rows, true)
	connectCPPGenericConversions(rows, true)
	connectCPPNumericTargets(rows, true)
	connectCPPGenericSteps(rows, true)
	connectCPPGenericLayout(rows, true)
	connectCPPGenericRecords(rows, true)
	connectCPPCopyRecords(rows, true)
	connectCPPNestedStorage(rows, true)
	connectCPPDynamicFlat(rows, true)
	connectCPPArrayReads(rows, true)
	connectCPPFixedFilter(rows, true)
	connectCPPGenericArrows(rows)
	connectCPPDefaultAliases(rows)
	connectCPPCallbackProofs(rows)
	connectCPPMixedConcat(rows, true)
	connectCPPCheckedFixedAccess(rows, true)
	connectCPPMapValues(rows, true)
	connectCPPNestedMaps(rows, true)
	connectCPPAggregateGenerics(rows, true)
	connectCPPGenericCallbacks(rows, true)
	connectCPPSymbolicReferences(rows, true)
	connectCPPGenericCollections(rows, true)
	connectCPPArgumentContext(rows)
	connectCPPGenericIntegerText(rows, true)
	connectCPPGenericBits(rows, true)
	connectCPPSourceRecordComposition(rows)
	connectCPPSourceTasks(rows)
	connectCPPSourceTaskControls(rows)
	connectCPPSourceChannels(rows)
	connectCPPSourceSourceErrors(rows)
	connectCPPSourceDeferredCalls(rows)
	connectCPPSourceVerifiedImports(rows)
	connectCPPGuardedCalls(rows, true)
	connectCPPAutomaticValueFlow(rows, true)
	connectCPPMapReadKeys(rows, true)
	connectCPPSourceLocalTypeAliases(rows)
	connectCPPSourceLocalClassAliases(rows)
	connectCPPSourceOptionalKnownCalls(rows)
	connectCPPSourceCapturedOptionalDefaults(rows)
	connectCPPSourceGenericOptionalCalls(rows)
	connectCPPSourceStaticGenericMethods(rows)
	connectCPPSourceInstanceGenericMethods(rows)
	connectCPPSourceRestMethods(rows)
	connectCPPSourceRestConstruction(rows)
	connectCPPSourceGenericExtensions(rows)
	connectCPPSourceOptionalSourceCalls(rows)
	connectCPPSourceModuleExtensions(rows)
	connectCPPSourceSavedRestMethods(rows)
	connectCPPSourceSavedRestFunctions(rows)
	connectCPPSourceCollectionMethods(rows)
	connectCPPSourceCheckedValueMethods(rows)
	connectCPPSourceTextValueMethods(rows)
	connectCPPSourceTextTransforms(rows)
	connectCPPSourceSequenceAccess(rows)
	connectCPPSourceSequenceWrite(rows)
	connectCPPSourceArrayRangeEdit(rows)
	connectCPPSourceSequenceSnapshots(rows)
	connectCPPSourceTextHex(rows)
	connectCPPSourceTextBase64(rows)
	connectCPPSourceTextSizing(rows)
	connectCPPSourceIntegerSafe(rows)
	connectCPPSourceIntegerConversion(rows)
	connectCPPSourceIntegerNumberTheory(rows)
	connectCPPSourceIntegerOperationConstants(rows)
	connectCPPSourceIntegerAlignment(rows)
	connectCPPSourceIntegerLayoutConstants(rows)
	connectCPPSourceFloatingNeighbors(rows)
	connectCPPSourceLazyOwners(rows)
	connectCPPSourceOwnerSelection(rows)
	connectCPPSourceLazyOwnerTemporaries(rows)
	connectCPPSourceBoundedObservations(rows)
	connectCPPSourceOwnerProjections(rows)
	connectCPPSourceOwnedSpread(rows)
	connectCPPSourceMutableOwnerFields(rows)
	connectCPPSourceOwnedMetadata(rows)
	connectCPPSourceFieldReplacement(rows)
	connectCPPSourceFieldReferences(rows)
	connectCPPSourceReferenceSelection(rows)
	connectCPPSourceBorrowLoops(rows)
	connectCPPSourceBorrowSwitch(rows)
	connectCPPSourceTerminalSwitch(rows)
	connectCPPSourceSwitchJoins(rows)
	connectCPPSourceLoopJoins(rows)
	connectCPPSourceSharedControls(rows)
	connectCPPSourceNativeControls(rows)
	connectCPPSourceOwnerArguments(rows)
	connectCPPSourceFieldArguments(rows)
	connectCPPSourceBoundedSnapshots(rows)
	connectCPPSourceGenericOwners(rows)
	connectCPPSourceOwnerFactories(rows)
	connectCPPSourceNativeFactories(rows)
	connectCPPSourceNativeSelection(rows)
	connectCPPSourceNativeArguments(rows)
	connectCPPSourceOwnerTemporaries(rows)
	connectCPPSourceTemporaryFields(rows)
	connectCPPSourceFieldExtraction(rows)
	connectCPPSourceFloatingOwners(rows)
	connectCPPSourceFloatingConcurrency(rows)
	connectCPPSourceNumericWorkers(rows)
	connectCPPSourceTaskData(rows)
	connectCPPSourceChannelData(rows)
	connectCPPSourceHeaderDiscovery(rows)
	connectCPPSourceClassDiscovery(rows)
	connectCPPSourceNativeScalars(rows)
	connectCPPSourceNativeEnums(rows)
	connectCPPSourceEnumOwners(rows)
	connectCPPSourceEnumLifetimes(rows)
	connectCPPSourceEnumBits(rows)
	connectCPPSourceClassSetters(rows)
	connectCPPSourceClassStaticSetters(rows)
	connectCPPSourceConstructorStatic(rows)
	connectCPPSourceConstructorDefer(rows)
	connectCPPSourceConstructorSwitchEffects(rows)
	connectCPPSourceConstructorCatch(rows)
	connectCPPSourceConstructorTryFields(rows)
	connectCPPSourceOwnedSetters(rows)
	connectCPPSourceOwnedMethods(rows)
	connectCPPSourceOwnerCalls(rows)
	connectCPPSourceOwnerDefaults(rows)
	connectCPPSourceFreshArguments(rows)
	connectCPPSourceTemporaryReceivers(rows)
	connectCPPSourceGenericOwnerMethods(rows)
	connectCPPSourceNamedOwnerMethods(rows)
	connectCPPSourceFieldOwnerMethods(rows)
	connectCPPSourceTemporaryFieldMethods(rows)
	connectCPPSourceBoundOwnerMethods(rows)
	connectCPPSourceOptionalOwnerMethods(rows)
	connectCPPSourceBorrowedOwnerCaptures(rows)
	connectCPPSourceCapturedCallSnapshots(rows)
	connectCPPSourceBorrowedArrayCallbacks(rows)
	connectCPPSourceBorrowedSort(rows)
	connectCPPSourceBorrowedCallbackInference(rows)
	connectCPPSourceMethodOverloadInference(rows)
	connectCPPSourceNativeClassTemplates(rows)
	connectCPPSourceNativeReceivers(rows)
	connectCPPSourceNativeOwnerResults(rows)
	connectCPPSourceNativeObjectArguments(rows)
	connectCPPSourceNativeConsumingArguments(rows)
	connectCPPSourceNativeNestedClasses(rows)
	connectCPPSourceNativeMemberTemplates(rows)
	connectCPPSourceClassOperators(rows)
	connectCPPSourceNativeOperators(rows)
	connectCPPSourceNativeValueArrays(rows)
	connectCPPSourceNativeSnapshotArguments(rows)
	connectCPPSourceNativeFreeValues(rows)
	connectCPPSourceNativeViewReferences(rows)
	connectCPPSourceNativeStringArrays(rows)
	connectCPPSourceNativeStrings(rows)
	connectCPPSourceNativeFreeOperators(rows)
	connectCPPSourceNamespaceDeclarations(rows)
	connectCPPSourceNamespaceData(rows)
	connectCPPSourceEnumOperations(rows)
	connectCPPSourceNativeTypeModules(rows)
	connectCPPSourceEnumContainers(rows)
	connectCPPSourceEnumOrdering(rows)
	connectCPPSourceEnumMapKeys(rows)
	connectCPPSourceIntegerMapGenerics(rows)
	connectCPPSourceModuleArrows(rows)
	connectCPPSourceRestArrows(rows)
	connectCPPSourceLocalRest(rows)
	connectCPPSourceFixedRest(rows)
	connectCPPDynamicBytes(rows, true)
	connectCPPSourceByteAPI(rows)
	connectCPPHexRanges(rows, true)
	connectCPPSourcePartialTypes(rows)
	connectCPPSourceArrayCallbackInference(rows)
	connectCPPSourceArrayCallbackOverloads(rows)
	connectCPPSourceArrayMethodCallbacks(rows)
	connectCPPSourceTextUTF8(rows)
	connectCPPSourceTupleAliases(rows)
	connectCPPTupleSpread(rows, true)
	connectCPPSourceTupleWrites(rows)
	connectCPPTupleSequences(rows, true)
	connectCPPTupleTransforms(rows, true)
	connectCPPSourceTupleConstants(rows)
	connectCPPSourceFloatingConstants(rows)
	connectCPPSourceOwnedArrays(rows)
	connectCPPSourceOwnedArrayLayout(rows)
	connectCPPSourceOwnedArrayTransfer(rows)
	connectCPPSourceOwnedArrayInsertion(rows)
	connectCPPSourceOwnedArrayCallbacks(rows)
	connectCPPSourceStringOwners(rows)
	connectCPPSourceOwnedArraySort(rows)
	connectCPPSourceOwnedArrayQueries(rows)
	connectCPPSourceOwnedArrayFold(rows)
	connectCPPSourceOwnedArrayMap(rows)
	connectCPPSourceOwnedAlgorithms(rows)
	connectCPPSourceOwnedArrayFind(rows)
	connectCPPSourceOwnedArrayValueAccess(rows)
	connectCPPSourceOwnedArrayComparison(rows)
	connectCPPSourceOwnedArrayRanges(rows)
	connectCPPSourceOwnedArraySegments(rows)
	connectCPPSourceOwnedArraySplice(rows)
	connectCPPSourceOwnedArrayPredicates(rows)
	connectCPPSourceOwnedArrayClones(rows)
	connectCPPSourceOwnedArrayMethods(rows)
	connectCPPAlgorithmRanges(rows, true)
	connectCPPSourceCollectionStorageMoves(rows)
	connectCPPSourceCheckedSelfEdits(rows)
	connectCPPSourceConcatStorage(rows)
	connectCPPSourceCheckedArrayInsert(rows)
	connectCPPSourceCheckedArrayRemoveRange(rows)
	connectCPPSourceCheckedArrayReplaceRange(rows)
	connectCPPSourceArrayBuckets(rows)
	connectCPPSourceArraySegments(rows)
	connectCPPSourceArrayZip(rows)
	connectCPPSourceArraySetOperations(rows)
	connectCPPSourceMapCheckedWrites(rows)
	connectCPPSourceMapPredicates(rows)
	return rows
}

func collectCPPSourceProgress(root string) (backendTargetProgress, error) {
	rows := cppSourceCatalog()
	// Reuse path/AST evidence validation without treating the legacy Kinmokusei
	// bridge's connection field as the identity of this independent frontend.
	validation := append([]backendCapability(nil), rows...)
	for i := range validation {
		validation[i].SourceStatus = syntaxUnsupported
		for _, e := range validation[i].Evidence {
			if !strings.HasPrefix(e.Path, "internal/cppfrontendtest/") {
				return backendTargetProgress{}, fmt.Errorf("non-source evidence: %s", e.Path)
			}
		}
	}
	if err := validateBackendCatalog(root, validation); err != nil {
		return backendTargetProgress{}, err
	}
	if err := validateCPPSourceMilestones(root, cppArrayMilestones()); err != nil {
		return backendTargetProgress{}, err
	}
	if err := validateCPPSourceMilestones(root, cppFunctionMilestones()); err != nil {
		return backendTargetProgress{}, err
	}
	if err := validateCPPSourceMilestones(root, cppClassMilestones()); err != nil {
		return backendTargetProgress{}, err
	}
	return summarizeBackend("cpp-source", rows), nil
}

func formatCPPSourceProgress(format string, p backendTargetProgress) ([]byte, error) {
	plan, err := collectCPPSourceReachPlan(p)
	if err != nil {
		return nil, err
	}
	if format == "json" {
		return json.MarshalIndent(struct {
			Version    int                   `json:"catalogVersion"`
			Metric     string                `json:"metric"`
			Progress   backendTargetProgress `json:"progress"`
			Milestones backendTargetProgress `json:"arrayMilestonesV1"`
			Functions  backendTargetProgress `json:"functionMilestonesV1"`
			Classes    backendTargetProgress `json:"classMilestonesV1"`
			ReachPlan  []cppSourceReachStep  `json:"reachPlanV1"`
		}{backendCatalogVersion, "new C++ source frontend capability checklist", p, summarizeBackend("array-milestones-v1", cppArrayMilestones()), summarizeBackend("function-milestones-v1", cppFunctionMilestones()), summarizeBackend("class-milestones-v1", cppClassMilestones()), plan}, "", "  ")
	}
	if format != "markdown" {
		return nil, fmt.Errorf("unknown format %q", format)
	}
	var out strings.Builder
	out.WriteString("# C++ source frontend implementation progress\n\n")
	fmt.Fprintf(&out, "Catalog version: %d. Generated by `go run -buildvcs=false ./tools/coverage-report -cpp-source-only`. Add `-format=json` for machine-readable records.\n\n", backendCatalogVersion)
	out.WriteString("This independent source frontend is measured against the existing 48-goal C++ plan (40 common + 8 C++ goals). It does not inherit support from the retained Kinmokusei bridge, Go-to-Nim path or constructed KIR. The KIR validator/emitter still runs in Go; this is not compiler-port completion.\n\n")
	out.WriteString("The checklist mixes the low-level C++ foundation and high-level automatic-management APIs. Neither rate below measures one-to-one C++ syntax coverage. See [the layer distinction](cpp-source-overview.md#low-level-foundation-and-high-level-automatic-management).\n\n")
	out.WriteString("`supported` means the entire stated goal; `partial` means a usable subset meeting its first-use acceptance gate, with explicit remaining work; `unsupported` means that gate is not yet met (foundations may already exist). Complete = supported/total; reach = (supported+partial)/total. No fractional credit is assigned to partial goals. These are plan-checklist rates, not all-language syntax, line/test coverage, arbitrary-program compatibility or remaining effort. Preserve IDs and version any denominator change. Adding syntax within a partial goal does not increase its completion score.\n\n")
	fmt.Fprintf(&out, "| Fully supported goals | Partial | Pending | Total | Fully supported goal rate | First-use reach rate |\n| ---: | ---: | ---: | ---: | ---: | ---: |\n| %d | %d | %d | %d | %.1f%% | %.1f%% |\n\n", p.Supported, p.Partial, p.Unsupported, p.Total, p.SupportedPercent, p.ReachPercent)
	if p.Unsupported == 0 {
		out.WriteString("The first-use reach stage is complete: every planned goal has an executable usable scope. Continue by expanding partial goals and closing their stated gaps; 100% reach is not full language compatibility or completion.\n\n")
	}
	out.WriteString(cppSourceInventoryNotice)
	out.WriteString(formatCPPSourceReachPlan(plan))
	out.WriteString(formatCPPArrayMilestones())
	out.WriteString(formatCPPSourceMilestones("Function-value", "callable composition: **2/8**", cppFunctionMilestones()))
	out.WriteString(formatCPPSourceMilestones("Class", "source value classes: **0/8**", cppClassMilestones()))
	out.WriteString("References are checked for existing implementation files and actual Go test declarations; collection does not run tests or claim a new pass. See [verification results](koichiro-compiler-verification.md) for executed runs and [source scope](cpp-compiler-migration.md) for detailed restrictions. `go test -buildvcs=false ./tools/coverage-report -run TestCPPSourceProgress` checks catalog integrity and this generated document. Report collection creates no private cache; the outer Go command may use its normal build cache.\n\n")
	out.WriteString("| ID / planned goal | Status | Usable scope | Remaining | Evidence |\n| --- | --- | --- | --- | --- |\n")
	for _, r := range p.Capabilities {
		evidence := "None; pending"
		if len(r.Evidence) > 0 {
			var links []string
			for _, e := range r.Evidence {
				links = append(links, fmt.Sprintf("[%s](../%s)", e.Test, e.Path))
			}
			evidence = strings.Join(links, "; ")
		}
		fmt.Fprintf(&out, "| `%s`: %s | %s | %s | %s | %s |\n", r.ID, r.Goal, r.Status, r.Scope, r.Remaining, evidence)
	}
	return []byte(out.String()), nil
}
