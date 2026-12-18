package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"slices"
	"strings"
)

func discoveryMemberAccess(parent, member string) string {
	if parent != "public" {
		return parent
	}
	return member
}

func (x discoveryIndex) classValueType(header, identity string) (kir.Type, bool, error) {
	c, found := x.classes[identity]
	if !found {
		return "", false, nil
	}
	if c.access != "public" {
		return "", true, fmt.Errorf("native class is not public: %s", identity)
	}
	return kir.NativeObjectType(header, identity), true, nil
}

// An alias may qualify a nested class, enum, alias or member. The resolver
// follows the longest known qualifier and keeps the target's lexical scope.
func (x discoveryIndex) qualifiedAlias(name string) (discoveryAlias, bool) {
	for at := strings.LastIndex(name, "::"); at >= 0; at = strings.LastIndex(name[:at], "::") {
		if a, found := x.aliases[name[:at]]; found {
			if !validDiscoveryTypeName(strings.TrimPrefix(a.spelling, "::")) {
				return discoveryAlias{}, false
			}
			a.spelling += name[at:]
			return a, true
		}
	}
	return discoveryAlias{}, false
}

func (x discoveryIndex) memberCandidates(symbol string) ([]discoveryFunction, error) {
	candidates, _, err := x.lookupMemberCandidates(symbol, false)
	return candidates, err
}

func (x discoveryIndex) lookupMemberCandidates(symbol string, selectImplicitDefault bool) ([]discoveryFunction, []string, error) {
	if candidates := x.usingOverloads[symbol]; len(candidates) != 0 {
		return candidates, nil, nil
	}
	if candidates := x.inlineNamespaceCandidates(symbol); len(candidates) != 0 {
		return candidates, nil, nil
	}
	owner, member, found := discoveryMemberParts(symbol)
	if !found {
		return x.functions[symbol], nil, nil
	}
	conversion, isConversion := kir.NativeScalarConversionType(member)
	if !isConversion && member != "operator=" {
		if direct := x.functions[symbol]; len(direct) != 0 && len(x.classes[owner].usings[member]) == 0 {
			return direct, nil, nil
		}
	}
	resolved, err := x.resolveAliasAccess(owner, "", true)
	if err != nil {
		return nil, nil, err
	}
	canonical := strings.TrimPrefix(resolved.spelling, "::")
	if isConversion {
		return x.scalarConversionCandidates(canonical, member, conversion)
	}
	// Alias::Alias is also a constructor selector. Keep any same-named native
	// member as a candidate so the ordinary overload checks detect ambiguity.
	nativeName := discoveryShortName(canonical)
	if member != nativeName && member != discoveryShortName(owner) &&
		(validDiscoveryTypeName(member) || kir.NativeOperatorName(member)) {
		budget := 4096
		candidates, missing, err := x.classMembers(canonical, member, &budget)
		if member == "operator=" {
			// Implicit assignment participates in name lookup only. Native
			// move and copy semantics stay under the owner contract.
			candidates = slices.DeleteFunc(slices.Clone(candidates), func(f discoveryFunction) bool {
				return f.node.Implicit
			})
		}
		return candidates, missing, err
	}
	if _, class := x.classes[canonical]; class && (member == nativeName || member == discoveryShortName(owner)) {
		budget := 4096
		constructors, missing, err := x.visibleConstructors(canonical, &budget, selectImplicitDefault)
		if err != nil || len(missing) != 0 || member == nativeName {
			return constructors, missing, err
		}
		// An alias spelling may also select a same-named ordinary member.
		direct := x.functions[discoveryQualified(canonical, member)]
		return append(append([]discoveryFunction(nil), direct...), constructors...), nil, nil
	}
	candidates := append([]discoveryFunction(nil), x.functions[discoveryQualified(canonical, member)]...)
	if member == discoveryShortName(owner) && member != nativeName {
		candidates = append(candidates, x.functions[discoveryQualified(canonical, nativeName)]...)
	}
	return candidates, nil, nil
}
