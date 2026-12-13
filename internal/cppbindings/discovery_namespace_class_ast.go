package cppbindings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Including the original top-level name in the filter's probe name lets
// Clang return the selected types and their declaration trees in one dump.
// Its declaration IDs are meaningful only within that invocation.
func discoveryClassProbe(header, top string, owners []string) (string, string, int) {
	probe := "__pomeranian_class_owners_" + top
	var source strings.Builder
	source.WriteString(discoveryTranslationUnit(header))
	source.WriteString("namespace ")
	offset := source.Len()
	fmt.Fprintf(&source, "%s {\n", probe)
	for i, owner := range owners {
		fmt.Fprintf(&source, "using owner%d = ::%s;\n", i, owner)
	}
	source.WriteString("}\n")
	return source.String(), probe, offset
}

func readClassProbe(data []byte, probe string, offset int) (map[string]discoveryNode, []discoveryNode, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var types map[string]discoveryNode
	var declarations []discoveryNode
	for {
		var n struct {
			discoveryNode
			Loc *discoveryLocation
		}
		err := decoder.Decode(&n)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("filtered Clang class AST: %w", err)
		}
		if n.Kind != "NamespaceDecl" || n.Name != probe || n.Loc == nil || n.Loc.File != "<stdin>" || n.Loc.Offset == nil || *n.Loc.Offset != offset {
			declarations = append(declarations, n.discoveryNode)
			continue
		}
		types = make(map[string]discoveryNode)
		for _, alias := range n.Inner {
			if alias.Kind == "TypeAliasDecl" {
				types[alias.Name] = transparentDiscoveryType(alias)
			}
		}
	}
	if types == nil {
		return nil, nil, fmt.Errorf("Clang did not report the native class probe")
	}
	return types, declarations, nil
}

type discoveryRecordIdentity struct{ name, group string }

func discoveryDeclarationGroup(n discoveryNode) string {
	if n.Kind == "NamespaceDecl" && n.OriginalNamespace != nil {
		return n.OriginalNamespace.ID
	}
	return n.ID
}

func discoveryRecordIdentities(nodes []discoveryNode, top string) (map[string]discoveryRecordIdentity, error) {
	identities := make(map[string]discoveryRecordIdentity)
	visited := 0
	var visit func(discoveryNode, string, string, int) error
	visit = func(n discoveryNode, scope, group string, depth int) error {
		visited++
		if visited > 250000 || depth > 256 {
			return fmt.Errorf("Clang declaration inventory exceeds limits")
		}
		if n.Implicit || n.Name == "" && n.Kind != "LinkageSpecDecl" {
			return nil
		}
		qualified := scope
		switch n.Kind {
		case "CXXRecordDecl":
			qualified = discoveryQualified(scope, n.Name)
			if n.ID != "" {
				identities[n.ID] = discoveryRecordIdentity{qualified, group}
			}
		case "NamespaceDecl":
			qualified = discoveryQualified(scope, n.Name)
		case "LinkageSpecDecl":
		default:
			return nil
		}
		for _, child := range n.Inner {
			if err := visit(child, qualified, group, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	for _, n := range nodes {
		if n.Name == top && (n.Kind == "NamespaceDecl" || n.Kind == "CXXRecordDecl") {
			if err := visit(n, "", discoveryDeclarationGroup(n), 0); err != nil {
				return nil, err
			}
		}
	}
	return identities, nil
}
