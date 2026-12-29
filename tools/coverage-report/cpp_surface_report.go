package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type cppSurfaceRow struct {
	ID    string `json:"id"`
	Layer string `json:"layer"`
	CPP   string `json:"cppCounterpart"`
	// Retain the catalog-v4 wire key independently of the product's display name.
	Source         string            `json:"hakuryuForm"`
	Example        string            `json:"example,omitempty"`
	Acceptance     string            `json:"acceptance"`
	Parent         string            `json:"existingPlanGoal,omitempty"`
	Status         syntaxStatus      `json:"status"`
	CurrentScope   string            `json:"currentScope"`
	Remaining      string            `json:"remaining"`
	Implementation []string          `json:"implementation,omitempty"`
	Evidence       []backendEvidence `json:"evidence,omitempty"`
}

type cppSurfaceSummary struct {
	Layer       string `json:"layer"`
	Supported   int    `json:"supported"`
	Partial     int    `json:"partial"`
	Unsupported int    `json:"unsupported"`
}

type cppSurfaceReport struct {
	Version         int                  `json:"catalogVersion"`
	Metric          string               `json:"metric"`
	Fingerprint     string               `json:"goalFingerprint"`
	Excluded        []string             `json:"excluded"`
	Unenumerated    []string             `json:"notYetEnumerated"`
	Summary         []cppSurfaceSummary  `json:"summary"`
	SourcePlan      cppSourcePlanSummary `json:"sourcePlan"`
	PreviousCatalog *cppSurfaceBaseline  `json:"previousCatalog,omitempty"`
	Rows            []cppSurfaceRow      `json:"rows"`
	Milestones      milestoneReport      `json:"milestones"`
}

