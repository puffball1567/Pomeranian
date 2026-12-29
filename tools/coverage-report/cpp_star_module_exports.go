package main

func connectCPPSourceStarModuleExports(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "named-types", "source-module-imports":
			rows[i].Scope += " Wildcard and type-only export lists/stars forward public declarations without local bindings or runtime wrappers. Declaration origins deduplicate diamonds; explicit publications override star candidates regardless of order, while unresolved conflicting origins fail even for equal types/values. Type-only forms omit or reject value exports. Each module admits at most 4096 distinct wildcard candidate names; alias transparency and native ABI rules are unchanged."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_wildcard_exports.cpp", "frontend/cpp/source_type_exports.cpp", "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_exports.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/export_star_modules_test.go", "TestCPPFrontendStarModuleExports"})
			if rows[i].ID == "constants" {
				rows[i].Remaining = "Callable constants, callback-based constant evaluation, native public constant storage and general compile-time function/layout evaluation."
			} else if rows[i].ID == "source-module-imports" {
				rows[i].Remaining = "Default/namespace exports and imports, resource/nominal/generic/recursive alias contracts, generic/overloaded/method/native-binding publication, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
