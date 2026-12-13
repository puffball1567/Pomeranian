package cppbindings

import "strings"

// A using declaration's written qualifier can be relative, an alias, or
// another re-export. The EnumType on Clang's shadow records the resolved enum
// and can be matched to its definition even across separate filtered queries.
func (x discoveryIndex) indexNamespaceEnumUsing(node discoveryNode, scope string) {
	if scope == "" || node.Target == nil ||
		!validDiscoveryTypeName(node.Target.Name) {
		return
	}
	name := discoveryQualified(scope, node.Target.Name)
	switch node.Target.Kind {
	case "TypeAliasDecl", "TypedefDecl":
		if identity := transparentEnumType(node); identity != "" {
			x.aliases[name] = discoveryAlias{spelling: "::" + identity}
		} else {
			x.usingTypeAliases[name] = true
		}
		return
	case "EnumDecl":
	default:
		return
	}
	for _, child := range node.Inner {
		if child.Kind != "EnumType" {
			continue
		}
		identity := strings.TrimPrefix(discoveryDeclaredType(child.Type), "::")
		if validDiscoveryTypeName(identity) {
			x.aliases[name] = discoveryAlias{spelling: "::" + identity}
		}
		return
	}
}
