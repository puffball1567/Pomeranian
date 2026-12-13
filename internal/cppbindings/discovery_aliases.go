package cppbindings

import (
	"fmt"
	"strings"
)

// Retain lexical scope when an alias expands to a qualified/reference type.
// The spelling-only facade keeps existing scalar/result callers unchanged.
type discoveryResolvedType struct{ spelling, scope string }

func (x discoveryIndex) canonical(t, scope string) (string, error) {
	resolved, err := x.resolveAlias(t, scope)
	return resolved.spelling, err
}

func (x discoveryIndex) resolveAlias(t, scope string) (discoveryResolvedType, error) {
	return x.resolveAliasAccess(t, scope, false)
}

func (x discoveryIndex) resolveAliasAccess(t, scope string, publicOnly bool) (discoveryResolvedType, error) {
	seen := map[string]bool{}
	for i := 0; i < 64; i++ {
		t = strings.TrimSpace(t)
		global := strings.HasPrefix(t, "::")
		t = strings.TrimPrefix(t, "::")
		key := t + "|" + scope
		if global {
			key = "::" + t
		}
		if seen[key] {
			return discoveryResolvedType{}, fmt.Errorf("cyclic native type alias")
		}
		seen[key] = true
		search := scope
		if global {
			search = ""
		}
		var a discoveryAlias
		found := false
		for {
			name := discoveryQualified(search, t)
			a, found = x.aliases[name]
			if found {
				break
			}
			_, enum := x.enums[name]
			_, class := x.classes[name]
			if enum || class {
				// Keep the root qualifier through later const/reference alias
				// resolution; a global enum's short name can be shadowed.
				return discoveryResolvedType{"::" + name, scope}, nil
			}
			inlineEnum, err := x.inlineNamespaceEnum(name)
			if err != nil {
				return discoveryResolvedType{}, err
			}
			if inlineEnum != "" {
				return discoveryResolvedType{"::" + inlineEnum, scope}, nil
			}
			a, found, err = x.inlineNamespaceAlias(name)
			if err != nil {
				return discoveryResolvedType{}, err
			}
			if found {
				break
			}
			// Resolve a class alias used as a declaration qualifier while
			// preserving the alias target's lexical declaration scope.
			if prefix, ok := x.qualifiedAlias(name); ok {
				a, found = prefix, true
				break
			}
			inlineClass, err := x.inlineClassSpelling(name)
			if err != nil {
				return discoveryResolvedType{}, err
			}
			if inlineClass != "" {
				a, found = discoveryAlias{spelling: "::" + inlineClass}, true
				break
			}
			if search == "" {
				break
			}
			if k := strings.LastIndex(search, "::"); k >= 0 {
				search = search[:k]
			} else {
				search = ""
			}
		}
		if !found {
			return discoveryResolvedType{strings.Join(strings.Fields(t), " "), scope}, nil
		}
		if publicOnly && a.access != "" && a.access != "public" {
			return discoveryResolvedType{}, fmt.Errorf("native declaration qualifier is not public")
		}
		t, scope = a.spelling, a.scope
	}
	return discoveryResolvedType{}, fmt.Errorf("native type alias depth exceeds limit")
}
