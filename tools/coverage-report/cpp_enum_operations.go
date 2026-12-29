package main

const cppEnumOperationsScope = " Scoped native enum values also cross move-only native class constructors and const/mutable methods, with value or call-scoped const-ref arguments and enum value results. Existing exact constructor/member-pointer selection and automatic receiver ownership remain intact. Native enum switches preserve typed subject snapshots, lazy ordered runtime labels, default/fallthrough, nested case scopes and loop continue. A discovered 49-binding fixture compares 64×64 observations with handwritten Go across eight enum method/switch widths, two constructor widths, overload choices and six balanced heap-backed resource lifetimes per input. Modules, separate clients, CLI, source rejections and compiler memory paths are exercised. This does not add native reference results, retained argument addresses, source enum declarations or enum exhaustiveness inference."

func cppEnumOperationsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_operations_test.go", "TestCPPFrontendEnumOperations"},
		{"internal/cppfrontendtest/enum_operations_integration_test.go", "TestCPPFrontendEnumOperationsModules"},
		{"internal/cppfrontendtest/enum_operations_integration_test.go", "TestCPPFrontendEnumOperationsLibrary"},
		{"internal/cppfrontendtest/enum_operations_integration_test.go", "TestCPPFrontendEnumOperationsCLI"},
		{"internal/cppfrontendtest/enum_operations_example_test.go", "TestCPPFrontendEnumOperationsExample"},
		{"internal/cppfrontendtest/enum_operations_validation_test.go", "TestCPPFrontendEnumOperationsRejections"},
		{"internal/cppfrontendtest/enum_operations_validation_test.go", "TestCPPFrontendEnumOperationsCompilerMemory"},
	}
}

func connectCPPSourceEnumOperations(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-objects" && rows[i].ID != "switches" {
			continue
		}
		rows[i].Scope += cppEnumOperationsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/native_enums.cpp")
		if rows[i].ID == "cpp-foreign-objects" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_classes.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, cppEnumOperationsEvidence()...)
	}
}
