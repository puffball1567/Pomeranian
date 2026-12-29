package main

// C mappings include header consumption, C callers and separately compiled C
// units. A source spelling is not required for a preprocessing-only feature.
var cCoreGaps = []standardFamily{
	{"c-environment", "Program startup and execution (5)", "", []milestoneSpec{
		openGoal("hosted", "Exchange argc, argv and exit status with a hosted C entry point"),
		openGoal("freestanding", "Check a freestanding C startup and termination contract without hosted dependencies"),
		openGoal("limits", "Probe implementation limits, execution character sets and multibyte encodings")}},
	{"c-preprocessing", "Translation phases and macro expansion (5.1, 6.4, 6.10)", "", []milestoneSpec{
		openGoal("tokens", "Resolve escaped newlines, universal character names and adjacent prefixed literals in C headers"),
		openGoal("function-macros", "Import function-like and variadic macros without duplicating evaluation"),
		openGoal("rescan", "Compare macro rescanning, token pasting and stringification with C preprocessing"),
		openGoal("directives", "Trace conditional includes, predefined macros, line directives, pragmas and diagnostics")}},
	{"c-linkage", "Declaration identity across translation units (6.2, 6.9)", "", []milestoneSpec{
		openGoal("names", "Resolve tag, member, label and ordinary identifier namespaces independently"),
		openGoal("compatible", "Merge compatible declarations and reject conflicting composite types across C units"),
		openGoal("storage", "Distinguish tentative definitions, internal linkage, extern inline and thread-local storage")}},
	{"c-qualifiers", "Qualified and derived types (6.3, 6.7)", "", []milestoneSpec{
		openGoal("nested", "Preserve const and volatile at each level of a nested declarator"),
		openGoal("restrict", "Check restrict access contracts across aliased pointer arguments"),
		openGoal("atomic", "Distinguish qualified atomic objects from non-atomic storage in imported signatures")}},
	{"c-expressions", "Expression selection and evaluation (6.3–6.6)", "", []milestoneSpec{
		openGoal("generic", "Resolve _Generic selections without evaluating the controlling expression"),
		openGoal("decay", "Preserve array and function conversions and their unevaluated exceptions"),
		openGoal("sequence", "Compare comma, conditional and compound assignment sequencing on defined inputs"),
		openGoal("constants", "Distinguish address constants, null pointer constants and integer constant expressions")}},
	{"c-aggregate-layout", "C record and union declarations (6.7.2)", "", []milestoneSpec{
		testedGoal("bits", "Compare signed, unsigned and zero-width bit-field storage against the selected C compiler", "TestCPPFrontendCRecordBitFields"),
		testedGoal("qualified-bit-fields", "Round-trip const and fixed-width bit-fields through nested by-value C aggregates", "TestCPPFrontendCRecordBitFields"),
		openGoal("anonymous", "Resolve nested anonymous structs and unions in C headers"),
		openGoal("arrays", "Preserve multidimensional array fields and flexible trailing storage in C records"),
		openGoal("union", "Import named C unions with checked member access")}},
	{"c-array-parameters", "Variably modified types (6.7.6)", "", []milestoneSpec{
		openGoal("vla", "Evaluate variable array bounds once and retain each row stride"),
		testedGoal("minimum", "Enforce minimum extents on static array parameters", "TestCPPFrontendCStaticArrayMinimum"),
		testedGoal("declarator", "Distinguish pointers to arrays from adjusted array parameters in C declarations", "TestCPPFrontendCFixedArrayDeclarators")}},
	{"c-initialization", "C initialization and compound literals (6.5.2, 6.7.9)", "", []milestoneSpec{
		openGoal("designators", "Resolve mixed array index and field designators with omitted subobjects"),
		openGoal("compound", "Preserve block and file scope compound literal lifetimes"),
		openGoal("static", "Compare static zero initialization and address relocations across C units")}},
	{"c-call-boundary", "C function types and jumps (6.5.2, 6.7.6, 6.8, 6.9)", "", []milestoneSpec{
		openGoal("ellipsis", "Apply default argument promotions at a variadic C boundary"),
		testedGoal("prototype", "Distinguish legacy unspecified parameters from a void parameter list under C17", "TestCPPFrontendCRecordArrays"),
		openGoal("labels", "Reject jumps into the scope of variably modified C objects")}},
	{"c-effective-type", "C object representations (6.2.6, 6.5)", "", []milestoneSpec{
		openGoal("alias", "Track effective type after writes and byte copies into allocated storage"),
		openGoal("representation", "Keep byte inspection distinct from typed reads of padding or trap representations"),
		openGoal("alignment", "Verify over-aligned C objects and alignment requirements of pointer conversions")}},
}

