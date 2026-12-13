package cppbindings

import (
	"context"
	"fmt"
	"slices"
)

const discoveredUsingFunctions = "PomeranianUsingFunctions"

func queryNamespaceUsingDeclarations(ctx context.Context, cancel context.CancelFunc, p DiscoveryPlan, o DiscoveryOptions, args []string,
	x discoveryIndex, remaining *int) ([]discoveryNode, []string, error) {
	if len(x.usingFunctions) == 0 && len(x.namespaceAliases) == 0 {
		return nil, nil, nil
	}
	var resolved []discoveryNode
	var types []string
	seen := make(map[string]bool)
	for _, selection := range p.Functions {
		symbol := selection.Symbol
		if seen[symbol] || selection.Kind == "enum-member" || !validDiscoveryTypeName(symbol) {
			continue
		}
		throughAlias := x.hasNamespaceAlias(symbol)
		if !throughAlias && !x.hasNamespaceName(symbol, x.usingFunctions) {
			continue
		}
		if throughAlias {
			owner, _, _ := discoveryMemberParts(symbol)
			if x.isDiscoveryClass(owner) {
				continue
			}
		}
		seen[symbol] = true
		leaf := discoveryShortName(symbol)
		probe := "__pomeranian_using_" + leaf
		source := discoveryTranslationUnit(p.Header) + "namespace "
		offset := len(source)
		source += probe + " { using ::" + symbol + "; }\n"
		data, err := filteredDiscoveryDump(ctx, cancel, o.Clang, args, source, leaf, remaining)
		if err != nil {
			return nil, nil, fmt.Errorf("resolve exposed C++ name %s: %w", symbol, err)
		}
		functions, hasType, err := readNamespaceUsingDeclarations(data, leaf, probe, offset)
		if err != nil {
			return nil, nil, fmt.Errorf("resolve exposed C++ name %s: %w", symbol, err)
		}
		if len(functions) == 1 && x.needsUsingEnumSignature(functions[0]) {
			if err := queryUsingEnumSignature(ctx, cancel, o, args, p.Header, symbol, &functions[0], remaining); err != nil {
				return nil, nil, err
			}
		}
		if len(functions) > 1 && slices.ContainsFunc(functions, x.needsUsingEnumSignature) {
			for _, selected := range p.Functions {
				if selected.Symbol != symbol {
					continue
				}
				overload, err := queryUsingEnumOverload(ctx, cancel, o, args, p.Header, selected, functions, remaining)
				if err != nil {
					return nil, nil, err
				}
				if overload.Kind != "" {
					resolved = append(resolved, discoveryNode{Kind: discoveredUsingEnumOverload, Name: selected.Name, Inner: []discoveryNode{overload}})
				}
			}
		}
		if len(functions) != 0 {
			resolved = append(resolved, discoveryNode{Kind: discoveredUsingFunctions, Name: symbol, Inner: functions})
		}
		if throughAlias && selection.scalarOnly && hasType {
			types = append(types, symbol)
		}
	}
	return resolved, types, nil
}

func (x discoveryIndex) indexUsingFunctions(entries []discoveryNode) {
	if len(entries) == 0 {
		return
	}
	// C++ mangled names carry lexical identity even when the public name
	// passes through a namespace alias or a using declaration.
	declared := make(map[string]discoveryFunction)
	for _, overloads := range x.functions {
		for _, f := range overloads {
			if f.owner == "" && f.linkage != "c" && f.node.Mangled != "" && f.node.Mangled != f.node.Name {
				if previous, found := declared[f.node.Mangled]; !found || previous.scope == "" {
					declared[f.node.Mangled] = f
				}
			}
		}
	}
	for _, entry := range entries {
		direct, _ := x.memberCandidates(entry.Name)
		for _, n := range entry.Inner {
			candidate := discoveryFunction{node: n, template: n.Kind == "FunctionTemplateDecl"}
			if known, ok := declared[n.Mangled]; ok {
				candidate.scope = known.scope
			}
			for _, known := range direct {
				if n.Mangled != "" && n.Mangled == known.node.Mangled {
					candidate = known
					break
				}
			}
			x.usingOverloads[entry.Name] = append(x.usingOverloads[entry.Name], candidate)
		}
	}
}
