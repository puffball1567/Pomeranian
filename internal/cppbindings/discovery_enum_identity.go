package cppbindings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type enumDeclarationSite struct {
	file   string
	offset int
}

type enumDefinitionProof struct {
	site   enumDeclarationSite
	values string
}

type enumDeclarationProof struct {
	first      enumDeclarationSite
	definition enumDefinitionProof
	members    []string
}

type enumProbeNode struct {
	ID       string          `json:"id"`
	Previous string          `json:"previousDecl"`
	Kind     string          `json:"kind"`
	Name     string          `json:"name"`
	Base     json.RawMessage `json:"fixedUnderlyingType"`
	Loc      *discoveryLocation
	Range    struct{ Begin, End discoveryLocation }
	Decl     struct{ ID string } `json:"decl"`
	Value    json.RawMessage     `json:"value"`
	Inner    []enumProbeNode     `json:"inner"`
}

func verifyEnumDeclaration(ctx context.Context, cancel context.CancelFunc, clang string, args []string, header, symbol, name string, remaining *int) (enumDeclarationProof, error) {
	parts := strings.Split(name, "::")
	alias := parts[len(parts)-1] + "_pomeranian_enum_type"
	qualifier := strings.Join(append([]string{"__pomeranian_enum_probe"}, parts[:len(parts)-1]...), "::")
	// The qualified alias name contains the filter. Its EnumType anchors the
	// exact lookup in the same Clang process as the redeclaration chain.
	source := discoveryTranslationUnit(header) + "namespace " + qualifier + " { using "
	offset := len(source)
	source += alias + " = ::" + symbol + "; }\n"
	data, err := filteredDiscoveryDump(ctx, cancel, clang, args, source, name, remaining)
	if err != nil {
		return enumDeclarationProof{}, err
	}
	return readEnumDeclarationProof(data, alias, offset)
}

func readEnumDeclarationProof(data []byte, alias string, offset int) (enumDeclarationProof, error) {
	decls := make(map[string]enumProbeNode)
	next := make(map[string]string)
	var selected string
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var n enumProbeNode
		if err := decoder.Decode(&n); err != nil {
			if err == io.EOF {
				break
			}
			return enumDeclarationProof{}, fmt.Errorf("filtered Clang enum AST: %w", err)
		}
		if n.Kind == "TypeAliasDecl" && n.Name == alias && n.Loc != nil && n.Loc.File == "<stdin>" && n.Loc.Offset != nil && *n.Loc.Offset == offset {
			selected = n.referencedEnum()
		}
		if n.Kind == "EnumDecl" && n.ID != "" && len(n.Base) != 0 {
			decls[n.ID] = n
			if n.Previous != "" {
				next[n.Previous] = n.ID
			}
		}
	}

	root := selected
	for steps := 0; ; steps++ {
		n, found := decls[root]
		if !found || steps >= len(decls) {
			return enumDeclarationProof{}, nil
		}
		if n.Previous == "" {
			break
		}
		root = n.Previous
	}
	var proof enumDeclarationProof
	for id, steps := root, 0; id != ""; id, steps = next[id], steps+1 {
		if steps >= len(decls) {
			return enumDeclarationProof{}, nil
		}
		n := decls[id]
		site, closed, ok := n.enumSite()
		if !ok {
			return enumDeclarationProof{}, nil
		}
		for _, child := range n.Inner {
			if !closed && child.Kind == "EnumConstantDecl" {
				return enumDeclarationProof{}, nil
			}
		}
		if steps == 0 {
			proof.first = site
		}
		if closed {
			members, values, ok := n.enumValues()
			if !ok || proof.definition.site.file != "" {
				return enumDeclarationProof{}, nil
			}
			proof.definition = enumDefinitionProof{site, values}
			proof.members = members
		}
	}
	return proof, nil
}

func (n enumProbeNode) referencedEnum() string {
	for len(n.Inner) == 1 {
		n = n.Inner[0]
		if n.Kind == "EnumType" {
			return n.Decl.ID
		}
	}
	return ""
}

func (n enumProbeNode) enumValues() ([]string, string, bool) {
	var names []string
	var values strings.Builder
	for _, member := range n.Inner {
		if member.Kind != "EnumConstantDecl" {
			continue
		}
		if validDiscoveryTypeName(member.Name) {
			names = append(names, member.Name)
		}
		values.WriteString(member.Name)
		values.WriteByte(0)
		// An implicit value is fixed by the preceding entries. Clang reports
		// the actual evaluation of each explicit initializer.
		for _, expr := range member.Inner {
			if strings.HasSuffix(expr.Kind, "Attr") {
				continue
			}
			var value string
			if expr.Kind != "ConstantExpr" || json.Unmarshal(expr.Value, &value) != nil || value == "" {
				return nil, "", false
			}
			values.WriteString(value)
		}
		values.WriteByte(0)
	}
	return names, values.String(), true
}
