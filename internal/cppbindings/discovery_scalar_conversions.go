package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

// A conversion type may itself contain ::. Split at the operator boundary,
// not at a namespace component in its scalar result type.
func discoveryMemberParts(symbol string) (string, string, bool) {
	at := strings.Index(symbol, "::operator ")
	if at < 0 {
		at = strings.LastIndex(symbol, "::")
	}
	if at < 0 {
		return "", "", false
	}
	return symbol[:at], symbol[at+2:], true
}

func (x discoveryIndex) scalarConversionCandidates(owner, member string, target kir.Type) ([]discoveryFunction, []string, error) {
	var native string
	for _, scalar := range discoveryScalars {
		if scalar.typ == target {
			native = x.probes[scalar.name]
			break
		}
	}
	if native == "" {
		return nil, nil, nil
	}
	// Clang names ordinary conversion declarations and using shadows by
	// canonical C++ type. Use that name for hiding and overload lookup.
	name := "operator " + native
	declaringClass := owner
	budget := 4096
	declares := func(class discoveryClass) bool {
		if class.names[name] {
			return true
		}
		for _, candidate := range class.conversions {
			if x.conversionResultMatches(candidate, native) {
				return true
			}
		}
		return false
	}
	if !declares(x.classes[owner]) {
		inherited, missing, err := x.inheritedMemberClass(owner, member, &budget, declares)
		if inherited == "" || err != nil {
			return nil, missing, err
		}
		declaringClass = inherited
	}
	local, missing, err := x.localClassMembers(declaringClass, name, &budget)
	if err != nil || len(missing) != 0 {
		return nil, missing, err
	}
	var candidates []discoveryFunction
	for _, candidate := range local {
		if candidate.node.Kind == "CXXConversionDecl" {
			candidates = append(candidates, candidate)
		}
	}
	// A deduced operator auto can have a matching result under a different
	// declaration name. Preserve its exact source scope for type resolution.
	for _, candidate := range x.classes[declaringClass].conversions {
		if candidate.node.Name != name && x.conversionResultMatches(candidate, native) {
			candidates = append(candidates, candidate)
		}
	}
	for i := range candidates {
		candidates[i] = rebaseDiscoveryMethod(candidates[i], owner)
		candidates[i].node.Name = member
	}
	return candidates, nil, nil
}

func (x discoveryIndex) conversionResultMatches(candidate discoveryFunction, native string) bool {
	result, _, err := discoveryFunctionShape(candidate.node.Type.Qual)
	if err != nil {
		return false
	}
	canonical, err := x.canonical(result, candidate.scope)
	return err == nil && canonical == native
}