func collectCPPSurface(root string) (cppSurfaceReport, error) {
	parents := map[string]backendCapability{}
	sourceRows := cppSourceCatalog()
	for _, row := range sourceRows {
		parents[row.ID] = row
	}
	report := cppSurfaceReport{Version: cppSurfaceCatalogVersion,
		PreviousCatalog: cppSurfaceVersion13Baseline(),
		SourcePlan:      sourcePlanSummary(sourceRows),
		Metric:          "selected C and C++/Pomeranian surface correspondence, not language completeness or effort",
		Excluded:        []string{"JavaScript dynamic coercion/prototypes/eval", "ECMAScript/TypeScript specification compatibility", "Node.js/npm package or event-loop compatibility"},
		Unenumerated:    []string{"Per-declaration coverage and all normative requirements of C and C++"},
	}
	standards := standardMilestones()
	for _, spec := range cppSurfaceSpecs() {
		row := cppSurfaceRow{ID: spec.ID, Layer: spec.Layer, CPP: spec.CPP, Source: spec.Source, Acceptance: spec.Acceptance, Parent: spec.Parent, Status: syntaxUnsupported, CurrentScope: "Not implemented in the independent source frontend.", Remaining: spec.Remaining}
		if standards[spec.ID] != nil {
			row.CurrentScope = "No accepted mapping for the listed standard checks yet."
			row.Remaining = standards[spec.ID][0].goal + ". See the checklist for the full scope."
			connectCImportSurface(&row)
			connectConcurrencySurface(&row)
		}
		if !spec.Independent {
			parent, ok := parents[spec.Parent]
			if !ok {
				return report, fmt.Errorf("unknown surface parent: %s", spec.Parent)
			}
			row.Status, row.CurrentScope = parent.Status, parent.Scope
			row.Implementation, row.Evidence = parent.Implementation, parent.Evidence
		}
		if spec.ID == "is-finite" || spec.ID == "is-nan" || spec.ID == "is-infinite" || spec.ID == "sign-bit" {
			row.Status, row.CurrentScope = syntaxSupported, spec.Acceptance
			row.Implementation = []string{"frontend/cpp/floating_classification.cpp", "kir/floating_classification.go"}
			row.Evidence = floatingClassificationSourceEvidence()
		}
		connectLocalAliasSurface(&row)
		if row.ID == "inheritance" {
			row.Status, row.CurrentScope = syntaxPartial, classInheritanceScope
			row.Implementation, row.Evidence = classInheritanceEvidence()
		}
		if row.ID == "destructors" {
			row.Status = syntaxPartial
			row.CurrentScope = "Local scalar-field classes with a nonthrowing destructor. A guard observes the final fields and runs once on normal exit, return, loop jumps and handled unwinding."
			row.Implementation = []string{"frontend/cpp/classes.cpp", "frontend/cpp/class_destructors.cpp", "frontend/cpp/lower.cpp", "kir/deferred_calls.go", "kir/deferred_calls_emit.go"}
			row.Evidence = []backendEvidence{
				{"internal/cppfrontendtest/class_destructors_test.go", "TestCPPFrontendClassDestructors"},
				{"internal/cppfrontendtest/class_destructors_test.go", "TestCPPFrontendClassDestructorRejections"},
			}
		}
		row.Evidence = cppSurfaceEvidence(row.ID, row.Evidence)
		if row.ID == "fixed-arrays" {
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/range_loops_test.go", "TestCPPFrontendRangeLoopsDifferential"},
				backendEvidence{"internal/cppfrontendtest/indexed_range_test.go", "TestCPPFrontendIndexedRangeDifferential"})
		}
		if row.ID == "native-functions" {
			row.CurrentScope += " Source import c supports reviewed fixed and dynamic C buffers, optional fixed inputs, byte counts and checked strided reads and writes. One writable array variable can be lent to a synchronous integer-status call. A retained callback can copy scalar fields into a bounded queue. Local child handles can declare a parent lifetime."
			row.Implementation = append(row.Implementation, "internal/cppbindings/c_buffer_projection.go", "internal/cppbindings/c_buffer_layout.go",
				"internal/cppbindings/c_retained_queue.go", "internal/cppbindings/c_retained_emit.go", "kir/c_handle_scopes.go",
				"kir/c_functions.go", "kir/call_arguments_cpp.go", "kir/ownership_validate.go")
			row.Evidence = append([]backendEvidence{
				{"internal/cppfrontendtest/c_import_test.go", "TestCPPFrontendCImportDifferential"},
				{"internal/cppfrontendtest/c_retained_test.go", "TestCPPFrontendRetainedCQueue"},
				{"internal/cppfrontendtest/c_writable_test.go", "TestCPPFrontendCWritableBuffers"},
			}, row.Evidence...)
		}
		if row.ID == "enums" {
			row.Status = syntaxPartial
			row.CurrentScope = cppNativeEnumScope
			row.Implementation = []string{"frontend/cpp/native_enums.cpp", "frontend/cpp/source_type_exports.cpp", "kir/native_enums.go", "kir/native_objects.go", "kir/function_value.go", "kir/switch_validate.go", "frontend/cpp/dynamic_array_elements.cpp", "kir/dynamic_array_elements.go", "frontend/cpp/value_ordering.cpp", "kir/value_ordering.go", "kir/ordered_constraint.go", "frontend/cpp/map_types.cpp", "kir/map_key.go", "kir/map_emit.go", "internal/cppbindings/prelude.go", "internal/cppbindings/discovery_enums.go", "internal/cppbindings/discovery_classes.go"}
			row.Implementation = append(row.Implementation, "internal/cppbindings/automatic_enums.go", "internal/cppbindings/discovery_using_enums.go", "internal/cppbindings/discovery_using_enum_aliases.go", "internal/cppbindings/automatic_enum_identity.go", "frontend/cpp/source_imports.cpp", "kir/native_enum_members.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_class_signature_types.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_using_enum_signatures.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_using_enum_overloads.go")
			row.Implementation = append(row.Implementation, "frontend/cpp/overload_numeric.cpp", "frontend/cpp/switch_promotion.cpp")
			row.Evidence = cppNativeEnumEvidence()
			row.Remaining = "Source enum declarations, inferred enum bases, direct enum arithmetic, arbitrary enum/header discovery, native comparison overload contracts, retained enum references and public enum ABI."
		}
		if row.ID == "header-discovery" {
			row.Status = syntaxPartial
			row.CurrentScope = cppHeaderDiscoveryScope + cppClassDiscoveryScope + cppNativeScalarScope + cppEnumDiscoveryScope + cppEnumOperationsScope + cppNativeOwnerResultsScope + cppNativeObjectArgumentsScope + cppNativeConsumingArgumentsScope + cppNativeNestedClassesScope + cppNativeOperatorsScope + cppNativeFreeOperatorsScope + cppReviewedProjectScope
			row.Implementation = []string{"internal/cppbindings/discovery_clang.go", "internal/cppbindings/discovery_ast.go", "internal/cppbindings/discovery_classes.go", "internal/cppbindings/discovery_queries.go", "internal/cppbindings/discovery_types.go", "internal/cppbindings/discovery_generate.go", "tools/pomeranian-bindings/main.go"}
			row.Evidence = cppHeaderDiscoveryEvidence()
			row.Evidence = append(row.Evidence, cppClassDiscoveryEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeScalarEvidence()...)
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_enums.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_namespace_classes.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_inheritance.go", "kir/native_object_emit.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_class_using.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_class_using_base.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_inherited_constructors.go")
			row.Evidence = append(row.Evidence, cppEnumDiscoveryEvidence()...)
			row.Evidence = append(row.Evidence, cppEnumOperationsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeOwnerResultsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeObjectArgumentsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeConsumingArgumentsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeNestedClassesEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeOperatorsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeFreeOperatorsEvidence()...)
			row.CurrentScope += " Project-registered headers also resolve requested scalar free functions automatically during a normal build."
			row.CurrentScope += cppUsingFunctionScope + cppNamespaceAliasScope
			row.CurrentScope += cppAutomaticEnumScope
			row.CurrentScope += " Public enclosing namespace spellings resolve free functions and typedefs under inline C++ namespaces, with direct and inline overloads considered together."
			row.CurrentScope += " Live Clang discovery verifies computed noexcept for supported instance, free and static calls, including scalar conversion operators, native owners and reference copies. The generated adapters check that making the pointer nonthrowing preserves the selected declaration. Ordinary and inherited constructors check nonthrowing construction of the complete owner with the wrapper's actual argument categories."
			row.Implementation = append(row.Implementation, "internal/cppbindings/automatic.go", "internal/cppbindings/discovery_inline_namespaces.go", "internal/cppbindings/discovery_noexcept.go", "internal/sourcecompiler/automatic_imports.go", "frontend/cpp/source_imports.cpp")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_scalar_conversions.go", "kir/native_noexcept.go")
			row.Evidence = append([]backendEvidence{
				{"internal/cppfrontendtest/automatic_noexcept_imports_test.go", "TestCPPFrontendAutomaticComputedNoexceptImports"},
				{"internal/cppfrontendtest/computed_method_noexcept_test.go", "TestCPPFrontendComputedMethodNoexceptDiscovery"},
				{"internal/cppfrontendtest/computed_value_noexcept_test.go", "TestCPPFrontendComputedValueNoexceptDiscovery"},
				{"internal/cppfrontendtest/computed_conversion_noexcept_test.go", "TestCPPFrontendComputedConversionNoexceptDiscovery"},
				{"internal/cppfrontendtest/automatic_inline_imports_test.go", "TestCPPFrontendAutomaticInlineImports"},
			}, row.Evidence...)
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/automatic_imports_test.go", "TestCPPFrontendAutomaticScalarImports"})
			row.Evidence = append(row.Evidence, cppAutomaticEnumEvidence()...)
			row.Evidence = append(cppUsingFunctionEvidence(), row.Evidence...)
			row.Implementation = append(row.Implementation, "internal/cppbindings/automatic_enums.go", "internal/cppbindings/discovery_using_enums.go", "internal/cppbindings/discovery_using_enum_aliases.go", "internal/cppbindings/automatic_enum_identity.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_using_functions.go", "internal/cppbindings/discovery_using_function_ast.go")
			row.Implementation = append(row.Implementation, "kir/native_free_operators.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_operators.go", "kir/native_operator_names.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_owner_results.go", "internal/cppbindings/discovery_object_arguments.go", "internal/cppbindings/discovery_aliases.go", "internal/cppbindings/discovery_member_lookup.go")
			row.Remaining = "General headers, class layouts/inheritance/templates, pointers, mixed-linkage headers and reusable verified ownership/effect metadata."
		}
		if row.ID == "operator-overloads" {
			row.Status = syntaxPartial
			row.CurrentScope = cppClassOperatorsScope + cppNativeOperatorsScope + cppNativeFreeOperatorsScope
			row.Implementation = []string{"frontend/cpp/class_operators.cpp", "frontend/cpp/class_operators.hpp", "frontend/cpp/classes.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp"}
			row.Evidence = append(cppClassOperatorsEvidence(), cppNativeOperatorsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeFreeOperatorsEvidence()...)
			row.Implementation = append(row.Implementation, "kir/native_free_operators.go")
			row.Implementation = append(row.Implementation, "kir/native_operator_names.go", "kir/native_object_contracts.go", "internal/cppbindings/discovery_operators.go")
			row.Remaining = "Native infix/ADL/hidden-friend and enum-only operators, general conversions/ranking/reference results, automatic operator-template discovery, public source operator ABI and broader source operator declarations/signatures."
		}
		if row.ID == "namespaces" {
			row.Status = syntaxPartial
			row.CurrentScope = cppNamespaceDeclarationsScope
			row.Implementation = []string{"frontend/cpp/namespace_declarations.cpp", "frontend/cpp/namespace_declarations.hpp", "frontend/cpp/source_module_bindings.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/syntax.hpp", "frontend/cpp/constant_extents.cpp", "frontend/cpp/constant_extents.hpp", "frontend/cpp/namespace_lookup.cpp", "frontend/cpp/namespace_lookup.hpp", "frontend/cpp/namespace_aliases.cpp", "frontend/cpp/namespace_aliases.hpp", "frontend/cpp/namespace_data_tokens.cpp", "frontend/cpp/namespace_data_tokens.hpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/local_type_aliases.cpp"}
			row.Evidence = cppNamespaceDeclarationsEvidence()
			row.Remaining = "Namespace-local classes/imports, recursive alias member views, using declarations, namespace exports/objects, extension methods and direct public native namespace ABI."
		}
		if row.ID == "modules" {
			row.Remaining = "General resource/reference/source-class aliases, generic alias contracts, runtime namespace objects/computed access/shadowing, arbitrary default expressions/classes, public native templates/overload interfaces and package/initialization models; source type publication is not native public type ABI."
		}
		if row.ID == "atomics" {
			row.Status = syntaxPartial
			row.CurrentScope = "C++20 atomic_ref on mutable fixed-width integer and boolean bindings with default and explicit memory orders, expected-value write-back and target traits. The hosted Atomic<T> handle shares an atomic scalar across tasks and exposes checked wait and notification. The Linux x86_64 freestanding profile requires always-lock-free local storage and audits atomic ELF objects before publication."
			row.CurrentScope += " atomicIsLockFree returns the selected library's std::atomic_ref or std::atomic is_lock_free answer as a boolean; an empty Atomic handle stops the program. The atomicIsLockFreeChecked adapter reports an empty handle as {ok: false, value: false}."
			row.Implementation = []string{"frontend/cpp/atomic_operations.cpp", "frontend/cpp/shared_atomics.cpp", "kir/atomic_operations.go", "kir/shared_atomics.go", "kir/atomic_freestanding.go", "internal/sourcecompiler/freestanding.go", "internal/nativebuild/build.go"}
			row.Evidence = []backendEvidence{
				{"internal/cppfrontendtest/scalar_parity_test.go", "TestCPPFrontendAtomicLockFree"},
				{"internal/cppfrontendtest/freestanding_atomics_test.go", "TestCPPFrontendFreestandingAtomics"},
				{"internal/cppfrontendtest/atomic_ref_parity_test.go", "TestCPPFrontendAtomicRefParity"},
				{"internal/cppfrontendtest/atomic_ref_parity_test.go", "TestCPPFrontendAtomicRefRejections"},
				{"internal/cppfrontendtest/shared_atomics_test.go", "TestCPPFrontendSharedAtomics"},
				{"internal/cppfrontendtest/shared_atomics_test.go", "TestCPPFrontendSharedAtomicRejections"},
				{"internal/cppfrontendtest/atomic_integer_widths_test.go", "TestCPPFrontendAtomicIntegerWidthsAndTraits"},
				{"internal/cppfrontendtest/atomic_integer_widths_test.go", "TestCPPFrontendAtomicIntegerWidthsAndTraitRejections"},
				{"internal/cppfrontendtest/atomic_compare_exchange_test.go", "TestCPPFrontendAtomicCompareExchangeAndFences"},
				{"internal/cppfrontendtest/atomic_compare_exchange_test.go", "TestCPPFrontendAtomicCompareExchangeAndFenceRejections"},
				{"internal/cppfrontendtest/atomic_operations_test.go", "TestCPPFrontendAtomicOperations"},
				{"internal/cppfrontendtest/atomic_operations_test.go", "TestCPPFrontendAtomicRejections"},
			}
		}
		if row.ID == "layout" {
			row.CurrentScope += " Native scalar unions also expose named member offsets through C++ offsetof, and bitCast can read a valid one-byte boolean representation."
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/native_union_members_test.go", "TestCPPFrontendNativeUnionMembers"})
			row.CurrentScope += " Native structs expose target size, alignment and member offsets in declaration order. Constant indices in offset paths can select native array rows, elements and fields of aggregate elements, including in static assertions."
			row.CurrentScope += " Standalone fixed arrays and fixed array fields in value records also support constant-index offset paths. The target verifies contiguous storage without container padding before calculating strides."
			row.CurrentScope += " Native struct, union and field alignas accept numeric constant expressions or direct alignOf queries for scalars, native aggregates and supported fixed arrays. The target checks alignment, including imported type providers and layout dependencies between structs and unions."
			row.CurrentScope += " Repeated alignas clauses combine numeric and type requests, select the strongest nonzero alignment and validate each clause."
			row.CurrentScope += " Hosted alignment requests can refer to scoped native enum types, arrays of those enums and transitive native aggregate alignment providers."
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/native_enum_aggregates_test.go", "TestCPPFrontendNativeEnumAlignmentDependency"})
			row.CurrentScope += " Native bitCast reinterprets padding-free integer structs, fixed-width integers and fixed integer arrays of equal native size. This includes multidimensional arrays, arrays of native structs and casts between different shapes. The target compiler checks size and representation in hosted and Linux x86_64 freestanding builds."
			row.CurrentScope += " By-value packed C header records check C size, alignment and addressable member offsets against the native C++ adapter before execution."
			row.Remaining = "General C++ class and aggregate imports, other aggregate representations, pointer bit casts and broader cross-target evidence."
			row.CurrentScope += " The Linux x86_64 freestanding profile admits these layout queries for native integer and boolean aggregates within the configured array and record limits."
			row.Implementation = append(row.Implementation, "internal/sourcecompiler/freestanding_native_structs.go", "frontend/cpp/constant_extents.cpp", "kir/native_struct_alignment.go", "frontend/cpp/aggregate_bit_cast.cpp", "kir/aggregate_bit_cast.go", "kir/freestanding_aggregate_memory.go", "kir/layout_offset.go")
			row.Evidence = append([]backendEvidence{
				{"internal/cppfrontendtest/c_packed_records_test.go", "TestCPPFrontendCPackedRecordLayouts"},
				{"internal/cppfrontendtest/fixed_array_offsets_test.go", "TestCPPFrontendFixedArrayOffsets"},
				{"internal/cppfrontendtest/fixed_array_offsets_test.go", "TestCPPFrontendFixedArrayOffsetRejections"},
				{"internal/cppfrontendtest/native_struct_multiple_alignments_test.go", "TestCPPFrontendNativeStructMultipleAlignments"},
				{"internal/cppfrontendtest/native_struct_multiple_alignments_test.go", "TestCPPFrontendNativeStructMultipleAlignmentRejections"},
				{"internal/cppfrontendtest/native_struct_type_alignment_test.go", "TestCPPFrontendNativeStructTypeAlignment"},
				{"internal/cppfrontendtest/native_struct_type_alignment_test.go", "TestCPPFrontendNativeStructTypeAlignmentRejections"},
				{"internal/cppfrontendtest/aggregate_bit_cast_test.go", "TestCPPFrontendAggregateBitCast"},
				{"internal/cppfrontendtest/aggregate_bit_cast_test.go", "TestCPPFrontendAggregateBitCastRejections"},
				{"internal/cppfrontendtest/native_struct_bit_cast_test.go", "TestCPPFrontendNativeStructBitCast"},
				{"internal/cppfrontendtest/native_struct_bit_cast_test.go", "TestCPPFrontendNativeStructBitCastRejections"},
				{"internal/cppfrontendtest/native_struct_alignment_test.go", "TestCPPFrontendNativeStructAlignment"},
				{"internal/cppfrontendtest/freestanding_native_layout_test.go", "TestCPPFrontendFreestandingNativeLayout"},
				{"internal/cppfrontendtest/native_indexed_offsets_test.go", "TestCPPFrontendNativeIndexedOffsets"},
				{"internal/cppfrontendtest/native_indexed_offsets_test.go", "TestCPPFrontendNativeIndexedOffsetRejections"},
			}, row.Evidence...)
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/native_struct_layout_test.go", "TestCPPFrontendNativeStructLayout"},
				backendEvidence{"internal/cppfrontendtest/native_struct_members_test.go", "TestCPPFrontendNativeStructMembers"},
				backendEvidence{"internal/cppfrontendtest/native_struct_arrays_test.go", "TestCPPFrontendNativeStructArrays"})
		}
		if row.ID == "records" {
			row.CurrentScope += " A named struct declaration produces a native C++ aggregate with ordered scalar and nested native struct members, contextual aggregate initialization, copy and named member access. Fixed arrays of scalars or native structs use C++ array storage, nested partial aggregate initialization and an independent check per subscript. Struct elements support field access and replacement. Direct source calls pass and return these structs by value, including a type exported to other source modules."
			row.CurrentScope += " The Linux x86_64 freestanding profile supports bounded native struct values with fixed-width integer and boolean members. The public build audits the ELF object before publishing it."
			row.CurrentScope += " Numeric fields and fully indexed array elements support compound assignment and statement increment/decrement with checked indices and single evaluation."
			row.CurrentScope += " Native array members and partially indexed rows expose the current extent through length, including in the freestanding profile."
			row.CurrentScope += " Hosted standalone fixed arrays of native structs are std::array values with checked indexed writes, length and direct by-value parameters and results. Source modules can share the fixed array alias."
			row.CurrentScope += " Freestanding standalone arrays of plain integer and boolean structs use the same value shape, bounded by array slots and expanded field units. Their checked indexes require no exception runtime on the audited target."
			row.CurrentScope += " Native structs preserve explicit type and member alignment across source-module type imports, local copies and internal signatures."
			row.CurrentScope += " Hosted fields and inline fixed arrays can store scoped native enum values with the exact declared C++ type."
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/native_enum_aggregates_test.go", "TestCPPFrontendNativeEnumAggregates"})
			row.CurrentScope += " Private direct calls can borrow native structs and nested fields via mutable or read-only references and single-object pointers."
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/struct_aliases_test.go", "TestCPPFrontendStructAliases"})
			row.Implementation = append(row.Implementation, "frontend/cpp/local_aliases.cpp", "kir/cpp_alias_parameters.go")
			row.Remaining = "Foreign and packed layouts, union or owning members, reference returns and external ABI signatures for native structs."
			row.Implementation = append(row.Implementation, "frontend/cpp/native_structs.cpp", "frontend/cpp/source_type_exports.cpp", "kir/native_structs.go", "kir/native_struct_flow.go", "kir/native_aggregates_emit.go", "kir/native_struct_arrays.go")
			row.Implementation = append(row.Implementation, "internal/sourcecompiler/freestanding_native_structs.go", "kir/freestanding_aggregate_memory.go", "internal/nativebuild/build.go")
			row.Implementation = append(row.Implementation, "kir/fixed_array_access_cpp.go", "kir/native_struct_alignment.go")
			row.Evidence = append([]backendEvidence{
				{"internal/cppfrontendtest/freestanding_native_struct_array_test.go", "TestCPPFrontendFreestandingNativeStructArrays"},
				{"internal/cppfrontendtest/native_struct_array_values_test.go", "TestCPPFrontendNativeStructArrayValues"},
				{"internal/cppfrontendtest/native_struct_array_values_test.go", "TestCPPFrontendNativeStructArrayValueRejections"},
				{"internal/cppfrontendtest/native_struct_array_length_test.go", "TestCPPFrontendNativeStructArrayLength"},
				{"internal/cppfrontendtest/native_struct_array_length_test.go", "TestCPPFrontendNativeStructArrayLengthRejections"},
				{"internal/cppfrontendtest/native_struct_updates_test.go", "TestCPPFrontendNativeStructUpdates"},
				{"internal/cppfrontendtest/native_struct_updates_test.go", "TestCPPFrontendNativeStructUpdateRejections"},
				{"internal/cppfrontendtest/freestanding_native_struct_test.go", "TestCPPFrontendFreestandingNativeStructValues"},
				{"internal/cppfrontendtest/native_struct_elements_test.go", "TestCPPFrontendNativeStructElements"},
				{"internal/cppfrontendtest/native_struct_elements_test.go", "TestCPPFrontendNativeStructElementRejections"},
				{"internal/cppfrontendtest/native_struct_matrices_test.go", "TestCPPFrontendNativeStructMatrices"},
				{"internal/cppfrontendtest/native_struct_matrices_test.go", "TestCPPFrontendNativeStructMatrixRejections"},
				{"internal/cppfrontendtest/native_struct_arrays_test.go", "TestCPPFrontendNativeStructArrays"},
				{"internal/cppfrontendtest/native_struct_arrays_test.go", "TestCPPFrontendNativeStructArrayRejections"},
				{"internal/cppfrontendtest/native_struct_members_test.go", "TestCPPFrontendNativeStructMembers"},
				{"internal/cppfrontendtest/native_struct_members_test.go", "TestCPPFrontendNativeStructMemberRejections"},
				{"internal/cppfrontendtest/native_struct_signatures_test.go", "TestCPPFrontendNativeStructSignatures"},
				{"internal/cppfrontendtest/native_struct_signatures_test.go", "TestCPPFrontendNativeStructSignatureRejections"},
				{"internal/cppfrontendtest/native_struct_layout_test.go", "TestCPPFrontendNativeStructLayout"},
				{"internal/cppfrontendtest/native_struct_layout_test.go", "TestCPPFrontendNativeStructRejections"},
			}, row.Evidence...)
		}
		if row.ID == "mmio" {
			row.Status = syntaxPartial
			row.CurrentScope = "Fixed-address volatile reads and writes with explicit unsigned widths on the Linux x86_64 freestanding object profile. Configured Koichiro verifies each generated C access against the explicitly accepted register map before compilation. The combined ELF object is audited before publication."
			row.Implementation = []string{"frontend/cpp/mmio.cpp", "kir/mmio.go", "internal/sourcecompiler/mmio.go", "internal/mmiogate/verify.go", "internal/nativebuild/mmio.go"}
			row.Evidence = []backendEvidence{
				{"internal/cppfrontendtest/mmio_test.go", "TestCPPFrontendFreestandingMMIO"},
				{"internal/cppfrontendtest/mmio_test.go", "TestCPPFrontendMMIORejections"},
			}
		}
		if row.ID == "tagged-unions" {
			row.Status = syntaxPartial
			row.CurrentScope = "Two concrete fixed-width integer or boolean alternatives use a native C++ union and a discriminator. Value construction and copying preserve the active member. Guarded reads return a scalar result with a presence flag and require Koichiro tagged-union verification."
			row.Implementation = []string{"frontend/cpp/tagged_unions.cpp", "kir/tagged_unions.go", "internal/koichirogate/variant.go"}
			row.Evidence = []backendEvidence{
				{"internal/cppfrontendtest/tagged_unions_test.go", "TestCPPFrontendFreestandingTaggedUnions"},
				{"internal/cppfrontendtest/tagged_unions_test.go", "TestCPPFrontendTaggedUnionRejections"},
			}
		}
		if row.ID == "unions" {
			row.Status = syntaxPartial
			row.CurrentScope = "Named fixed-width integer and boolean members of local native C++ unions in declared order, plus float32 and float64 in the hosted IEEE profile. Omitted initializers, empty braces, named initialization, member reads and member assignment lower directly to C++ without a discriminator. KIR checks active-member facts before Koichiro and native compilation."
			row.CurrentScope += " Union and member alignas clauses accept numeric and type providers. Source type imports preserve the layout."
			row.CurrentScope += " Same-type local copy initialization and assignment transfer a proven active member with scalar lowering."
			row.CurrentScope += " Loop, switch and exception regions preserve incoming active members when the region cannot change them."
			row.CurrentScope += " Active members can change at if and switch branches and be proven at the continuation. Switch analysis includes explicit breaks, case fallthrough, direct entry and the no-match path."
			row.CurrentScope += " Hosted source throws and throwing calls transfer their active-member facts to catch handlers. Normal and handled continuations are joined, including nested rethrows."
			row.CurrentScope += " Loop-header facts converge across initial entry, normal backedges and continues. Condition-false and explicit break exits join independently."
			row.CurrentScope += " Direct numeric member compound assignments and statement increments and decrements reuse scalar operators and require a proven active member. Boolean logical updates short-circuit."
			row.CurrentScope += " Local hosted unions also support members of scoped native enum types, including nominal assignment, zero value initialization and active-member copies."
			row.Remaining = "Foreign C++ union imports, public union ABI, nontrivial members, predicate-dependent active-member proofs and user-defined destruction."
			row.Implementation = []string{"frontend/cpp/native_unions.cpp", "kir/native_unions.go", "kir/native_union_flow.go", "kir/native_union_switch.go", "kir/native_union_exceptions.go", "kir/native_union_loops.go", "kir/native_union_copy.go", "kir/native_aggregates_emit.go"}
			row.Evidence = []backendEvidence{
				{"internal/cppfrontendtest/native_enum_aggregates_test.go", "TestCPPFrontendNativeEnumAggregateRejections"},
				{"internal/cppfrontendtest/native_union_updates_test.go", "TestCPPFrontendNativeUnionUpdates"},
				{"internal/cppfrontendtest/native_union_updates_test.go", "TestCPPFrontendNativeUnionUpdateRejections"},
				{"internal/cppfrontendtest/native_union_loops_test.go", "TestCPPFrontendNativeUnionLoopJoins"},
				{"internal/cppfrontendtest/native_union_loops_test.go", "TestCPPFrontendNativeUnionLoopJoinRejections"},
				{"internal/cppfrontendtest/native_union_exceptions_test.go", "TestCPPFrontendNativeUnionExceptionJoins"},
				{"internal/cppfrontendtest/native_union_exceptions_test.go", "TestCPPFrontendNativeUnionExceptionJoinRejections"},
				{"internal/cppfrontendtest/native_union_switch_test.go", "TestCPPFrontendNativeUnionSwitchJoins"},
				{"internal/cppfrontendtest/native_union_switch_test.go", "TestCPPFrontendNativeUnionSwitchJoinRejections"},
				{"internal/cppfrontendtest/native_union_region_test.go", "TestCPPFrontendNativeUnionRegions"},
				{"internal/cppfrontendtest/native_union_region_test.go", "TestCPPFrontendNativeUnionRegionRejections"},
				{"internal/cppfrontendtest/native_union_floating_test.go", "TestCPPFrontendNativeUnionFloating"},
				{"internal/cppfrontendtest/native_union_floating_test.go", "TestCPPFrontendNativeUnionFloatingProfile"},
				{"internal/cppfrontendtest/native_union_copy_test.go", "TestCPPFrontendNativeUnionCopy"},
				{"internal/cppfrontendtest/native_union_copy_test.go", "TestCPPFrontendNativeUnionCopyRejections"},
				{"internal/cppfrontendtest/native_union_alignment_test.go", "TestCPPFrontendNativeUnionAlignment"},
				{"internal/cppfrontendtest/native_union_alignment_test.go", "TestCPPFrontendNativeUnionAlignmentRejections"},
				{"internal/cppfrontendtest/native_union_members_test.go", "TestCPPFrontendNativeUnionMembers"},
			}
		}
		if row.ID == "if-else" || row.ID == "loops" {
			row.CurrentScope += " A source class with operator as(): boolean can be tested directly in a condition."
			row.Implementation = append(row.Implementation, "frontend/cpp/class_operators.cpp")
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/class_conversion_test.go", "TestCPPFrontendClassBooleanContexts"})
		}
		switch row.ID {
		case "overloads":
			row.CurrentScope += " Fixed-arity source overloads rank exact scalar matches, integer and floating promotions, then ordinary numeric conversions. The selected candidate must dominate every alternative across all arguments."
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/overload_numeric_test.go", "TestCPPFrontendOverloadPromotions"})
			row.Implementation = append(row.Implementation, "frontend/cpp/overload_numeric.cpp", "frontend/cpp/overload_selection.cpp")
			row.Remaining = "User-defined conversions, reference binding ranks, variadic ranking and native overload discovery."
		case "if-else":
			row.Remaining = "General owner/alias joins and contextual conversions for pointers."
		case "loops":
			row.Evidence = append(row.Evidence,
				backendEvidence{"internal/cppfrontendtest/do_loop_test.go", "TestCPPFrontendDoLoopDifferential"},
				backendEvidence{"internal/cppfrontendtest/labeled_loops_test.go", "TestCPPFrontendLabeledLoopsDifferential"})
			row.Remaining = "Path-dependent ownership weakening across iterations, pointer conditions, native iterators and non-loop labels."
			row.Implementation = append(row.Implementation, "kir/loop_ownership_flow.go", "kir/validate_statements.go")
		case "switch":
			row.CurrentScope += " Boolean and 8/16-bit subjects promote to 32-bit int. Integer case constants are range-checked and deduplicated after conversion. Fixed-base unscoped enum subjects and labels use their promoted integer types."
			row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/scalar_parity_test.go", "TestCPPFrontendSwitchPromotions"},
				backendEvidence{"internal/cppfrontendtest/unscoped_enums_test.go", "TestCPPFrontendUnscopedEnums"})
			row.Implementation = append(row.Implementation, "frontend/cpp/switch_promotion.cpp", "frontend/cpp/check.cpp")
			row.Remaining = "Class conversions to switchable values and the full C++ switch domain."
			row.Implementation = append(row.Implementation, "kir/borrow_switch.go", "kir/switch_ownership_flow.go", "kir/switch_emit_cpp.go", "kir/switch_dispatch_cpp.go")
		}
		if row.ID == "loops" || row.ID == "switch" || row.ID == "tasks" {
			row.Implementation = append(row.Implementation, "kir/control_values.go", "kir/task_workers.go")
		}
		report.Rows = append(report.Rows, row)
	}
	if err := validateCPPSurface(root, report.Rows); err != nil {
		return report, err
	}
	milestones, err := collectMilestones(root, report.Rows)
	if err != nil {
		return report, err
	}
	report.Milestones = milestones
	report.Fingerprint = cppSurfaceFingerprint(report.Rows)
	for _, layer := range []string{"low-level", "high-level"} {
		s := cppSurfaceSummary{Layer: layer}
		for _, row := range report.Rows {
			if row.Layer != layer {
				continue
			}
			switch row.Status {
			case syntaxSupported:
				s.Supported++
			case syntaxPartial:
				s.Partial++
			case syntaxUnsupported:
				s.Unsupported++
			}
		}
		report.Summary = append(report.Summary, s)
	}
	return report, nil
}

