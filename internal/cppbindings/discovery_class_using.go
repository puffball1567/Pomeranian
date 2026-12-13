package cppbindings

import "fmt"

type discoveryClassUsing struct {
	base, access string
	targets      []discoveryDeclRef
	constructors []discoveryDeclRef
}

func (x discoveryIndex) classMembers(owner, member string, budget *int) ([]discoveryFunction, []string, error) {
	local, missing, err := x.localClassMembers(owner, member, budget)
	if err != nil || len(missing) != 0 || len(local) != 0 {
		return local, missing, err
	}
	return x.inheritedMembers(owner, member, budget)
}

func (x discoveryIndex) localClassMembers(owner, member string, budget *int) ([]discoveryFunction, []string, error) {
	direct := x.functions[discoveryQualified(owner, member)]
	usings := x.classes[owner].usings[member]
	if len(usings) == 0 {
		return direct, nil, nil
	}
	methods := append([]discoveryFunction(nil), direct...)
	var missing []string
	for _, using := range usings {
		*budget -= 1
		if *budget < 0 {
			return nil, nil, fmt.Errorf("native class using lookup exceeds declaration limits")
		}
		// Clang's shadows include only the declarations that survived hiding
		// by a directly declared member in this class.
		wanted := make(map[string]bool)
		for _, target := range using.targets {
			switch target.Kind {
			case "CXXMethodDecl", "CXXConversionDecl":
				if target.Type == nil || target.Type.Qual == "" {
					return nil, nil, fmt.Errorf("Clang omitted a method type for %s", member)
				}
				wanted[target.Type.Qual] = true
			case "FunctionTemplateDecl":
				methods = append(methods, discoveryFunction{node: discoveryNode{Kind: target.Kind, Name: member},
					owner: owner, access: using.access, template: true})
			}
		}
		if len(wanted) == 0 {
			continue
		}
		base, unresolved, err := x.classUsingBase(using.base, owner, budget)
		if err != nil {
			return nil, nil, err
		}
		if len(unresolved) != 0 {
			missing = append(missing, unresolved...)
			continue
		}
		if _, found := x.classes[base]; !found {
			missing = append(missing, base)
			continue
		}
		candidates, missingBases, err := x.classMembers(base, member, budget)
		if err != nil {
			return nil, nil, err
		}
		if len(missingBases) != 0 {
			missing = append(missing, missingBases...)
			continue
		}
		matches := make(map[string]discoveryFunction)
		for _, candidate := range candidates {
			if !isDiscoveryMethod(candidate.node) || !wanted[candidate.node.Type.Qual] {
				continue
			}
			signature := candidate.node.Type.Qual
			if previous, found := matches[signature]; found {
				if previous.node.Mangled != candidate.node.Mangled || previous.declaringClass != candidate.declaringClass {
					return nil, nil, fmt.Errorf("ambiguous native class using target %s::%s", using.base, member)
				}
				continue
			}
			matches[signature] = candidate
			candidate.access = using.access
			methods = append(methods, rebaseDiscoveryMethod(candidate, owner))
		}
		if len(matches) != len(wanted) {
			return nil, nil, fmt.Errorf("unable to match Clang's class using targets for %s::%s", using.base, member)
		}
	}
	if len(missing) != 0 {
		return nil, missing, nil
	}
	return methods, nil, nil
}

func rebaseDiscoveryMethods(methods []discoveryFunction, owner string) []discoveryFunction {
	var rebased []discoveryFunction
	for _, method := range methods {
		if isDiscoveryMethod(method.node) || method.template {
			rebased = append(rebased, rebaseDiscoveryMethod(method, owner))
		}
	}
	return rebased
}

func isDiscoveryMethod(n discoveryNode) bool {
	return n.Kind == "CXXMethodDecl" || n.Kind == "CXXConversionDecl"
}

func rebaseDiscoveryMethod(method discoveryFunction, owner string) discoveryFunction {
	if method.declaringClass == "" && method.owner != owner {
		method.declaringClass = method.owner
	}
	method.owner = owner
	return method
}
