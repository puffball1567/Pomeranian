package main

const cppHeaderDiscoveryScope = " Clang declaration discovery generates existing import catalogs from explicit symbol selections and reviewed trust/effect/noescape promises. Namespaced free functions, typedef/using aliases, exact target-native scalar types, void results, explicit overload selection, noexcept and already declared C linkage connect to source imports, native execution and separate library clients. Scalar const-reference inputs require an explicit non-retention promise. Signature discovery never invents ownership, purity or Koichiro verification. General class layouts/inheritance, pointers, arbitrary templates, general exception specifications and mixed-linkage headers remain excluded."
const cppFloatingBindingScope = " Native scalar float32/float64 catalog declarations pass through the frontend prelude, preserving concrete parameter/result types. Discovered native identity calls preserve binary32/binary64 bits, including NaN payloads and signed zero, against Go under Clang/GCC and native memory checks; this does not add general floating formatting, foreign layouts or verified float-borrow contracts."
const cppUsingFunctionScope = " Clang resolves the public overload sets of free functions re-exported by namespace using declarations. Explicit plans can select an exact signature, including value and reviewed const-reference parameters. Automatic imports preserve scalar and scoped enum signatures through a unique public C++ name and verify computed noexcept. Automatic discovery rejects overloaded names, borrowed parameters and internal-linkage functions."
const cppNamespaceAliasScope = " Registered namespaces and selected discovery symbols can use C++ namespace aliases, including chained aliases and aliases under inline namespaces. Clang resolves free functions and scoped enums through the full public spelling."
const cppReviewedProjectScope = " Project header selections use the same per-declaration contracts as standalone discovery plans. Requested names resolve on demand, explicit catalog entries take precedence, and scalar/enum fallback requires a header-level trust reason."

func cppUsingFunctionEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/automatic_namespace_aliases_test.go", "TestCPPFrontendAutomaticNamespaceAliases"},
		{"internal/cppfrontendtest/using_overloads_test.go", "TestCPPFrontendUsingOverloads"},
		{"internal/cppfrontendtest/automatic_using_functions_test.go", "TestCPPFrontendAutomaticUsingFunctions"},
		{"internal/cppfrontendtest/automatic_using_functions_test.go", "TestCPPFrontendAutomaticUsingFunctionsRejections"},
	}
}

func cppHeaderDiscoveryEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/header_discovery_test.go", "TestCPPFrontendHeaderDiscovery"},
		{"internal/cppfrontendtest/header_discovery_library_test.go", "TestCPPFrontendHeaderDiscoveryLibrary"},
		{"internal/cppfrontendtest/header_discovery_cli_test.go", "TestCPPFrontendHeaderDiscoveryCLI"},
	}
}

func connectCPPSourceHeaderDiscovery(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "floating-point" {
			rows[i].Scope += cppFloatingBindingScope
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/prelude.go")
			rows[i].Evidence = append(rows[i].Evidence, cppHeaderDiscoveryEvidence()...)
		}
		if rows[i].ID != "cpp-foreign-functions" {
			continue
		}
		rows[i].Scope += cppHeaderDiscoveryScope + cppUsingFunctionScope + cppNamespaceAliasScope + cppReviewedProjectScope
		rows[i].Remaining = "General class layouts/inheritance, general owner signatures, pointer/template discovery, exception mapping, dependency/build configuration and reusable verified ownership/effect contracts; signature discovery does not establish safety."
		rows[i].Evidence = append(rows[i].Evidence, cppHeaderDiscoveryEvidence()...)
		rows[i].Evidence = append(rows[i].Evidence, cppUsingFunctionEvidence()...)
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/prelude.go", "internal/cppbindings/discovery_clang.go", "internal/cppbindings/discovery_generate.go", "internal/bindingcli/cli.go", "tools/pomeranian-bindings/main.go")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_using_functions.go", "internal/cppbindings/discovery_using_function_ast.go")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/automatic.go")
	}
}
