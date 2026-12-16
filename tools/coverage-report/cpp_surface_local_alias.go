package main

func connectLocalAliasSurface(row *cppSurfaceRow) {
	var test string
	switch row.ID {
	case "references":
		test = "TestCPPFrontendLocalReferences"
		row.Evidence = append(row.Evidence,
			backendEvidence{"internal/cppfrontendtest/reference_temporaries_test.go", "TestCPPFrontendLocalAliasTemporaries"},
			backendEvidence{"internal/cppfrontendtest/reference_temporaries_test.go", "TestCPPFrontendLocalAliasTemporaryMembers"},
			backendEvidence{"internal/cppfrontendtest/reference_temporaries_test.go", "TestCPPFrontendLocalAliasTemporaryRejections"},
			backendEvidence{"internal/cppfrontendtest/temporary_arguments_test.go", "TestCPPFrontendTemporaryArguments"},
			backendEvidence{"internal/cppfrontendtest/temporary_arguments_test.go", "TestCPPFrontendTemporaryArrayArguments"},
			backendEvidence{"internal/cppfrontendtest/temporary_arguments_test.go", "TestCPPFrontendTemporaryArgumentRejections"},
			backendEvidence{"internal/cppfrontendtest/rref_parameters_test.go", "TestCPPFrontendRRefParameters"},
			backendEvidence{"internal/cppfrontendtest/rref_parameters_test.go", "TestCPPFrontendRRefParameterRejections"})
		row.CurrentScope = "Local mutable and const lvalue references and explicit rvalue references bind named scalars, native structs, their fields, whole fixed arrays, and rows and elements selected by literal or runtime indices. Private direct calls accept mutable and const CppRef<T> and CppRRef<T> parameters over exact storage. Const lvalue and rvalue references bind selected temporaries for one call or, for locals, through the enclosing scope. Member projections retain the complete temporary native struct for the local binding or direct call, including nested fields and inline C array rows. CArrayRef<T> and CArrayRRef<T> bind whole inline C arrays and their rows, preserving every remaining extent. Value returns preserve an independent scalar or native struct copy."
		row.Remaining = "Reference returns, temporary std::array element arguments, lifetime extension through implicit conversions or conditional expressions, references to nontrivial storage, public signatures, perfect forwarding and overload selection."
	case "raw-pointers":
		test = "TestCPPFrontendLocalPointers"
		row.CurrentScope = "Fixed C++ pointers to named scalars, native structs, their fields, whole fixed arrays, rows and elements support literal [0] loads and stores, including indexed and nested member updates. Private direct calls accept addresses of named objects or nested struct fields and forward CppPtr<T> or CppPtr<const T>. CArrayPtr<T> preserves the shape of an inline C array or row across calls. Runtime indices select fixed array slots at binding time. Addresses cannot escape. Koichiro reference checks are mandatory."
		row.Remaining = "Pointer traversal across multiple objects, pointer returns, public signatures, arithmetic, nullability, casts and checked manual regions."
	default:
		return
	}
	row.Status = syntaxPartial
	row.Implementation = []string{"frontend/cpp/parser.cpp", "frontend/cpp/local_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "kir/cpp_local_alias.go", "kir/cpp_alias_parameters.go", "kir/cpp_alias_storage.go", "kir/native_struct_paths.go", "kir/cpp_fixed_storage.go", "kir/c_array_bindings.go", "kir/c_array_cpp.go", "kir/native_struct_arrays.go", "kir/native_aggregates_emit.go", "kir/array_path_emit.go", "kir/array_emit.go", "kir/emit_cpp.go", "kir/validate_expression.go", "kir/call_arguments_cpp.go", "kir/emit_cpp_expression.go", "kir/ownership_validate.go", "kir/emit_cpp_statement.go", "kir/source_koichiro.go"}
	row.Evidence = append(row.Evidence,
		backendEvidence{"internal/cppfrontendtest/indexed_aliases_test.go", "TestCPPFrontendIndexedAliases"},
		backendEvidence{"internal/cppfrontendtest/indexed_aliases_test.go", "TestCPPFrontendIndexedCArrayAliases"},
		backendEvidence{"internal/cppfrontendtest/indexed_aliases_test.go", "TestCPPFrontendIndexedAliasRejections"},
		backendEvidence{"internal/cppfrontendtest/c_array_references_test.go", "TestCPPFrontendCArrayReferences"},
		backendEvidence{"internal/cppfrontendtest/c_array_references_test.go", "TestCPPFrontendCArrayReferenceLengths"},
		backendEvidence{"internal/cppfrontendtest/c_array_references_test.go", "TestCPPFrontendCArrayReferenceRejections"},
		backendEvidence{"internal/cppfrontendtest/fixed_array_references_test.go", "TestCPPFrontendFixedArrayReferences"},
		backendEvidence{"internal/cppfrontendtest/fixed_array_references_test.go", "TestCPPFrontendFixedArrayReferenceLifetime"},
		backendEvidence{"internal/cppfrontendtest/fixed_array_references_test.go", "TestCPPFrontendFixedArrayReferenceRejections"},
		backendEvidence{"internal/cppfrontendtest/array_element_aliases_test.go", "TestCPPFrontendArrayElementAliases"},
		backendEvidence{"internal/cppfrontendtest/array_element_aliases_test.go", "TestCPPFrontendArrayElementAliasRejections"},
		backendEvidence{"internal/cppfrontendtest/struct_aliases_test.go", "TestCPPFrontendStructAliases"},
		backendEvidence{"internal/cppfrontendtest/struct_aliases_test.go", "TestCPPFrontendStructFieldAliases"},
		backendEvidence{"internal/cppfrontendtest/struct_aliases_test.go", "TestCPPFrontendStructAliasRejections"},
		backendEvidence{"internal/cppfrontendtest/alias_parameters_test.go", "TestCPPFrontendAliasParameters"},
		backendEvidence{"internal/cppfrontendtest/alias_parameters_test.go", "TestCPPFrontendAliasParameterRejections"})
	if row.ID == "references" {
		row.Implementation = append(row.Implementation, "frontend/cpp/alias_temporaries.cpp", "kir/cpp_alias_temporary.go", "kir/native_array_field_cpp.go", "kir/array_update_emit.go", "kir/cpp_alias_indices.go")
		row.Evidence = append(row.Evidence,
			backendEvidence{"internal/cppfrontendtest/native_array_fields_test.go", "TestCPPFrontendNativeArrayFields"},
			backendEvidence{"internal/cppfrontendtest/reference_temporaries_test.go", "TestCPPFrontendLocalAliasIndexOrder"},
			backendEvidence{"internal/cppfrontendtest/native_array_fields_test.go", "TestCPPFrontendNativeArrayFieldBounds"})
	}
	for _, name := range []string{test, "TestCPPFrontendLocalAliasGate", "TestCPPFrontendLocalAliasRejections"} {
		row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/local_aliases_test.go", name})
	}
}
