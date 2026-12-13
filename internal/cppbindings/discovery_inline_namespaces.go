package cppbindings

import (
	"fmt"
	"strings"
)

// Check every qualifier, since an alias can name an enclosing namespace.
// Clang resolves the target later. The AST's short target name alone cannot
// distinguish equally named namespaces in different parts of the header.
func (x discoveryIndex) hasNamespaceAlias(symbol string) bool {
	for at := strings.LastIndex(symbol, "::"); at >= 0; at = strings.LastIndex(symbol[:at], "::") {
		if x.hasNamespaceName(symbol[:at], x.namespaceAliases) {
			return true
		}
	}
	return false
}

func (x discoveryIndex) hasNamespaceName(symbol string, names map[string]bool) bool {
	if names[symbol] {
		return true
	}
	owner, name, qualified := discoveryMemberParts(symbol)
	if !qualified {
		return false
	}
	for _, scope := range x.inlineNamespaceScopes(owner) {
		if names[discoveryQualified(scope, name)] {
			return true
		}
	}
	return false
}

// Keep each declaration in its lexical namespace for type resolution. Lookup
// may reach it through an enclosing namespace, but the signature probe still
// uses the original requested spelling and lets Clang check name lookup.
func (x discoveryIndex) inlineNamespaceCandidates(symbol string) []discoveryFunction {
	owner, member, qualified := discoveryMemberParts(symbol)
	if !qualified {
		return nil
	}
	var candidates []discoveryFunction
	for _, scope := range x.inlineNamespaceScopes(owner) {
		candidates = append(candidates, x.functions[discoveryQualified(scope, member)]...)
	}
	return candidates
}

// Clang can print a type alias using the public namespace spelling even
// when the declaration itself belongs to an inline namespace.
func (x discoveryIndex) inlineNamespaceAlias(name string) (discoveryAlias, bool, error) {
	owner, member, qualified := discoveryMemberParts(name)
	if !qualified {
		return discoveryAlias{}, false, nil
	}
	var alias discoveryAlias
	found := false
	for _, scope := range x.inlineNamespaceScopes(owner) {
		if candidate, ok := x.aliases[discoveryQualified(scope, member)]; ok {
			if found {
				return discoveryAlias{}, false, fmt.Errorf("ambiguous native type alias %s", name)
			}
			alias, found = candidate, true
		}
	}
	return alias, found, nil
}

// Clang's type spellings may omit an inline namespace from the enum name,
// even when the declaration is indexed in its lexical namespace.
func (x discoveryIndex) inlineNamespaceEnum(name string) (string, error) {
	if len(x.inlineChildren) == 0 {
		return "", nil
	}
	owner, member, qualified := discoveryMemberParts(name)
	scopes := x.visibleInlineScopes([]string{""})
	if qualified {
		scopes = x.inlineNamespaceScopes(owner)
	} else {
		member = name
	}
	var result string
	for _, scope := range scopes {
		candidate := discoveryQualified(scope, member)
		if _, found := x.enums[candidate]; !found {
			continue
		}
		if result != "" {
			return "", fmt.Errorf("ambiguous native enum declaration: %s", name)
		}
		result = candidate
	}
	return result, nil
}

// Clang can omit inline namespaces in class-qualified signature types.
// Recover the lexical class qualifier before resolving a nested type.
func (x discoveryIndex) inlineClassSpelling(name string) (string, error) {
	if len(x.inlineChildren) == 0 || !validDiscoveryTypeName(name) {
		return "", nil
	}
	for cut := strings.LastIndex(name, "::"); cut >= 0; cut = strings.LastIndex(name[:cut], "::") {
		namespace := name[:cut]
		class, _, _ := strings.Cut(name[cut+2:], "::")
		prefix := discoveryQualified(namespace, class)
		if _, direct := x.classes[prefix]; direct {
			return "", nil
		}
		var match string
		for _, scope := range x.inlineNamespaceScopes(namespace) {
			candidate := discoveryQualified(scope, class)
			if _, found := x.classes[candidate]; !found {
				continue
			}
			if match != "" {
				return "", fmt.Errorf("ambiguous native class declaration: %s", prefix)
			}
			match = candidate
		}
		if match != "" {
			return match + name[len(prefix):], nil
		}
	}
	return "", nil
}

func (x discoveryIndex) inlineNamespaceScopes(owner string) []string {
	if len(x.inlineChildren) == 0 {
		return nil
	}
	scopes := []string{""}
	for _, part := range strings.Split(owner, "::") {
		var next []string
		for _, scope := range x.visibleInlineScopes(scopes) {
			candidate := discoveryQualified(scope, part)
			if x.namespaces[candidate] {
				next = append(next, candidate)
			}
		}
		if len(next) == 0 {
			return nil
		}
		scopes = next
	}
	return x.visibleInlineScopes(scopes)
}

func (x discoveryIndex) visibleInlineScopes(roots []string) []string {
	seen := make(map[string]bool)
	var scopes []string
	var add func(string)
	add = func(scope string) {
		if seen[scope] {
			return
		}
		seen[scope] = true
		scopes = append(scopes, scope)
		for _, child := range x.inlineChildren[scope] {
			add(child)
		}
	}
	for _, root := range roots {
		add(root)
	}
	return scopes
}
