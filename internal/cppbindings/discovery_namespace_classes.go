package cppbindings

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"
)

func (x discoveryIndex) isDiscoveryClass(owner string) bool {
	canonical, err := x.canonical(owner, "")
	_, found := x.classes[strings.TrimPrefix(canonical, "::")]
	return err == nil && found
}

func queryNamespaceClassOwners(ctx context.Context, cancel context.CancelFunc, p DiscoveryPlan, o DiscoveryOptions,
	args []string, x discoveryIndex, root *discoveryNode, loaded map[string]bool, remaining *int) (bool, error) {
	seen := make(map[string]bool)
	roots := make(map[string][]string)
	for _, selection := range p.Functions {
		owner, _, _ := discoveryMemberParts(selection.Symbol)
		if selection.Kind == "enum-member" {
			owner, _, _ = discoveryMemberParts(owner)
		}
		if seen[owner] || !validDiscoveryTypeName(owner) || !x.hasNamespaceAlias(owner) ||
			x.hasNamespaceName(owner, x.namespaceAliases) || x.isDiscoveryClass(owner) {
			continue
		}
		seen[owner] = true
		source, probe, offset := discoveryClassProbe(p.Header, "", []string{owner})
		data, err := filteredDiscoveryDump(ctx, cancel, o.Clang, args, source, probe, remaining)
		if err != nil {
			// A namespace qualifier is a valid alternative to a class owner.
			// Its ordinary using probe still has to succeed. Keep transport,
			// deadline and AST limit errors as errors.
			var exit *exec.ExitError
			if ctx.Err() == nil && errors.As(err, &exit) && exit.ExitCode() == 1 {
				continue
			}
			return false, fmt.Errorf("resolve native class %s: %w", owner, err)
		}
		types, _, err := readClassProbe(data, probe, offset)
		if err != nil {
			return false, fmt.Errorf("resolve native class %s: %w", owner, err)
		}
		typ := types["owner0"]
		if typ.Kind != "RecordType" || typ.Decl == nil || typ.Decl.Kind != "CXXRecordDecl" {
			continue
		}
		spelling := strings.TrimPrefix(discoveryDeclaredType(typ.Type), "::")
		if validDiscoveryTypeName(spelling) {
			top, _, _ := strings.Cut(spelling, "::")
			roots[top] = append(roots[top], owner)
		}
	}

	for _, top := range slices.Sorted(maps.Keys(roots)) {
		owners := roots[top]
		source, probe, offset := discoveryClassProbe(p.Header, top, owners)
		data, err := filteredDiscoveryDump(ctx, cancel, o.Clang, args, source, top, remaining)
		if err != nil {
			return false, fmt.Errorf("capture native class declarations in %s: %w", top, err)
		}
		types, declarations, err := readClassProbe(data, probe, offset)
		if err != nil {
			return false, err
		}
		identities, err := discoveryRecordIdentities(declarations, top)
		if err != nil {
			return false, err
		}
		var aliases []discoveryNode
		groups := make(map[string]bool)
		for i, owner := range owners {
			typ := types[fmt.Sprintf("owner%d", i)]
			if typ.Kind != "RecordType" || typ.Decl == nil {
				return false, fmt.Errorf("Clang did not report the declaration of native class %s", owner)
			}
			record, found := identities[typ.Decl.ID]
			if !found {
				return false, fmt.Errorf("Clang did not report the declaration of native class %s", owner)
			}
			groups[record.group] = true
			if owner != record.name {
				aliases = append(aliases, discoveryNode{Kind: "TypeAliasDecl", Name: owner, Type: discoveryType{Qual: "::" + record.name}})
			}
		}
		// A short AST filter can also return a same-named namespace from
		// another scope. Keep the selected trees and their reopenings.
		root.Inner = slices.DeleteFunc(root.Inner, func(n discoveryNode) bool {
			return n.Name == top && (n.Kind == "NamespaceDecl" || n.Kind == "CXXRecordDecl")
		})
		for _, n := range declarations {
			if groups[discoveryDeclarationGroup(n)] {
				root.Inner = append(root.Inner, n)
			}
		}
		root.Inner = append(root.Inner, aliases...)
		loaded[top] = true
	}
	return len(roots) != 0, nil
}
