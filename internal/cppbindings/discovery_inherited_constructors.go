package cppbindings

import "fmt"

func (x discoveryIndex) visibleConstructors(owner string, budget *int, selectImplicitDefault bool) ([]discoveryFunction, []string, error) {
	candidates, missing, err := x.constructorCandidates(owner, budget)
	if err != nil || len(missing) != 0 {
		return nil, missing, err
	}
	var visible []discoveryFunction
	for _, candidate := range candidates {
		if candidate.node.Implicit {
			continue
		}
		// Default construction of the derived type is independent of any
		// default constructor that appears among Clang's inherited shadows.
		if candidate.scope != owner && !candidate.template && !hasDiscoveryConstructorParameters(candidate.node) {
			continue
		}
		visible = append(visible, candidate)
	}
	if selectImplicitDefault && x.classes[owner].hasImplicitDefaultConstructor() {
		// A dump can omit the declaration until it is needed. Its
		// exception specification, accessibility and deletion are resolved
		// by Clang when checking the actual emitted constructor adapter.
		class := x.classes[owner]
		node := discoveryNode{Kind: "CXXConstructorDecl", Name: discoveryShortName(owner),
			Defaulted: "default", Type: discoveryType{Qual: "void ()"}}
		visible = append(visible, discoveryFunction{node: node, owner: owner, scope: owner, access: class.access})
	}
	return visible, nil, nil
}

func (class discoveryClass) hasImplicitDefaultConstructor() bool {
	if class.needsImplicitDefault {
		return true
	}
	for _, candidate := range class.implicitConstructors {
		if !hasDiscoveryConstructorParameters(candidate.node) {
			return true
		}
	}
	return false
}

func hasDiscoveryConstructorParameters(node discoveryNode) bool {
	for _, parameter := range node.Inner {
		if parameter.Kind == "ParmVarDecl" {
			return true
		}
	}
	return false
}

func (x discoveryIndex) constructorCandidates(owner string, budget *int) ([]discoveryFunction, []string, error) {
	class, found := x.classes[owner]
	if !found {
		return nil, []string{owner}, nil
	}
	name := discoveryShortName(owner)
	candidates := append([]discoveryFunction(nil), x.functions[discoveryQualified(owner, name)]...)
	candidates = append(candidates, class.implicitConstructors...)
	var missing []string
	for _, using := range class.usings[name] {
		if len(using.constructors) == 0 {
			continue
		}
		*budget -= 1
		if *budget < 0 {
			return nil, nil, fmt.Errorf("native inherited constructor lookup exceeds declaration limits")
		}
		base, unresolved, err := x.classUsingBase(using.base, owner, budget)
		if err != nil {
			return nil, nil, err
		}
		if len(unresolved) != 0 {
			missing = append(missing, unresolved...)
			continue
		}
		if base == owner {
			return nil, nil, fmt.Errorf("native inherited constructor does not name a base class")
		}
		inherited, missingBases, err := x.constructorCandidates(base, budget)
		if err != nil {
			return nil, nil, err
		}
		if len(missingBases) != 0 {
			missing = append(missing, missingBases...)
			continue
		}
		matches, err := matchInheritedConstructors(inherited, using.constructors, owner, class.access)
		if err != nil {
			return nil, nil, err
		}
		candidates = append(candidates, matches...)
	}
	if len(missing) != 0 {
		return nil, missing, nil
	}
	return candidates, nil, nil
}

type discoveryConstructorKey struct{ name, kind, signature string }

func matchInheritedConstructors(candidates []discoveryFunction, targets []discoveryDeclRef, owner, access string) ([]discoveryFunction, error) {
	wanted := make(map[discoveryConstructorKey]bool)
	for _, target := range targets {
		wanted[inheritedConstructorTarget(target)] = false
	}
	var inherited []discoveryFunction
	for _, candidate := range candidates {
		node := candidate.node
		key := discoveryConstructorKey{node.Name, node.Kind, node.Type.Qual}
		if _, found := wanted[key]; !found {
			continue
		}
		wanted[key] = true
		candidate.owner = owner
		// A constructor keeps the access of its original declaration.
		// The access section of the using declaration affects methods only.
		candidate.access = discoveryMemberAccess(access, candidate.access)
		inherited = append(inherited, candidate)
	}
	for _, target := range targets {
		if !wanted[inheritedConstructorTarget(target)] {
			return nil, fmt.Errorf("unable to match Clang's inherited constructor of %s from %s", owner, target.Name)
		}
	}
	return inherited, nil
}

func inheritedConstructorTarget(target discoveryDeclRef) discoveryConstructorKey {
	signature := ""
	if target.Type != nil {
		signature = target.Type.Qual
	}
	return discoveryConstructorKey{target.Name, target.Kind, signature}
}
