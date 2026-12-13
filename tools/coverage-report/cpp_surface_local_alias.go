package main

func connectLocalAliasSurface(row *cppSurfaceRow) {
	var test string
	switch row.ID {
	case "references":
		test = "TestCPPFrontendLocalReferences"
		row.CurrentScope = "Local mutable and const lvalue references and explicit rvalue references bind named scalar storage. Writes retain the original identity. Value returns copy the current scalar."
		row.Remaining = "Parameters, reference returns, temporary lifetime extension, non-scalar values, forwarding and overload selection."
	case "raw-pointers":
		test = "TestCPPFrontendLocalPointers"
		row.CurrentScope = "Fixed local C++ pointers to named scalars with literal [0] load, store and update. Addresses cannot escape. Koichiro reference checks are mandatory."
		row.Remaining = "Array extents, pointer parameters, arithmetic, nullability, casts and checked manual regions."
	default:
		return
	}
	row.Status = syntaxPartial
	row.Implementation = []string{"frontend/cpp/parser.cpp", "frontend/cpp/local_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "kir/cpp_local_alias.go", "kir/ownership_validate.go", "kir/emit_cpp_statement.go", "kir/source_koichiro.go"}
	for _, name := range []string{test, "TestCPPFrontendLocalAliasGate", "TestCPPFrontendLocalAliasRejections"} {
		row.Evidence = append(row.Evidence, backendEvidence{"internal/cppfrontendtest/local_aliases_test.go", name})
	}
}
