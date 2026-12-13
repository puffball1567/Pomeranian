package cppbindings

import (
	"fmt"
	"strings"
)

func (x discoveryIndex) inheritedMembers(owner, member string, budget *int) ([]discoveryFunction, []string, error) {
	declaringClass, needed, err := x.inheritedMemberClass(owner, member, budget, func(class discoveryClass) bool {
		return class.names[member]
	})
	if declaringClass == "" || err != nil {
		return nil, needed, err
	}
	local, missing, err := x.localClassMembers(declaringClass, member, budget)
	if err != nil || len(missing) != 0 {
		return nil, missing, err
	}
	return rebaseDiscoveryMethods(local, owner), nil, nil
}

// Name lookup considers inaccessible branches too. A local declaration
// stops lookup into that branch's bases. When all paths find the same
// declaration, the generated C++ checks the actual base subobject.
func (x discoveryIndex) inheritedMemberClass(owner, member string, budget *int, declares func(discoveryClass) bool) (string, []string, error) {
	if root, found := x.classes[owner]; !found || root.access != "public" || len(root.bases) == 0 || declares(root) {
		return "", nil, nil
	}
	visited := make(map[string]bool)
	missing := make(map[string]bool)
	var needed []string
	var declaringClass string
	var accessible, ambiguous, incomplete bool
	var visit func(string, bool, int) error
	visit = func(current string, publicPath bool, depth int) error {
		*budget -= 1
		if *budget < 0 || depth > 64 {
			return fmt.Errorf("native base lookup exceeds declaration limits")
		}
		if previous, seen := visited[current]; seen && (previous || !publicPath) {
			return nil
		}
		visited[current] = publicPath
		class, found := x.classes[current]
		if !found {
			if !missing[current] {
				missing[current] = true
				needed = append(needed, current)
			}
			return nil
		}
		if declares(class) {
			if declaringClass != "" && declaringClass != current {
				ambiguous = true
			}
			declaringClass = current
			accessible = accessible || publicPath
			return nil
		}
		for _, base := range class.bases {
			name, ok := x.resolveDiscoveryBase(base.Type, current)
			if !ok {
				incomplete = true
				continue
			}
			if err := visit(name, publicPath && base.Access == "public", depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(owner, true, 0); err != nil {
		return "", nil, err
	}
	if len(needed) != 0 {
		return "", needed, nil
	}
	if ambiguous {
		return "", nil, fmt.Errorf("ambiguous inherited native member %s", member)
	}
	if incomplete || declaringClass == "" {
		return "", nil, nil
	}
	if !accessible || x.classes[declaringClass].access != "public" {
		return "", nil, fmt.Errorf("inherited native member %s is not public", member)
	}
	return declaringClass, nil, nil
}

func (x discoveryIndex) resolveDiscoveryBase(t discoveryType, owner string) (string, bool) {
	spelling := t.Qual
	if t.Desugared != "" {
		spelling = "::" + strings.TrimPrefix(t.Desugared, "::")
	}
	scope, _, _ := discoveryMemberParts(owner)
	return x.resolveDiscoveryClass(spelling, scope)
}

func (x discoveryIndex) resolveDiscoveryClass(spelling, scope string) (string, bool) {
	canonical, err := x.canonical(spelling, scope)
	base := strings.TrimPrefix(canonical, "::")
	if err != nil || !validDiscoveryTypeName(base) {
		return "", false
	}
	return base, true
}
