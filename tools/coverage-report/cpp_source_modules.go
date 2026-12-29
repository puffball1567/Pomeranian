package main

func connectCPPSourceModules(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "source-module-imports" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Checked relative named imports link exported source functions and capture-free function values across multiple files, including nested dependencies and canonicalized diamond graphs. Export visibility is checked before binding; module-local private helpers remain isolated and imported names may be aliased. Linked declarations pass through KIR to generated C++ as one program. Canonical paths are constrained to the module root; missing files, cycles, duplicate bindings, collisions and unsupported exports fail with deterministic diagnostics. The loader bounds each file to 1 MiB, the graph to 4 MiB/32 levels without a fixed module count, and declarations to 4096."
		rows[i].Remaining = "Imported type aliases and constants, re-exports, dependency value classes/methods, public dependency-library contracts, external package imports, runtime global initialization and relocation-independent build manifests."
		rows[i].Implementation = []string{"frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_module_bindings.cpp", "frontend/cpp/source_module_visibility.cpp", "frontend/cpp/main.cpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/source_imports_test.go", "TestCPPFrontendSourceImportsDifferential"},
			{"internal/cppfrontendtest/source_graph_test.go", "TestCPPFrontendWideSourceGraph"},
			{"internal/cppfrontendtest/source_graph_test.go", "TestCPPFrontendWideNativeDiscovery"},
			{"internal/cppfrontendtest/source_imports_test.go", "TestCPPFrontendSourceImportsNativeMemory"},
			{"internal/cppfrontendtest/source_imports_validation_test.go", "TestCPPFrontendSourceImportRejections"},
			{"internal/cppfrontendtest/source_imports_validation_test.go", "TestCPPFrontendSourceImportSymlinkCannotEscapeRoot"},
		}
	}
}
