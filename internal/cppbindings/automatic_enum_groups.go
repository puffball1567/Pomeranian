package cppbindings

import "github.com/puffball1567/pomeranian/kir"

type observedEnumType struct {
	key   enumTypeKey
	typ   kir.Type
	proof enumDeclarationProof
}

type resolvedEnumType struct {
	typ     kir.Type
	members []string
}

// Exact definitions form their own groups. An opaque declaration joins a
// definition only if its declaration site identifies a single observed one.
func groupAutomaticEnumTypes(observations []observedEnumType, pinned map[kir.Type]bool) map[kir.Type]resolvedEnumType {
	type origin struct {
		key  enumTypeKey
		site enumDeclarationSite
	}
	type identity struct {
		origin
		definition enumDefinitionProof
	}
	definitions := make(map[origin]enumDefinitionProof)
	for _, e := range observations {
		if definition := e.proof.definition; definition.site.file != "" {
			key := origin{e.key, e.proof.first}
			if existing, found := definitions[key]; found && existing != definition {
				// A zero entry also prevents any later definition replacing the conflict.
				definitions[key] = enumDefinitionProof{}
			} else {
				definitions[key] = definition
			}
		}
	}
	groups := make(map[identity][]observedEnumType)
	for _, e := range observations {
		root := origin{e.key, e.proof.first}
		definition := e.proof.definition
		if definition.site.file == "" {
			definition = definitions[root]
		}
		if definition.site.file != "" {
			root.site = enumDeclarationSite{}
		}
		id := identity{root, definition}
		groups[id] = append(groups[id], e)
	}
	canonical := make(map[kir.Type]resolvedEnumType)
	for _, group := range groups {
		if chosen, ok := chooseEnumRepresentative(group, pinned); ok {
			for _, entry := range group {
				if entry.typ != chosen.typ {
					canonical[entry.typ] = resolvedEnumType{chosen.typ, chosen.proof.members}
				}
			}
		}
	}
	return canonical
}

func chooseEnumRepresentative(group []observedEnumType, pinned map[kir.Type]bool) (observedEnumType, bool) {
	chosen := group[0]
	var fixed observedEnumType
	for _, entry := range group {
		if chosen.proof.definition.site.file == "" && entry.proof.definition.site.file != "" {
			chosen = entry
		}
		if pinned[entry.typ] {
			if fixed.typ != "" {
				return observedEnumType{}, false
			}
			fixed = entry
		}
	}
	if fixed.typ == "" {
		return chosen, true
	}
	// A shared descriptor must include the defining header when its members
	// are visible. Keep an existing opaque explicit contract separate.
	return fixed, fixed.proof.definition.site.file != "" || chosen.proof.definition.site.file == ""
}
