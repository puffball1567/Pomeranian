package main

func connectCPPSourceLocalModuleExports(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "source-module-imports":
			rows[i].Scope += " Local export clauses publish plain module functions, capture-free function values and typed constants under one or several public aliases, including imported values. Clauses may precede declarations/imports and compose with export-from chains; the defining symbol, defaults and folded constant extents are retained without runtime wrappers or native public storage. Requested private constant candidates are kept separate from already-forwarded public values and discarded after publication, preserving same-spelled private/public aliases. Unknown or block-local names, unsupported overload groups, method/native-binding declarations and conflicting public names are rejected. Local and default exports share a 256-clause module limit."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_exports.cpp", "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/parser.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/local_module_exports_test.go", "TestCPPFrontendLocalModuleExports"})
			if rows[i].ID == "constants" {
				rows[i].Remaining = "Callable constants, callback-based constant evaluation, wildcard exports, native public constant storage and general compile-time function/layout evaluation."
			} else {
				rows[i].Remaining = "Imported type aliases, wildcard/default/namespace exports and imports, generic/overloaded/method/native-binding publication, dependency value classes/methods, public dependency-library contracts, external package imports, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
