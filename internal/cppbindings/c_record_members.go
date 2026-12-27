package cppbindings

import (
	"fmt"
	"strings"

	"github.com/puffball1567/pomeranian/kir"
)

type cRecordMember struct {
	field     cNode
	anonymous *cNode
}

// cRecordMembers describes physical aggregate members in C declaration order.
// Clang emits an unnamed RecordDecl followed by an implicit FieldDecl for an
// anonymous member. Its IndirectFieldDecl nodes are promoted names, not storage.
func cRecordMembers(record cNode) ([]cRecordMember, error) {
	var members []cRecordMember
	var nested *cNode
	for i := range record.Inner {
		child := &record.Inner[i]
		switch child.Kind {
		case "RecordDecl":
			// A tagged or forward-declared record inside a struct declares a
			// separate C type; only anonymous member definitions are storage.
			if child.Name != "" || !child.Complete {
				return nil, fmt.Errorf("declares nested type %s, which is unsupported", strings.TrimSpace(child.Tag+" "+child.Name))
			}
			if nested != nil {
				return nil, fmt.Errorf("unsupported C nested record declaration")
			}
			nested = child
		case "EnumDecl":
			return nil, fmt.Errorf("declares nested type %s, which is unsupported", strings.TrimSpace("enum "+child.Name))
		case "FieldDecl":
			if child.Implicit && child.Name == "" {
				if nested == nil {
					return nil, fmt.Errorf("C anonymous member has no record definition")
				}
				members = append(members, cRecordMember{anonymous: nested})
				nested = nil
				continue
			}
			if nested != nil {
				return nil, fmt.Errorf("unsupported C field with an inline record type")
			}
			// Unnamed bit-fields affect the layout without introducing a value.
			if child.Bitfield && child.Name == "" {
				continue
			}
			if !sourceName(child.Name) {
				return nil, fmt.Errorf("unsupported C record field %q", child.Name)
			}
			members = append(members, cRecordMember{field: *child})
		}
	}
	if nested != nil {
		return nil, fmt.Errorf("unsupported C nested record declaration")
	}
	if record.Tag == "union" && len(members) != 1 {
		return nil, fmt.Errorf("C anonymous union with multiple members requires an active-member contract")
	}
	return members, nil
}

func (g *cGenerator) recordValueFields(node cNode, depth int) ([]kir.RecordField, error) {
	if depth >= 8 {
		return nil, fmt.Errorf("C struct nesting exceeds 8 levels")
	}
	members, err := cRecordMembers(node)
	if err != nil {
		return nil, err
	}
	var fields []kir.RecordField
	for _, member := range members {
		if member.anonymous != nil {
			promoted, err := g.recordValueFields(*member.anonymous, depth+1)
			if err != nil {
				return nil, err
			}
			fields = append(fields, promoted...)
			continue
		}
		field := member.field
		value, err := g.recordMember(field, depth+1)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", field.Name, err)
		}
		fields = append(fields, kir.RecordField{Name: field.Name, Type: value})
	}
	return fields, nil
}
