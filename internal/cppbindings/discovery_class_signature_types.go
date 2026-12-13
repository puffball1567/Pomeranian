package cppbindings

import "strings"

func (x discoveryIndex) addClassQualifiedSignatureTypes(selection DiscoverySelection, requested map[string]bool) {
	if selection.Kind == "enum-member" {
		return
	}
	candidates, _, _ := x.lookupMemberCandidates(selection.Symbol, false)
	for _, c := range candidates {
		if c.template {
			continue
		}
		result, _, err := discoveryFunctionShape(c.node.Type.Qual)
		if err == nil {
			x.addClassQualifiedType(result, c.scope, requested)
		}
		for _, n := range c.node.Inner {
			if n.Kind == "ParmVarDecl" {
				x.addClassQualifiedType(discoveryDeclaredType(n.Type), c.scope, requested)
			}
		}
	}
}

// A function type can retain a class-qualified spelling such as
// Bridge::Mode even when its enum is declared by another class.
func (x discoveryIndex) addClassQualifiedType(spelling, scope string, requested map[string]bool) {
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(spelling), "&"))
	t = strings.TrimSpace(strings.TrimPrefix(t, "const "))
	if strings.HasPrefix(t, "::") {
		scope = ""
		t = strings.TrimPrefix(t, "::")
	}
	owner, _, qualified := discoveryMemberParts(t)
	if !qualified || !validDiscoveryTypeName(t) {
		return
	}
	for {
		class, err := x.resolveAliasAccess(discoveryQualified(scope, owner), "", true)
		if err != nil {
			return
		}
		if c, found := x.classes[strings.TrimPrefix(class.spelling, "::")]; found {
			if name := discoveryQualified(scope, t); c.access == "public" && !x.hasIndexedClassType(name) {
				requested[name] = true
			}
			return
		}
		if scope == "" {
			return
		}
		scope, _, _ = discoveryMemberParts(scope)
	}
}

func (x discoveryIndex) hasIndexedClassType(name string) bool {
	resolved, err := x.canonical("::"+name, "")
	canonical := strings.TrimPrefix(resolved, "::")
	if err != nil {
		return true
	}
	_, enum := x.enums[canonical]
	_, class := x.classes[canonical]
	if enum || class || canonical == "void" {
		return true
	}
	for _, scalar := range x.probes {
		if canonical == scalar {
			return true
		}
	}
	return false
}
