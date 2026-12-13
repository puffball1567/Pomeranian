package cppbindings

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const namespaceEnumAliasProbe = "__pomeranian_using_enum_aliases"

// Resolve public type names through namespace aliases, using declarations
// and class lookup. Clang's type reference preserves the original enum.
func queryDiscoveryEnumAliases(ctx context.Context, cancel context.CancelFunc, p DiscoveryPlan, o DiscoveryOptions, args []string,
	x discoveryIndex, exposedTypes []string, probed map[string]bool, remaining *int) ([]discoveryNode, error) {
	requested := make(map[string]bool)
	for _, symbol := range exposedTypes {
		requested[symbol] = true
	}
	for _, selection := range p.Functions {
		x.addClassQualifiedSignatureTypes(selection, requested)
		if !selection.scalarOnly && selection.Kind != "enum-member" {
			continue
		}
		symbol := selection.Symbol
		if selection.Kind == "enum-member" {
			symbol, _, _ = discoveryMemberParts(symbol)
		}
		class, _, _ := discoveryMemberParts(symbol)
		_, direct := x.enums[symbol]
		classOwner := x.isDiscoveryClass(class)
		classLookup := !direct && classOwner
		if classLookup {
			resolved, err := x.resolveAliasAccess(symbol, "", true)
			if err != nil {
				// Existing lookup reports an inaccessible indexed qualifier.
				continue
			}
			if _, known := x.enums[strings.TrimPrefix(resolved.spelling, "::")]; known && selection.Kind == "enum-member" {
				classLookup = false
			}
		}
		if x.hasNamespaceName(symbol, x.usingTypeAliases) ||
			classLookup ||
			selection.Kind == "enum-member" && x.hasNamespaceAlias(symbol) && !classOwner {
			requested[symbol] = true
		}
	}
	for symbol := range requested {
		if probed[symbol] {
			delete(requested, symbol)
		}
	}
	if len(requested) == 0 {
		return nil, nil
	}
	if len(requested)+len(probed) > 2*MaxFunctions+1 {
		return nil, fmt.Errorf("discovery enum type query inventory exceeds limits")
	}

	var source strings.Builder
	source.WriteString(discoveryTranslationUnit(p.Header))
	fmt.Fprintf(&source, "namespace %s {\n", namespaceEnumAliasProbe)
	probes := make(map[string]string, len(requested))
	for i, symbol := range slices.Sorted(maps.Keys(requested)) {
		name := fmt.Sprintf("alias%d", i)
		probes[name] = symbol
		probed[symbol] = true
		fmt.Fprintf(&source, "using %s = ::%s;\n", name, symbol)
	}
	source.WriteString("}\n")
	data, err := filteredDiscoveryDump(ctx, cancel, o.Clang, args, source.String(), namespaceEnumAliasProbe, remaining)
	if err != nil {
		return nil, fmt.Errorf("resolve C++ enum type names: %w", err)
	}
	nodes, err := discoveryJSONStream(data)
	if err != nil {
		return nil, err
	}
	var resolved []discoveryNode
	for _, n := range nodes {
		if n.Kind != "NamespaceDecl" || n.Name != namespaceEnumAliasProbe {
			continue
		}
		for _, alias := range n.Inner {
			symbol := probes[alias.Name]
			if alias.Kind != "TypeAliasDecl" || symbol == "" || alias.Type.Qual != "::"+symbol {
				continue
			}
			if identity := transparentEnumType(alias); identity != "" && identity != symbol {
				resolved = append(resolved, discoveryNode{Kind: "TypeAliasDecl", Name: symbol, Type: discoveryType{Qual: "::" + identity}})
			}
		}
	}
	return resolved, nil
}

func transparentEnumType(n discoveryNode) string {
	n = transparentDiscoveryType(n)
	if n.Kind == "EnumType" {
		name := strings.TrimPrefix(discoveryDeclaredType(n.Type), "::")
		if validDiscoveryTypeName(name) {
			return name
		}
	}
	return ""
}

func transparentDiscoveryType(n discoveryNode) discoveryNode {
	for len(n.Inner) == 1 {
		n = n.Inner[0]
		switch n.Kind {
		case "ElaboratedType", "UsingType", "TypedefType", "ParenType":
		default:
			return n
		}
	}
	return discoveryNode{}
}
