package main

const cppEnumDiscoveryScope = " Clang also discovers explicitly selected fixed-base enum members and enum-valued free/static functions from the same reviewed plan. Native identity, target-exact integer representation, aliases and const-reference modes come from declarations; kind=enum-member selects a named constant without evaluating it in Go. Forty-six generated bindings match reviewed catalog signatures and connect to the 64×179 handwritten-Go corpus, modules, CLI and separate native clients. Declaration checks reject inferred or unsupported representations, inaccessible members, custom comparison operators and ambiguous signatures without partial catalog output. This is bounded selected discovery, not arbitrary header conversion or inferred safety."

func cppEnumDiscoveryEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_discovery_test.go", "TestCPPFrontendEnumDiscovery"},
		{"internal/cppfrontendtest/enum_discovery_test.go", "TestCPPFrontendEnumDiscoveryModules"},
		{"internal/cppfrontendtest/enum_discovery_test.go", "TestCPPFrontendEnumDiscoveryLibrary"},
		{"internal/cppfrontendtest/enum_discovery_test.go", "TestCPPFrontendEnumDiscoveryCLI"},
		{"internal/cppfrontendtest/enum_discovery_example_test.go", "TestCPPFrontendEnumDiscoveryExample"},
	}
}
