package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"slices"
	"strings"
)

type discoveryEnum struct {
	node          discoveryNode
	scope, access string
}

func (x discoveryIndex) indexEnum(n discoveryNode, scope, access string, depth int, nodes *int) error {
	if n.Name == "" || n.Implicit {
		return nil
	}
	if depth > 256 {
		return fmt.Errorf("Clang declaration inventory exceeds limits")
	}
	name := discoveryQualified(scope, n.Name)
	if identity := discoveryEnumIdentity(n); identity != "" && identity != name &&
		identity != discoveryQualified(x.enumPublicScope(scope), n.Name) {
		// A filtered query can return a same-named nested namespace as
		// a separate tree. Its enum members still carry the real scope.
		return nil
	}
	old, exists := x.enums[name]
	if exists && (discoveryScopedEnum(old.node) != discoveryScopedEnum(n) || discoveryEnumBase(old.node) != discoveryEnumBase(n) || old.access != access) {
		return fmt.Errorf("conflicting enum declarations: %s", name)
	}
	// A forward declaration must not hide the definition's member inventory.
	if !exists || len(n.Inner) > len(old.node.Inner) {
		x.enums[name] = discoveryEnum{n, scope, access}
	}
	for range n.Inner {
		*nodes = *nodes + 1
		if *nodes > 250000 {
			return fmt.Errorf("Clang declaration inventory exceeds limits")
		}
	}
	return nil
}

func (x discoveryIndex) enumPublicScope(scope string) string {
	var lexical, public string
	for _, part := range strings.Split(scope, "::") {
		next := discoveryQualified(lexical, part)
		if !slices.Contains(x.inlineChildren[lexical], next) {
			public = discoveryQualified(public, part)
		}
		lexical = next
	}
	return public
}

func (x discoveryIndex) enumValueType(header, symbol string, e discoveryEnum, types map[string]kir.Type) (kir.Type, error) {
	if e.access != "public" {
		return "", fmt.Errorf("native enum is not public: %s", symbol)
	}
	if !discoveryScopedEnum(e.node) && discoveryEnumBase(e.node) == "" {
		return "", fmt.Errorf("native enum requires a fixed underlying integer type: %s", symbol)
	}
	base := discoveryEnumBase(e.node)
	base, err := x.canonical(base, e.scope)
	if err != nil {
		return "", err
	}
	typ := types[base]
	switch typ {
	case kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64:
		if !discoveryScopedEnum(e.node) {
			return kir.NativeUnscopedEnumType(header, symbol, typ), nil
		}
		return kir.NativeEnumType(header, symbol, typ), nil
	default:
		return "", fmt.Errorf("native enum %s has no exact supported underlying integer mapping: %s", symbol, base)
	}
}

func discoveryScopedEnum(n discoveryNode) bool { return n.EnumTag == "class" || n.EnumTag == "struct" }
func discoveryEnumIdentity(n discoveryNode) string {
	for _, member := range n.Inner {
		if member.Kind != "EnumConstantDecl" {
			continue
		}
		if member.Type.Desugared != "" {
			return strings.TrimPrefix(member.Type.Desugared, "::")
		}
		return strings.TrimPrefix(member.Type.Qual, "::")
	}
	return ""
}

func discoveryEnumBase(n discoveryNode) string {
	if n.EnumBase.Desugared != "" {
		return n.EnumBase.Desugared
	}
	return n.EnumBase.Qual
}

func (x discoveryIndex) enumMemberDefinition(p DiscoveryPlan, s DiscoverySelection, types map[string]kir.Type) (definition, error) {
	at := strings.LastIndex(s.Symbol, "::")
	if at < 0 {
		return definition{}, fmt.Errorf("enum-member requires a qualified enumerator")
	}
	owner, member := s.Symbol[:at], s.Symbol[at+2:]
	resolved, err := x.resolveAliasAccess(owner, "", true)
	if err != nil {
		return definition{}, err
	}
	canonical := strings.TrimPrefix(resolved.spelling, "::")
	e, found := x.enums[canonical]
	if !found {
		return definition{}, fmt.Errorf("native enum declaration not found: %s", owner)
	}
	typ, err := x.enumValueType(p.Header, canonical, e, types)
	if err != nil {
		return definition{}, err
	}
	for _, n := range e.node.Inner {
		if n.Kind == "EnumConstantDecl" && n.Name == member {
			contract := discoveryContract(p, s)
			contract.Symbol = canonical + "::" + member
			contract.Effects = "pure"
			contract.ResultPassing = "enum-member"
			return definition{Name: s.Name, Parameters: []kir.Value{}, Result: typ, Contract: contract}, nil
		}
	}
	return definition{}, fmt.Errorf("native enum member not found: %s", s.Symbol)
}