// Show a directly relevant test first instead of a broad parent's first test
// (for example trailing commas cannot demonstrate overload resolution).
func cppSurfaceEvidence(id string, inherited []backendEvidence) []backendEvidence {
	preferred := map[string]backendEvidence{
		"if-else":             numericConditionEvidence()[0],
		"loops":               numericConditionEvidence()[0],
		"switch":              taskControlEvidence()[0],
		"tasks":               taskControlEvidence()[0],
		"functions":           {"internal/cppfrontendtest/calls_test.go", "TestCPPFrontendCallsDifferential"},
		"overloads":           {"internal/cppfrontendtest/function_overloads_test.go", "TestCPPFrontendFunctionOverloadsDifferential"},
		"lambda-environments": {"internal/cppfrontendtest/immediate_captures_test.go", "TestCPPFrontendImmediateCapturesDifferential"},
		"classes":             {"internal/cppfrontendtest/classes_test.go", "TestCPPFrontendClassesDifferential"},
		"array-algorithms":    {"internal/cppfrontendtest/array_algorithms_test.go", "TestCPPFrontendArrayAlgorithmsDifferential"},
		"compile-time":        {"internal/cppfrontendtest/constant_expressions_test.go", "TestCPPFrontendConstantExpressionsDifferential"},
	}
	first, ok := preferred[id]
	if !ok {
		return inherited
	}
	evidence := []backendEvidence{first}
	for _, e := range inherited {
		if e != first {
			evidence = append(evidence, e)
		}
	}
	return evidence
}