var cLibraryGaps = []standardFamily{
	{"c-library-model", "C library declarations and limits", "assert.h errno.h float.h inttypes.h iso646.h limits.h stdalign.h stdbool.h stddef.h stdint.h stdnoreturn.h", []milestoneSpec{
		openGoal("macros", "Compare C feature, limit and format macros under the configured data model"),
		openGoal("diagnostics", "Check NDEBUG and errno behavior across C calls with a non-failing assertion"),
		openGoal("names", "Resolve reserved names and macro versus function declarations in mixed headers")}},
	{"c-math", "Real, complex and type-generic math", "complex.h fenv.h math.h tgmath.h", []milestoneSpec{
		openGoal("complex", "Pass C complex values through a C caller and compare both components"),
		openGoal("generic", "Select type-generic real and complex functions including long double"),
		openGoal("environment", "Check advertised IEC floating-point options, exception flags and math error reporting")}},
	{"c-text", "Locale, strings and character conversion", "ctype.h locale.h string.h uchar.h wchar.h wctype.h", []milestoneSpec{
		testedGoal("locale", "Check locale-sensitive classification and collation against C", "TestCPPFrontendCLocaleText"),
		openGoal("state", "Preserve conversion state for incomplete and invalid multibyte sequences"),
		openGoal("memory", "Compare bounded byte and wide-string copies with overlap and termination rules")}},
	{"c-io", "C streams and variadic traversal", "stdarg.h stdio.h", []milestoneSpec{
		testedGoal("stream", "Preserve FILE ownership, positioning, buffering, EOF and error indicators", "TestCPPFrontendCStdioStreams"),
		openGoal("formats", "Check variadic format arguments and bounded scan destinations"),
		openGoal("va-list", "Validate va_list initialization, copying, consumption and cleanup")}},
	{"c-runtime", "Allocation, conversions and time", "stdlib.h time.h", []milestoneSpec{
		openGoal("resize", "Preserve the original allocation when nonzero realloc fails and track aligned storage"),
		openGoal("utilities", "Compare strto end pointers, qsort and bsearch callback contracts"),
		openGoal("termination", "Check environment string lifetimes and normal exit handler ordering"),
		openGoal("clock", "Distinguish calendar, broken-down and processor time in C APIs")}},
	{"c-control", "Signals and nonlocal transfer", "setjmp.h signal.h", []milestoneSpec{
		openGoal("jumps", "Diagnose nonlocal jumps across live resources without executing unsafe paths"),
		openGoal("signals", "Restrict signal handlers to permitted operations and storage")}},
	{"c-concurrency", "C atomics and optional thread support", "stdatomic.h threads.h", []milestoneSpec{
		openGoal("orders", "Preserve C atomic initialization, fences and memory orders in C callers"),
		openGoal("threads", "Map C thread entry, join, mutexes, conditions and thread-specific destructors")}},
	{"c-optional", "Conditional and legacy C facilities (Annexes F, G, K, L)", "", []milestoneSpec{
		openGoal("capabilities", "Report unsupported optional floating and analyzability profiles from feature macros"),
		openGoal("bounds", "Check opt-in bounds-checked interfaces and constraint-handler contracts only where available")}},
}

