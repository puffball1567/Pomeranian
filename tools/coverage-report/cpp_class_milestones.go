package main

// Version 1 separates usable value-class delivery from class identity/lifetime
// and native interoperability work. It does not alter the 48-goal denominator.
func cppClassMilestones() []backendCapability {
	specs := []struct{ id, goal, file, test, impl string }{
		{"class-nominal-fields", "Typed source class fields with nominal identity, forward resolution and composed storage guards.", "classes_validation_test.go", "TestCPPFrontendClassesRejections", "classes.cpp"},
		{"class-field-construction", "Generated field-order new construction with typed trailing defaults and transparent class aliases.", "classes_test.go", "TestCPPFrontendClassesSyntaxDifferential", "classes.cpp"},
		{"class-value-methods", "Read-only by-value receiver methods, checked defaults, member-call chaining and bound receiver snapshots.", "classes_test.go", "TestCPPFrontendClassesDifferential", "class_types.cpp"},
		{"class-custom-constructors", "User constructor bodies with complete initialization on every accepted path.", "", "", ""},
		{"class-shared-identity", "Automatically managed shared/reference object identity with checked lifetime and mutation.", "", "", ""},
		{"class-inheritance", "Checked base/derived construction, conversions and virtual dispatch.", "", "", ""},
		{"class-native-interop", "Native C++ class construction, methods, ownership and destruction under checked contracts.", "", "", ""},
		{"class-public-nominal-api", "Native public C++ class identity and headers preserved across separately compiled boundaries.", "", "", ""},
	}
	rows := make([]backendCapability, 0, len(specs))
	for _, s := range specs {
		r := pendingBackend(s.id, s.goal)
		if s.test != "" {
			r.Status, r.SourceStatus = syntaxSupported, syntaxSupported
			r.Scope, r.Remaining = s.goal, ""
			r.Implementation = []string{"frontend/cpp/" + s.impl}
			r.Evidence = []backendEvidence{{"internal/cppfrontendtest/" + s.file, s.test}}
		}
		rows = append(rows, r)
	}
	rows[3].Status, rows[3].SourceStatus = syntaxPartial, syntaxPartial
	rows[3].Scope = "Typed explicit constructors initialize required whole fields at the outermost level or through complete decision trees with the same fresh field set. Leaves support local calculations, const/TDZ/shadow checks, calls, ordered field dependencies and subsequent updates. Calculations can precede further complete nested groups with disjoint fresh fields; local-only branches/blocks and while/for loops with break/continue preserve lexical mutations. Loops may update initialized fields but cannot first-initialize fields. Private immediate functions receive unchanged initialized outer values and lexical captures as read-only snapshots without changing user closure rules. Written incoming fields instead use mutable value parameters whose updated results are adopted with the newly initialized fields. Field defaults precede the body; pre-initialization reads/escapes are rejected and complete returns after initialization joins require all fields initialized. Owning values use automatic lifetime."
	rows[3].Scope += " Explicit constructor overloads select exact argument types and accepted arities, apply each selected body's defaults, and keep private initialization helpers unique across overloads."
	rows[3].Scope += " Non-fallthrough if arms, lexical blocks and switch cases may first-initialize branch-local fields and complete the whole constructor with bare returns; independent path states prevent sibling or following reads from treating those fields as initialized. Completing paths preserve outer-local updates and skip all later constructor actions."
	rows[3].Scope += " Mixed completing/continuing if arms normalize to a single reached guard and a scoped continuation in either direction. Continuing arms use existing fresh-field groups, including subsets completed by later outer assignments; fully initialized-field and ordinary lexical-local updates retain normal scopes. Conditions and short-circuit effects run once, and branch-local shadowing/TDZs never escape into the tail."
	rows[3].Scope += " Fresh initialization groups can also update already initialized strings, arrays, records, fixed-width scalars and callbacks, including nested groups and mixed completion continuations. The old-field write set may differ between arms; untouched incoming values are retained, dependencies observe reached updates and source effects stay ordered."
	rows[3].Scope += " Complete switches with a default initialize the same fresh field set on each case-entry path, including empty labels, nonempty fallthrough, default-first/middle searches, terminal block/if breaks, nested switches and scoped initializers. Subject and runtime labels retain one-time/lazy evaluation; written existing values return with fresh values. Case expansion is bounded to 64 entries and 4096 statements."
	rows[3].Scope += " Leading this(...) delegates through constructor overloads and defaults for copyable fields, including strings, fixed and dynamic arrays, nested records and value classes. Delegating bodies run after the target initializes the object, and cycles are rejected."
	rows[3].Remaining = "General continuing control-flow first initialization, partial or conditional-escape switch initialization, mixed constructor-return/continuing switch paths, ordinary lexical-local writes across private initialization helpers and delegation with move-only fields, nested source destructors or throwing construction."
	rows[3].Scope += cppRestConstructionScope
	rows[3].Implementation = []string{"frontend/cpp/class_constructors.cpp", "frontend/cpp/class_initialization.cpp", "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/class_continuations.cpp", "frontend/cpp/class_switch_initialization.cpp", "frontend/cpp/classes.cpp"}
	rows[3].Evidence = []backendEvidence{
		{"internal/cppfrontendtest/rest_construction_test.go", "TestCPPFrontendRestConstruction"},
		{"internal/cppfrontendtest/class_constructors_test.go", "TestCPPFrontendClassConstructorsDifferential"},
		{"internal/cppfrontendtest/class_constructors_validation_test.go", "TestCPPFrontendClassConstructorsRejections"},
		{"internal/cppfrontendtest/class_constructors_library_test.go", "TestCPPFrontendClassConstructorsLibrary"},
		{"internal/cppfrontendtest/class_constructor_delegation_test.go", "TestCPPFrontendClassConstructorDelegation"},
		{"internal/cppfrontendtest/class_constructor_delegation_test.go", "TestCPPFrontendClassConstructorDelegationValues"},
		{"internal/cppfrontendtest/class_constructor_delegation_test.go", "TestCPPFrontendClassConstructorDelegationRejections"},
		{"internal/cppfrontendtest/class_initialization_test.go", "TestCPPFrontendClassInitializationDifferential"},
		{"internal/cppfrontendtest/class_initialization_validation_test.go", "TestCPPFrontendClassInitializationRejections"},
		{"internal/cppfrontendtest/class_initialization_effects_test.go", "TestCPPFrontendClassInitializationNativeEffects"},
		{"internal/cppfrontendtest/class_initialization_library_test.go", "TestCPPFrontendClassInitializationLibrary"},
		{"internal/cppfrontendtest/constructor_leaves_test.go", "TestCPPFrontendConstructorLeavesDifferential"},
		{"internal/cppfrontendtest/constructor_leaves_validation_test.go", "TestCPPFrontendConstructorLeavesRejections"},
		{"internal/cppfrontendtest/constructor_leaves_effects_test.go", "TestCPPFrontendConstructorLeavesNativeEffects"},
		{"internal/cppfrontendtest/constructor_leaves_library_test.go", "TestCPPFrontendConstructorLeavesLibrary"},
		{"internal/cppfrontendtest/constructor_control_test.go", "TestCPPFrontendConstructorControlDifferential"},
		{"internal/cppfrontendtest/constructor_control_test.go", "TestCPPFrontendConstructorControlNativeMemory"},
		{"internal/cppfrontendtest/constructor_control_effects_test.go", "TestCPPFrontendConstructorControlNativeEffects"},
		{"internal/cppfrontendtest/constructor_control_library_test.go", "TestCPPFrontendConstructorControlLibrary"},
		{"internal/cppfrontendtest/constructor_control_validation_test.go", "TestCPPFrontendConstructorControlRejections"},
		{"internal/cppfrontendtest/constructor_control_validation_test.go", "TestCPPFrontendConstructorControlCompilerMemory"},
		{"internal/cppfrontendtest/constructor_completion_test.go", "TestCPPFrontendConstructorCompletionDifferential"},
		{"internal/cppfrontendtest/constructor_completion_test.go", "TestCPPFrontendConstructorCompletionNativeMemory"},
		{"internal/cppfrontendtest/constructor_completion_library_test.go", "TestCPPFrontendConstructorCompletionLibrary"},
		{"internal/cppfrontendtest/constructor_completion_validation_test.go", "TestCPPFrontendConstructorCompletionRejections"},
		{"internal/cppfrontendtest/constructor_completion_validation_test.go", "TestCPPFrontendConstructorCompletionCompilerMemory"},
		{"internal/cppfrontendtest/constructor_continuations_test.go", "TestCPPFrontendConstructorContinuationsDifferential"},
		{"internal/cppfrontendtest/constructor_continuations_test.go", "TestCPPFrontendConstructorContinuationsSyntax"},
		{"internal/cppfrontendtest/constructor_continuations_test.go", "TestCPPFrontendConstructorContinuationsNativeMemory"},
		{"internal/cppfrontendtest/constructor_continuations_effects_test.go", "TestCPPFrontendConstructorContinuationsNativeEffects"},
		{"internal/cppfrontendtest/constructor_continuations_library_test.go", "TestCPPFrontendConstructorContinuationsLibrary"},
		{"internal/cppfrontendtest/constructor_continuations_validation_test.go", "TestCPPFrontendConstructorContinuationsRejections"},
		{"internal/cppfrontendtest/constructor_continuations_validation_test.go", "TestCPPFrontendConstructorContinuationsCompilerMemory"},
		{"internal/cppfrontendtest/constructor_continuations_regression_test.go", "TestCPPFrontendConstructorContinuationsFormerLeafDifferential"},
		{"internal/cppfrontendtest/constructor_continuations_regression_test.go", "TestCPPFrontendConstructorContinuationsFormerLeafNativeMemory"},
		{"internal/cppfrontendtest/constructor_field_updates_test.go", "TestCPPFrontendConstructorFieldUpdatesDifferential"},
		{"internal/cppfrontendtest/constructor_field_updates_test.go", "TestCPPFrontendConstructorFieldUpdatesNativeMemory"},
		{"internal/cppfrontendtest/constructor_field_updates_regression_test.go", "TestCPPFrontendConstructorFieldUpdatesFormerDifferential"},
		{"internal/cppfrontendtest/constructor_field_updates_regression_test.go", "TestCPPFrontendConstructorFieldUpdatesFormerNativeMemory"},
		{"internal/cppfrontendtest/constructor_field_updates_effects_test.go", "TestCPPFrontendConstructorFieldUpdatesNativeEffects"},
		{"internal/cppfrontendtest/constructor_field_updates_library_test.go", "TestCPPFrontendConstructorFieldUpdatesLibrary"},
		{"internal/cppfrontendtest/constructor_field_updates_validation_test.go", "TestCPPFrontendConstructorFieldUpdatesRejections"},
		{"internal/cppfrontendtest/constructor_field_updates_validation_test.go", "TestCPPFrontendConstructorFieldUpdatesCompilerMemory"},
		{"internal/cppfrontendtest/constructor_switches_test.go", "TestCPPFrontendConstructorSwitchesDifferential"},
		{"internal/cppfrontendtest/constructor_switches_test.go", "TestCPPFrontendConstructorSwitchesNativeMemory"},
		{"internal/cppfrontendtest/constructor_switches_syntax_test.go", "TestCPPFrontendConstructorSwitchesSyntax"},
		{"internal/cppfrontendtest/constructor_switches_effects_test.go", "TestCPPFrontendConstructorSwitchesNativeEffects"},
		{"internal/cppfrontendtest/constructor_switches_library_test.go", "TestCPPFrontendConstructorSwitchesLibrary"},
		{"internal/cppfrontendtest/constructor_switches_validation_test.go", "TestCPPFrontendConstructorSwitchesRejections"},
		{"internal/cppfrontendtest/constructor_switches_validation_test.go", "TestCPPFrontendConstructorSwitchesLimits"},
		{"internal/cppfrontendtest/constructor_switches_validation_test.go", "TestCPPFrontendConstructorSwitchesCompilerMemory"},
	}
	for _, index := range []int{2, 3} {
		rows[index].Implementation = append(rows[index].Implementation, "frontend/cpp/class_factories.cpp")
		rows[index].Evidence = append(rows[index].Evidence,
			backendEvidence{"internal/cppfrontendtest/class_overloads_test.go", "TestCPPFrontendClassOverloadsDifferential"},
			backendEvidence{"internal/cppfrontendtest/class_overloads_test.go", "TestCPPFrontendClassOverloadsSyntax"},
			backendEvidence{"internal/cppfrontendtest/class_overloads_test.go", "TestCPPFrontendClassOverloadsMemory"},
			backendEvidence{"internal/cppfrontendtest/class_overloads_library_test.go", "TestCPPFrontendClassOverloadsLibrary"},
			backendEvidence{"internal/cppfrontendtest/class_overloads_validation_test.go", "TestCPPFrontendClassOverloadsRejections"},
			backendEvidence{"internal/cppfrontendtest/class_overloads_validation_test.go", "TestCPPFrontendClassOverloadsCompilerMemory"})
	}
	rows[2].Scope += " Same-class overloads use exact parameter types/allowed arities and complete callable annotations for bound references; duplicate signatures and ambiguous calls are diagnosed."
	rows[2].Scope += " Parameter-free read-only getters expose computed scalar, owning aggregate, nominal class and function values through dot/static-key reads. Each reached read evaluates once without creating storage or a bound method; callable results can be invoked directly. Member collisions, getter writes and incomplete-object constructor reads are rejected."
	rows[3].Scope += " Constructor bodies may read computed getters after all fields are initialized; partial-object getter access is rejected."
	for _, index := range []int{2, 3} {
		rows[index].Implementation = append(rows[index].Implementation, "frontend/cpp/class_getters.cpp")
		rows[index].Evidence = append(rows[index].Evidence, cppClassGetterEvidence()...)
	}
	for _, index := range []int{0, 1, 3} {
		rows[index].Scope += " Individual readonly fields allow normal constructor initialization/updates and checked reads, but forbid post-construction writes through descendant value paths. Detached copies, nominal aliases, nested classes/arrays and whole-value replacement retain their respective mutability rules; no runtime policy storage is added."
		rows[index].Implementation = append(rows[index].Implementation, "frontend/cpp/class_field_access.cpp")
		rows[index].Evidence = append(rows[index].Evidence, cppClassReadonlyEvidence()...)
	}
	rows[2].Scope += " Qualified static methods support class/alias dot or string-key selection, exact overloads/defaults, forward/recursive calls, ordinary function values and owning factory results without an instance. Instance/static member-name collisions, receiver use, wrong call kind and dynamic keys are rejected. Mutable/runtime static fields remain unsupported; declarations are capped at 64 per class."
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/class_static_methods.cpp")
	rows[2].Evidence = append(rows[2].Evidence, cppClassStaticEvidence()...)
	rows[2].Scope += cppStaticGenericMethodScope
	rows[2].Scope += cppInstanceGenericMethodScope
	rows[2].Scope += cppRestMethodScope
	rows[2].Scope += cppBorrowedOwnerCapturesScope
	rows[2].Scope += cppCapturedCallSnapshotsScope
	rows[2].Evidence = append(rows[2].Evidence, cppCapturedCallSnapshotsEvidence()...)
	rows[2].Evidence = append(rows[2].Evidence, cppBorrowedOwnerCapturesEvidence()...)
	rows[2].Scope += " Direct optional instance-method calls preserve ordinary generic/default/rest selection, receiver ordering and automatic cleanup; runtime getter/function-field callees retain null argument suppression."
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/optional_source_calls.cpp")
	rows[2].Evidence = append(rows[2].Evidence, backendEvidence{"internal/cppfrontendtest/optional_source_test.go", "TestCPPFrontendOptionalSourceCalls"})
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/variadics.cpp", "frontend/cpp/method_overloads.cpp", "frontend/cpp/value_methods.cpp")
	rows[2].Evidence = append(rows[2].Evidence, backendEvidence{"internal/cppfrontendtest/rest_methods_test.go", "TestCPPFrontendRestMethods"})
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/generic_bound_methods.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/value_methods.cpp")
	rows[2].Evidence = append(rows[2].Evidence, backendEvidence{"internal/cppfrontendtest/instance_generic_test.go", "TestCPPFrontendInstanceGenericMethods"})
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/class_generic_methods.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
	rows[2].Evidence = append(rows[2].Evidence, backendEvidence{"internal/cppfrontendtest/static_generic_test.go", "TestCPPFrontendStaticGenericMethods"})
	rows[2].Scope += " Static getters evaluate once on each reached class/alias-qualified read without a receiver or static storage. Owning results are independent; returned function values support direct/optional invocation, defaults and lazy coalescing retain evaluation order, and getter/method/field conflicts and writes without matching setters are rejected. Static methods, getters and constants share the 64-declaration limit."
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/class_static_getters.cpp")
	rows[2].Evidence = append(rows[2].Evidence, cppClassStaticGetterEvidence()...)
	for _, index := range []int{0, 3} {
		rows[index].Scope += " Public and readonly constructor parameter properties declare owning fields, initialize from checked parameters before the user body and compose with defaults, exact overloads and aliases. Shared overload properties retain one field type and readonly policy; ordinary overload bodies must initialize every required field. Explicit public member modifiers are accepted without adding runtime metadata; private/protected members remain unsupported."
		rows[index].Implementation = append(rows[index].Implementation, "frontend/cpp/class_parameter_properties.cpp")
		rows[index].Evidence = append(rows[index].Evidence, cppClassPropertiesEvidence()...)
	}
	for _, index := range []int{0, 1, 2, 3} {
		rows[index].Scope += " Typed static readonly class constants reuse dependency-ordered module folding for fixed-width scalar, string and fixed aggregate values. Class/alias qualification is layout-independent, allowing self-sized instance array fields and forward type/value dependencies. Defaults, callbacks, owning copies and public wrappers retain normal checks; no receiver, runtime initializer, writable static storage or extra instance field is introduced. Cycles, runtime calls/getter initializers, callable constants and class-qualified writes are rejected. Static declarations share a 64 cap distinct from instance fields; bounded scalar-table cores pass object audits."
		rows[index].Implementation = append(rows[index].Implementation, "frontend/cpp/class_static_constants.cpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/constant_extents.cpp")
		rows[index].Evidence = append(rows[index].Evidence, cppClassConstantEvidence()...)
	}
	for _, index := range []int{0, 2} {
		rows[index].Scope += cppLocalClassAliasScope
		rows[index].Implementation = append(rows[index].Implementation, "frontend/cpp/local_type_aliases.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/class_static_methods.cpp", "frontend/cpp/class_static_getters.cpp", "frontend/cpp/local_arrows.cpp")
		rows[index].Evidence = append(rows[index].Evidence, backendEvidence{"internal/cppfrontendtest/local_class_alias_test.go", "TestCPPFrontendLocalClassAliases"})
	}
	rows[2].Scope += cppClassSetterScope
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/class_setters.cpp", "frontend/cpp/class_setters.hpp")
	rows[2].Evidence = append(rows[2].Evidence, cppClassSetterEvidence()...)
	rows[2].Scope += cppOwnedSetterScope + cppOwnedMethodScope + cppOwnerCallScope + cppOwnerDefaultsScope + cppFreshArgumentsScope + cppTemporaryReceiversScope + cppGenericOwnerMethodsScope
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/owned_class_setters.cpp", "frontend/cpp/owned_class_setters.hpp", "frontend/cpp/lower.cpp")
	rows[2].Evidence = append(rows[2].Evidence, cppOwnedSetterEvidence()...)
	rows[2].Evidence = append(rows[2].Evidence, cppOwnedMethodEvidence()...)
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/owned_method_calls.cpp", "frontend/cpp/owned_method_calls.hpp")
	rows[2].Evidence = append(rows[2].Evidence, cppOwnerCallEvidence()...)
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/default_parameters.cpp")
	rows[2].Evidence = append(rows[2].Evidence, cppOwnerDefaultsEvidence()...)
	rows[2].Evidence = append(rows[2].Evidence, cppFreshArgumentsEvidence()...)
	rows[2].Evidence = append(rows[2].Evidence, cppTemporaryReceiversEvidence()...)
	rows[2].Evidence = append(rows[2].Evidence, cppGenericOwnerMethodsEvidence()...)
	rows[2].Scope += cppNamedOwnerMethodsScope
	rows[2].Evidence = append(rows[2].Evidence, cppNamedOwnerMethodsEvidence()...)
	rows[2].Scope += cppFieldOwnerMethodsScope
	rows[2].Evidence = append(rows[2].Evidence, cppFieldOwnerMethodsEvidence()...)
	rows[2].Scope += cppTemporaryFieldMethodsScope
	rows[2].Evidence = append(rows[2].Evidence, cppTemporaryFieldMethodsEvidence()...)
	rows[2].Scope += cppBoundOwnerMethodsScope
	rows[2].Evidence = append(rows[2].Evidence, cppBoundOwnerMethodsEvidence()...)
	rows[2].Scope += cppOptionalOwnerMethodsScope
	rows[2].Evidence = append(rows[2].Evidence, cppOptionalOwnerMethodsEvidence()...)
	rows[2].Scope += cppClassStaticSetterScope
	rows[2].Implementation = append(rows[2].Implementation, "frontend/cpp/class_static_setters.cpp", "frontend/cpp/class_static_setters.hpp")
	rows[2].Evidence = append(rows[2].Evidence, cppClassStaticSetterEvidence()...)

	rows[3].Scope += cppConstructorStaticScope
	rows[3].Implementation = append(rows[3].Implementation, "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/class_static_setters.cpp")
	rows[3].Evidence = append(rows[3].Evidence, cppConstructorStaticEvidence()...)

	rows[3].Scope += cppConstructorDeferScope
	rows[3].Implementation = append(rows[3].Implementation, "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/deferred_calls.cpp")
	rows[3].Evidence = append(rows[3].Evidence, cppConstructorDeferEvidence()...)

	rows[3].Scope += cppConstructorSwitchEffectsScope
	rows[3].Implementation = append(rows[3].Implementation, "frontend/cpp/class_initialization_effects.cpp", "frontend/cpp/class_initialization_effects.hpp")
	rows[3].Evidence = append(rows[3].Evidence, cppConstructorSwitchEffectsEvidence()...)

	rows[3].Scope += cppConstructorCatchScope
	rows[3].Implementation = append(rows[3].Implementation, "frontend/cpp/class_initialization_effects.cpp", "frontend/cpp/local_arrows.cpp")
	rows[3].Evidence = append(rows[3].Evidence, cppConstructorCatchEvidence()...)

	rows[3].Scope += cppConstructorTryFieldsScope
	rows[3].Implementation = append(rows[3].Implementation, "frontend/cpp/class_try_initialization.cpp", "frontend/cpp/class_constructors.cpp", "frontend/cpp/class_initialization_exits.cpp", "frontend/cpp/class_initialization_exits.hpp", "frontend/cpp/control_flow.cpp")
	rows[3].Evidence = append(rows[3].Evidence, cppConstructorTryFieldsEvidence()...)

	rows[5].Status, rows[5].SourceStatus = syntaxPartial, syntaxPartial
	rows[5].Scope, rows[5].Remaining = classInheritanceScope, classInheritanceRemaining
	rows[5].Implementation, rows[5].Evidence = classInheritanceEvidence()
	return rows
}

func cppClassConstantEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_constants_test.go", "TestCPPFrontendClassConstantsDifferential"},
		{"internal/cppfrontendtest/class_constants_test.go", "TestCPPFrontendClassConstantsNativeMemory"},
		{"internal/cppfrontendtest/class_constants_syntax_test.go", "TestCPPFrontendClassConstantsSyntax"},
		{"internal/cppfrontendtest/class_constants_library_test.go", "TestCPPFrontendClassConstantsLibrary"},
		{"internal/cppfrontendtest/class_constants_freestanding_test.go", "TestCPPFrontendClassConstantsFreestanding"},
		{"internal/cppfrontendtest/class_constants_validation_test.go", "TestCPPFrontendClassConstantsRejections"},
		{"internal/cppfrontendtest/class_constants_validation_test.go", "TestCPPFrontendClassConstantsLoweringAndLimits"},
		{"internal/cppfrontendtest/class_constants_validation_test.go", "TestCPPFrontendClassConstantsCompilerMemory"},
		{"internal/cppfrontendtest/class_constants_validation_test.go", "TestCPPFrontendClassConstantsDeclarationOrder"},
	}
}

func cppClassPropertiesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_properties_test.go", "TestCPPFrontendClassPropertiesDifferential"},
		{"internal/cppfrontendtest/class_properties_test.go", "TestCPPFrontendClassPropertiesNativeMemory"},
		{"internal/cppfrontendtest/class_properties_syntax_test.go", "TestCPPFrontendClassPropertiesSyntaxDifferential"},
		{"internal/cppfrontendtest/class_properties_effects_test.go", "TestCPPFrontendClassPropertiesNativeEffects"},
		{"internal/cppfrontendtest/class_properties_library_test.go", "TestCPPFrontendClassPropertiesLibrary"},
		{"internal/cppfrontendtest/class_properties_validation_test.go", "TestCPPFrontendClassPropertiesRejections"},
		{"internal/cppfrontendtest/class_properties_validation_test.go", "TestCPPFrontendClassPropertiesCombinedModifiers"},
		{"internal/cppfrontendtest/class_properties_validation_test.go", "TestCPPFrontendClassPropertiesLoweringAndLimits"},
		{"internal/cppfrontendtest/class_properties_validation_test.go", "TestCPPFrontendClassPropertiesCompilerMemory"},
	}
}

func cppClassStaticEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_static_test.go", "TestCPPFrontendClassStaticDifferential"},
		{"internal/cppfrontendtest/class_static_test.go", "TestCPPFrontendClassStaticNativeMemory"},
		{"internal/cppfrontendtest/class_static_syntax_test.go", "TestCPPFrontendClassStaticSyntax"},
		{"internal/cppfrontendtest/class_static_effects_test.go", "TestCPPFrontendClassStaticNativeEffects"},
		{"internal/cppfrontendtest/class_static_library_test.go", "TestCPPFrontendClassStaticLibrary"},
		{"internal/cppfrontendtest/class_static_validation_test.go", "TestCPPFrontendClassStaticRejections"},
		{"internal/cppfrontendtest/class_static_validation_test.go", "TestCPPFrontendClassStaticLowering"},
		{"internal/cppfrontendtest/class_static_validation_test.go", "TestCPPFrontendClassStaticLimits"},
		{"internal/cppfrontendtest/class_static_validation_test.go", "TestCPPFrontendClassStaticCompilerMemory"},
	}
}

func cppClassStaticGetterEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_static_getters_test.go", "TestCPPFrontendClassStaticGettersDifferential"},
		{"internal/cppfrontendtest/class_static_getters_test.go", "TestCPPFrontendClassStaticGettersNativeMemory"},
		{"internal/cppfrontendtest/class_static_getters_syntax_test.go", "TestCPPFrontendClassStaticGettersSyntax"},
		{"internal/cppfrontendtest/class_static_getters_effects_test.go", "TestCPPFrontendClassStaticGettersNativeEffects"},
		{"internal/cppfrontendtest/class_static_getters_library_test.go", "TestCPPFrontendClassStaticGettersLibrary"},
		{"internal/cppfrontendtest/class_static_getters_validation_test.go", "TestCPPFrontendClassStaticGettersRejections"},
		{"internal/cppfrontendtest/class_static_getters_validation_test.go", "TestCPPFrontendClassStaticGettersLoweringAndLimits"},
		{"internal/cppfrontendtest/class_static_getters_validation_test.go", "TestCPPFrontendClassStaticGettersCompilerMemory"},
	}
}

func cppClassReadonlyEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_readonly_test.go", "TestCPPFrontendClassReadonlyDifferential"},
		{"internal/cppfrontendtest/class_readonly_test.go", "TestCPPFrontendClassReadonlyNativeMemory"},
		{"internal/cppfrontendtest/class_readonly_syntax_test.go", "TestCPPFrontendClassReadonlySyntax"},
		{"internal/cppfrontendtest/class_readonly_effects_test.go", "TestCPPFrontendClassReadonlyNativeEffects"},
		{"internal/cppfrontendtest/class_readonly_library_test.go", "TestCPPFrontendClassReadonlyLibrary"},
		{"internal/cppfrontendtest/class_readonly_validation_test.go", "TestCPPFrontendClassReadonlyRejections"},
		{"internal/cppfrontendtest/class_readonly_validation_test.go", "TestCPPFrontendClassReadonlyCompilerMemory"},
	}
}

func cppClassGetterEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_getters_test.go", "TestCPPFrontendClassGettersDifferential"},
		{"internal/cppfrontendtest/class_getters_test.go", "TestCPPFrontendClassGettersNativeMemory"},
		{"internal/cppfrontendtest/class_getters_syntax_test.go", "TestCPPFrontendClassGettersSyntax"},
		{"internal/cppfrontendtest/class_getters_effects_test.go", "TestCPPFrontendClassGettersNativeEffects"},
		{"internal/cppfrontendtest/class_getters_library_test.go", "TestCPPFrontendClassGettersLibrary"},
		{"internal/cppfrontendtest/class_getters_validation_test.go", "TestCPPFrontendClassGettersRejections"},
		{"internal/cppfrontendtest/class_getters_validation_test.go", "TestCPPFrontendClassGettersCompilerMemory"},
	}
}

const classInheritanceScope = "Single inheritance with scalar fields, implicit or explicit base-first construction, checked local CppRef upcasts, devirtualized calls through the base and derived-before-base cleanup."
const classInheritanceRemaining = "Runtime-selected receivers, reference parameters and returns, partial-construction cleanup on an escaping error, multiple inheritance, richer members and native class ABI."

func classInheritanceEvidence() ([]string, []backendEvidence) {
	return []string{"frontend/cpp/classes.cpp", "frontend/cpp/class_inheritance.cpp", "frontend/cpp/local_aliases.cpp", "frontend/cpp/class_views.cpp", "frontend/cpp/class_destructors.cpp"}, []backendEvidence{
		{"internal/cppfrontendtest/class_inheritance_test.go", "TestCPPFrontendClassInheritance"},
		{"internal/cppfrontendtest/class_inheritance_test.go", "TestCPPFrontendClassInheritanceRejections"},
		{"internal/cppfrontendtest/class_base_constructors_test.go", "TestCPPFrontendClassBaseConstructors"},
		{"internal/cppfrontendtest/class_base_constructors_test.go", "TestCPPFrontendClassBaseConstructorRejections"},
	}
}
