package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func dynamicAlgorithmTraceCPP(t *testing.T, source string) ([]byte, map[string]string) {
	t.Helper()
	m := floatingClassificationModule(t, source)
	return dynamicAlgorithmTraceModuleCPP(t, m)
}

func dynamicAlgorithmTraceModuleCPP(t *testing.T, m kir.Module) ([]byte, map[string]string) {
	t.Helper()
	// Native trace state is a hosted import even when the source itself uses
	// only nonallocating scalar values.
	m.Memory = kir.MemoryHosted
	symbols := map[string]string{}
	for i, f := range m.Functions {
		symbols[f.Name] = f.Symbol
		if f.Name == "Mark" || f.Name == "Trace" || f.Name == "Reset" {
			m.Functions[i].Body = nil
			m.Functions[i].ForeignCPP = &kir.ForeignCPP{Header: "cstdint", Symbol: "algorithm_trace::" + strings.ToLower(f.Name), Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Handwritten scalar-only trace fixture; no resource or pointer transport."}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = `// @koichiro
#include <cstdint>
namespace algorithm_trace {
inline std::uint64_t state = 0;
inline void reset() noexcept {state = 0;}
inline std::int64_t mark(std::int64_t n) noexcept {state = state*10+static_cast<std::uint64_t>(n);return n;}
inline std::uint64_t trace() noexcept {return state;}
}
`
	return append([]byte(prefix), cpp...), symbols
}