// Keep the catalog description stable as individual source examples become available.
func connectCImportSurface(row *cppSurfaceRow) {
	switch row.ID {
	case "c-aggregate-layout":
		row.Example = "const cells: int32_t[2][3] = [[1, 2, 3], [4, 5, 6]];"
		row.CurrentScope = "By-value C records with fixed multidimensional arrays, arrays of records, qualified bit-fields, and promoted fields from anonymous structs and single-member anonymous unions. Native initialization preserves declaration order, padding and zero-width boundaries. Packed records verify C/C++ size, alignment and addressable member offsets."
		row.Remaining = "Fixed arrays have a 256-scalar expansion limit. Flexible members, union alternatives that require active-member tracking, and volatile, plain-char and enum bit-fields remain open."
		row.Implementation = []string{"internal/cppbindings/c_record_fields.go", "internal/cppbindings/c_record_arguments.go", "internal/cppbindings/c_packed_layout.go", "kir/c_record_leaves.go"}
	case "c-call-boundary":
		row.Example = `import c { tile_offset } from "tiles";`
		row.CurrentScope = "C11 and C17 imports require a prototype. Explicit void parameter lists also work through redeclarations and function typedefs. An allocator writing T ** returns its C result and fills an empty handle passed by reference, and a retained context-free callback passes a static Pomeranian function pointer. By default an allocator handle is released at scope exit. Select manual release for explicit calls to the C release function, or handle-result to project the output handle as the return value."
		row.Remaining = "Variadic calls, jumps into variably modified scopes and retained callbacks with caller-supplied void * user data outside the queue adapter remain open."
		row.Implementation = []string{"internal/cppbindings/c_headers.go", "internal/cppbindings/c_ast.go", "internal/cppbindings/c_adapter.go", "internal/cppbindings/c_contracts.go"}
	case "c-array-parameters":
		row.Example = "const int32_t data[static 4] in C, with an equivalent pointer declaration in C++."
		row.CurrentScope = "Positive constant minimums from C array parameters constrain checked buffer projections. Short fixed arrays are rejected; short dynamic arrays return the configured invalid result before the C call. Redeclarations preserve the largest declared minimum. Pointers to fixed rows and adjusted multidimensional parameters receive a pointer to the caller's original array storage, checked against the C row type, size, alignment and stride; counted writable rows let C write that storage directly. The copy-rows adapter instead passes temporary native rows and copies writable rows back after the call. A nullable fixed-extent buffer passes null for an empty dynamic array or a pointer to the caller's storage; the optional-record adapter accepts {present, value}. Ordinary one-dimensional parameters still receive scalar pointers."
		row.Remaining = "Variable minimums, variable-length row strides and nullable row buffers remain open."
		row.Status = syntaxPartial
		row.Implementation = []string{"internal/cppbindings/c_parameter_minimums.go", "internal/cppbindings/c_buffer_projection.go", "internal/cppbindings/c_array_parameters.go"}
		row.Evidence = []backendEvidence{
			{Path: "internal/cppfrontendtest/c_static_array_minimum_test.go", Test: "TestCPPFrontendCStaticArrayMinimum"},
			{Path: "internal/cppfrontendtest/c_fixed_array_declarators_test.go", Test: "TestCPPFrontendCFixedArrayDeclarators"},
			{Path: "internal/cppfrontendtest/c_direct_test.go", Test: "TestCPPFrontendCDirectBindings"},
		}
		return
	case "c-text":
		row.Example = `const order = strcoll("a", "B"); // after select_locale(LC_COLLATE(), "en_US.UTF-8")`
		row.CurrentScope = "Narrow and wide classification, case mapping and strcoll are direct C calls compared with C in every locale the host provides, with LC_CTYPE and LC_COLLATE selected independently. setlocale is reached through a const char * helper because its char * result is not importable."
		row.Remaining = "Multibyte conversion state needs mbstate_t pointers to named native structs. Bounded copies need pointer offsets into one array to express overlap. Narrow classification arguments outside unsigned char and EOF are not checked."
		row.Status = syntaxPartial
		row.Implementation = []string{"internal/cppbindings/c_adapter.go", "internal/cppbindings/c_contracts.go"}
		row.Evidence = []backendEvidence{{Path: "internal/cppfrontendtest/c_locale_text_test.go", Test: "TestCPPFrontendCLocaleText"}}
		return
	case "c-io":
		row.Example = `let f = tmpfile(); fputs("hello", f); fclose(f);`
		row.CurrentScope = "FILE is an owned handle from fopen and tmpfile released by fclose; use after close is rejected and leaked or replaced streams stop the program. Positioning, EOF and error indicators and buffering modes are compared with C. setvbuf is reached through a helper that passes a null buffer."
		row.Remaining = "Variadic calls such as printf and scanf, va_list and caller-supplied setvbuf buffers remain open."
		row.Status = syntaxPartial
		row.Implementation = []string{"internal/cppbindings/c_adapter.go", "internal/cppbindings/c_contracts.go"}
		row.Evidence = []backendEvidence{{Path: "internal/cppfrontendtest/c_stdio_streams_test.go", Test: "TestCPPFrontendCStdioStreams"}}
		return
	default:
		return
	}
	row.Status = syntaxPartial
	row.Evidence = []backendEvidence{{Path: "internal/cppfrontendtest/c_record_arrays_test.go", Test: "TestCPPFrontendCRecordArrays"}}
	if row.ID == "c-call-boundary" {
		row.Evidence = append(row.Evidence, backendEvidence{Path: "internal/cppfrontendtest/c_direct_test.go", Test: "TestCPPFrontendCDirectBindings"})
	}
	if row.ID == "c-aggregate-layout" {
		row.Evidence = append(row.Evidence,
			backendEvidence{Path: "internal/cppfrontendtest/c_record_bit_fields_test.go", Test: "TestCPPFrontendCRecordBitFields"},
			backendEvidence{Path: "internal/cppfrontendtest/c_record_anonymous_test.go", Test: "TestCPPFrontendCAnonymousRecords"},
			backendEvidence{Path: "internal/cppfrontendtest/c_packed_records_test.go", Test: "TestCPPFrontendCPackedRecordLayouts"})
	}
}
