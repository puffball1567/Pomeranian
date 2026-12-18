package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

type discoveredEnum struct {
	name, symbol string
	enumBinding
}

type enumBinding struct {
	typ     kir.Type
	header  string
	members []string
}

func (x discoveryIndex) automaticEnum(header, symbol string, types map[string]kir.Type) (enumBinding, bool, error) {
	scope, name, qualified := discoveryMemberParts(symbol)
	scopes := x.visibleInlineScopes([]string{""})
	if qualified {
		scopes = x.inlineNamespaceScopes(scope)
		if len(scopes) == 0 {
			scopes = []string{scope}
		}
	} else {
		name = symbol
	}
	var identity string
	for _, scope := range scopes {
		candidate := discoveryQualified(scope, name)
		resolved, err := x.resolveAliasAccess("::"+candidate, "", true)
		if err != nil {
			return enumBinding{}, false, err
		}
		candidate = strings.TrimPrefix(resolved.spelling, "::")
		if _, found := x.enums[candidate]; !found {
			continue
		}
		if identity != "" && identity != candidate {
			return enumBinding{}, false, fmt.Errorf("ambiguous native enum declaration: %s", symbol)
		}
		identity = candidate
	}
	if identity == "" {
		return enumBinding{}, false, nil
	}
	functions, err := x.memberCandidates(symbol)
	if err != nil {
		return enumBinding{}, false, err
	}
	if len(functions) != 0 {
		return enumBinding{}, false, fmt.Errorf("ambiguous C++ import names both an enum and a function: %s", symbol)
	}
	decl := x.enums[identity]
	typ, err := x.enumValueType(header, identity, decl, types)
	if err != nil {
		return enumBinding{}, false, err
	}
	binding := enumBinding{typ: typ, header: header}
	for _, node := range decl.node.Inner {
		if node.Kind == "EnumConstantDecl" && validDiscoveryTypeName(node.Name) {
			binding.members = append(binding.members, node.Name)
		}
	}
	return binding, true, nil
}
