package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

// Plan validation checks the qualified owner with ordinary symbol rules.
// The selected real declaration is validated separately as a native method;
// this substitution never reaches generated catalogs or emitted C++.
func discoveryPlanValidationSymbol(symbol string) string {
	if kir.NativeFreeOperatorSymbol(symbol) && !strings.Contains(symbol, "::") {
		return "kir_discovery_operator_probe"
	}
	if owner, member, ok := discoveryMemberParts(symbol); ok && kir.NativeOperatorName(member) {
		return owner + "::kir_discovery_operator_probe"
	}
	return symbol
}
