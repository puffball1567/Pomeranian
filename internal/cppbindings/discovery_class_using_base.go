package cppbindings

import (
	"fmt"
	"strings"
)

func (x discoveryIndex) classUsingBase(spelling, owner string, budget *int) (string, []string, error) {
	local := discoveryQualified(owner, spelling)
	_, alias := x.aliases[local]
	_, nested := x.classes[local]
	if !strings.Contains(spelling, "::") && !alias && !nested {
		// Clang can print the injected name of an indirect base without its
		// namespace. Look in the base paths before using the enclosing scope.
		base, missing, err := x.injectedBaseName(spelling, owner, budget)
		if base != "" || len(missing) != 0 || err != nil {
			return base, missing, err
		}
	}
	base, ok := x.resolveDiscoveryClass(spelling, owner)
	if !ok {
		return "", nil, fmt.Errorf("unsupported native class using qualifier %s", spelling)
	}
	return base, nil, nil
}

func (x discoveryIndex) injectedBaseName(name, owner string, budget *int) (string, []string, error) {
	seen := make(map[string]bool)
	var missing []string
	var found string
	var visit func(string, int) error
	visit = func(current string, depth int) error {
		if depth > 64 {
			return fmt.Errorf("native class using base lookup exceeds declaration limits")
		}
		for _, base := range x.classes[current].bases {
			*budget -= 1
			if *budget < 0 {
				return fmt.Errorf("native class using base lookup exceeds declaration limits")
			}
			identity, ok := x.resolveDiscoveryBase(base.Type, current)
			if !ok || seen[identity] {
				continue
			}
			seen[identity] = true
			if discoveryShortName(identity) == name {
				if found != "" && found != identity {
					return fmt.Errorf("ambiguous native class using qualifier %s", name)
				}
				found = identity
				continue
			}
			if _, loaded := x.classes[identity]; !loaded {
				missing = append(missing, identity)
				continue
			}
			if err := visit(identity, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(owner, 0); err != nil {
		return "", nil, err
	}
	return found, missing, nil
}