func validateCPPSurface(root string, rows []cppSurfaceRow) error {
	var validation []backendCapability
	for _, row := range rows {
		if (row.Layer != "low-level" && row.Layer != "high-level") || strings.TrimSpace(row.CPP) == "" || strings.TrimSpace(row.Source) == "" || strings.TrimSpace(row.Acceptance) == "" {
			return fmt.Errorf("invalid surface mapping: %s", row.ID)
		}
		for _, e := range row.Evidence {
			if !strings.HasPrefix(e.Path, "internal/cppfrontendtest/") {
				return fmt.Errorf("surface mapping requires independent source evidence: %s", row.ID)
			}
		}
		validation = append(validation, backendCapability{ID: row.ID, Goal: row.Acceptance, Status: row.Status, Scope: row.CurrentScope, Remaining: row.Remaining, SourceStatus: syntaxUnsupported, Implementation: row.Implementation, Evidence: row.Evidence})
	}
	return validateBackendCatalog(root, validation)
}

func cppSurfaceFingerprint(rows []cppSurfaceRow) string {
	var goals [][5]string
	for _, row := range rows {
		goals = append(goals, [5]string{row.ID, row.Layer, row.CPP, row.Source, row.Acceptance})
	}
	data, _ := json.Marshal(goals)
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func formatCPPSurface(format string, report cppSurfaceReport) ([]byte, error) {
	if format == "json" {
		return json.MarshalIndent(report, "", "  ")
	}
	if format != "markdown" {
		return nil, fmt.Errorf("unsupported surface format: %s", format)
	}
	var out strings.Builder
	out.WriteString("# C, C++ and Pomeranian surface correspondence\n\n")
	fmt.Fprintf(&out, "[Feature checklist](cpp-feature-milestones.md) · Low-level **%d/%d** · High-level **%d/%d**. Counts refer to selected milestones within families.\n\n",
		report.Milestones.Layers["low-level"].Done, report.Milestones.Layers["low-level"].Total,
		report.Milestones.Layers["high-level"].Done, report.Milestones.Layers["high-level"].Total)
	fmt.Fprintf(&out, "Catalog version: **%d**. Generated by `go run -buildvcs=false ./tools/coverage-report -surface-only`; add `-format=json` for full scope, implementation and evidence records.\n\n", report.Version)
	out.WriteString("C++ is the semantic foundation. The Pomeranian column describes TS-like static syntax or managed APIs, not TypeScript compatibility. Low-level rows target preservation of native distinctions; high-level rows target automatic storage/lifetime management and usable safe interfaces. `Not specified` is pending design, not accepted syntax.\n\n")
	writeStandardSummary(&out, report.Milestones, "cpp-feature-milestones.md")
	out.WriteString("## Compatibility requirements not adopted\n\n")
	for _, excluded := range report.Excluded {
		fmt.Fprintf(&out, "- %s.\n", excluded)
	}
	out.WriteString("\nThese are not a blanket exclusion of TS-like syntax or useful typed APIs. Individual static syntax and API additions are evaluated against the C++ foundation and automatic-management policy.\n\n## Not yet exhaustively enumerated\n\n")
	for _, scope := range report.Unenumerated {
		fmt.Fprintf(&out, "- %s.\n", scope)
	}
	out.WriteString("\nNative header discovery has bounded profiles for free functions, fixed-base enums and class operations. General header and template discovery remain open.\n")
	out.WriteString("C imports support checked strided reads and writes, retained event queues and scoped handle dependencies. See [C import verification](verification/c-import-projections.md).\n")
	out.WriteString("\n## Progress accounting\n\n")
	out.WriteString("Two independent inventories are shown below. The original source capability plan covers broad first-use goals; the native correspondence inventory separates C++ families and managed APIs in more detail. Their denominators and acceptance goals differ. Completing first-use reach in the source plan does not complete first-use reach in the low-level correspondence rows.\n\n")
	out.WriteString("| Inventory | Usable scope / its own total | Closed goals | Partial goals | Pending goals |\n| --- | ---: | ---: | ---: | ---: |\n")
	p := report.SourcePlan
	fmt.Fprintf(&out, "| [Original source capability plan](cpp-source-progress.md), version %d | %d / %d | %d | %d | %d |\n", p.CatalogVersion, p.Usable, p.Total, p.Supported, p.Partial, p.Pending)
	for _, s := range report.Summary {
		total := s.Supported + s.Partial + s.Unsupported
		fmt.Fprintf(&out, "| Selected C/C++ correspondence: %s, version %d | %d / %d | %d | %d | %d |\n", s.Layer, report.Version, s.Supported+s.Partial, total, s.Supported, s.Partial, s.Unsupported)
	}
	out.WriteString("\nThe original 37 low-level families each have an executable subset. The two inventories measure different goals. Local base references have a statically known derived type. General runtime polymorphism and native class ABI compatibility remain open.\n\n")
	out.WriteString("`supported` closes only the explicit row acceptance goal; `partial` has an executable source-to-C++ subset; `unsupported` has no accepted independent-source slice for that row. References are checked for existing implementation files and Go test declarations; collecting this report does not execute those tests or assert a new pass. See [executed verification](koichiro-compiler-verification.md).\n\n")
	out.WriteString("Rows have unequal scope and effort. Do not average or sum them into overall completion, C++ syntax coverage or API-size-weighted progress. The old mixed 48-goal report remains separate. Break a large partial row into versioned, testable acceptance milestones before reporting a percentage within it; do not assign an invented fractional score to `partial`. Four completed float-classification rows are four bounded binary32/binary64 APIs, not all of `<cmath>`.\n\n")
	if previous := report.PreviousCatalog; previous != nil {
		fmt.Fprintf(&out, "Previous correspondence catalog: version %d, %d rows, goal fingerprint `%s`. Version 14 adds C and C++ language and library checks while retaining earlier goals.\n\n", previous.Version, previous.Total, previous.Fingerprint)
		for _, before := range previous.Summary {
			for _, after := range report.Summary {
				if before.Layer != after.Layer {
					continue
				}
				fmt.Fprintf(&out, "%s first-use comparison: %d / %d previously; %d / %d currently. These counts belong to the correspondence inventory.\n\n", after.Layer, before.Supported+before.Partial, before.Supported+before.Partial+before.Unsupported, after.Supported+after.Partial, after.Supported+after.Partial+after.Unsupported)
			}
		}
	}
	fmt.Fprintf(&out, "Goal fingerprint: `%s`. Preserve IDs/acceptance goals within version %d. Additions or goal changes require a new catalog version and comparison baseline, not a silent denominator change.\n", report.Fingerprint, report.Version)
	for _, layer := range []string{"low-level", "high-level"} {
		fmt.Fprintf(&out, "\n## %s\n\n", layer)
		out.WriteString("| ID / C or C++ counterpart | Pomeranian expression | Status | Remaining / limits | Evidence |\n| --- | --- | --- | --- | --- |\n")
		for _, row := range report.Rows {
			if row.Layer != layer {
				continue
			}
			evidence := fmt.Sprintf("[Open checks](cpp-feature-milestones.md#%s)", row.ID)
			if len(row.Evidence) > 0 {
				e := row.Evidence[0]
				evidence = fmt.Sprintf("[%s](../%s)", e.Test, e.Path)
			}
			form := row.Source
			if row.Example != "" {
				form = row.Example
			}
			remaining := row.Remaining
			if remaining == "" {
				remaining = "Closed for: " + row.Acceptance
			}
			fmt.Fprintf(&out, "| `%s`: %s | `%s` | %s | %s | %s |\n", row.ID, surfaceCell(row.CPP), surfaceCell(form), row.Status, surfaceCell(remaining), evidence)
		}
	}
	out.WriteString("\nDetailed current scopes remain in [source progress](cpp-source-progress.md), referenced by `existingPlanGoal` in JSON. The [memory policy](memory-management.md) covers programmer-controlled lifetimes and resource management inside high-level APIs. Both require Koichiro checks.\n")
	return []byte(out.String()), nil
}

func surfaceCell(s string) string {
	return strings.NewReplacer("|", "\\|", "\n", " ", "`", "'").Replace(s)
}
