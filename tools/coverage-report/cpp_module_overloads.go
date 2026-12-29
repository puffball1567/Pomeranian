package main

func connectCPPSourceModuleOverloads(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "direct-functions" && rows[i].ID != "source-module-imports" {
			continue
		}
		rows[i].Scope += " Source files can publish ordinary non-generic fixed/rest overload groups through direct declarations, local lists and named default declarations/references. Named/default/namespace imports, local forwarding, named export-from and star diamonds retain one defining group and the original candidates. Fixed-call arithmetic ranking, contextual typed function references, agreed empty-array/null contexts, definition-site defaults and recursive calls use the existing overload checker; aliases create neither candidate clones nor runtime dispatch. Root overload publication is source-only; concrete C++/C wrappers remain explicit. Duplicate canonical signatures, ambiguous calls, unsupported generic/native/member groups and context-free group values reject."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_overloads.cpp", "frontend/cpp/source_exports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_module_visibility.cpp", "frontend/cpp/function_overloads.cpp", "frontend/cpp/overload_selection.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_module_overloads_test.go", "TestCPPFrontendModuleOverloads"})
		if rows[i].ID == "source-module-imports" {
			rows[i].Remaining = "Namespace exports/first-class namespace objects and lexical namespace shadowing, arbitrary-expression/class/anonymous-generic default publication, resource/nominal/generic/recursive alias contracts, generic/rest overload groups, method/native-binding publication, native public templates/overload interfaces, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
		}
	}
}
