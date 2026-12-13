package cppbindings

import (
	"sort"
	"strings"
)

func (x discoveryIndex) missingDiscoveryAliases(p DiscoveryPlan, seen map[string]bool) []string {
	missing := map[string]bool{}
	scalars, err := x.scalarTypes()
	if err != nil {
		return nil
	}
	check := func(t, scope string) {
		t = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(t), "&"))
		t = strings.TrimSpace(strings.TrimPrefix(t, "const "))
		resolved, err := x.canonical(t, scope)
		resolved = strings.TrimPrefix(resolved, "::")
		if err != nil || scalars[resolved] != "" || resolved == "void" || seen[resolved] || !validDiscoveryTypeName(resolved) {
			return
		}
		if _, known := x.enums[resolved]; known {
			return
		}
		if _, found := x.classes[resolved]; found {
			return
		}
		missing[resolved] = true
	}
	for _, s := range p.Functions {
		if s.scalarOnly {
			if resolved, err := x.canonical(s.Symbol, ""); err == nil && strings.TrimPrefix(resolved, "::") != s.Symbol {
				check(resolved, "")
			}
		}
		if s.Kind == "enum-member" {
			if at := strings.LastIndex(s.Symbol, "::"); at >= 0 {
				owner := s.Symbol[:at]
				check(owner, "")
				if class, _, qualified := discoveryMemberParts(owner); qualified {
					check(class, "")
				}
			}
		}
		owner, _, qualified := discoveryMemberParts(s.Symbol)
		if qualified && s.Kind != "enum-member" {
			check(owner, "")
		}
		candidates, missingBases, _ := x.lookupMemberCandidates(s.Symbol, false)
		if chosen, found := x.usingEnumSelections[s.Name]; found {
			candidates = []discoveryFunction{{node: chosen}}
		}
		for _, base := range missingBases {
			check(base, "")
		}
		for _, c := range candidates {
			if c.template || c.node.Kind == "CXXConstructorDecl" && x.specialMemberConstructor(c) {
				continue
			}
			result, _, err := discoveryFunctionShape(c.node.Type.Qual)
			if err == nil {
				check(result, c.scope)
			}
			for _, n := range c.node.Inner {
				if n.Kind == "ParmVarDecl" {
					t := discoveryDeclaredType(n.Type)
					check(t, c.scope)
				}
			}
		}
	}
	var names []string
	for name := range missing {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func validDiscoveryTypeName(t string) bool {
	for _, p := range strings.Split(t, "::") {
		if p == "" {
			return false
		}
		for i, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || i > 0 && c >= '0' && c <= '9') {
				return false
			}
		}
	}
	return true
}
