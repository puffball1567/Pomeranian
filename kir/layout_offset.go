package kir

import (
	"fmt"
	"strconv"
	"strings"
)

type layoutOffsetTerm struct {
	container Type
	member    string
	element   Type
	index     uint64
	length    uint64
}

func layoutOffsetTerms(typ Type, path string) ([]layoutOffsetTerm, error) {
	var terms []layoutOffsetTerm
	for position, selector := range strings.Split(path, ".") {
		field, tail, indexed := strings.Cut(selector, "[")
		nativeMember := false
		if field != "" {
			member, next, ok := layoutMember(typ, field)
			if !ok {
				return nil, fmt.Errorf("offset query requires an existing record or union member path")
			}
			if _, bitField := nativeBitField(typ, field); bitField {
				return nil, fmt.Errorf("offset query cannot select C bit-field %s", field)
			}
			terms = append(terms, layoutOffsetTerm{container: typ, member: member})
			nativeMember, typ = isNativeStruct(typ), next
		} else if position != 0 || !indexed {
			return nil, fmt.Errorf("offset query requires a member or a leading array index")
		}
		for indexed {
			text, rest, closed := strings.Cut(tail, "]")
			index, err := strconv.ParseUint(text, 10, 64)
			length, element, array := arrayDescriptor(typ)
			if !closed || err != nil || strconv.FormatUint(index, 10) != text || !array || index >= length {
				return nil, fmt.Errorf("offset query requires a canonical in-bounds fixed array index")
			}
			if nativeMember {
				terms[len(terms)-1].member += "[" + text + "]"
			} else {
				terms = append(terms, layoutOffsetTerm{container: typ, element: element, index: index, length: length})
			}
			typ = element
			if rest == "" {
				break
			}
			tail, indexed = strings.CutPrefix(rest, "[")
			if !indexed {
				return nil, fmt.Errorf("invalid offset query array path")
			}
		}
	}
	return terms, nil
}

func layoutMember(typ Type, field string) (string, Type, bool) {
	if isNativeUnion(typ) {
		member := nativeUnionMember(typ, field)
		return field, member, member != ""
	}
	if isNativeStruct(typ) {
		member := nativeStructMember(typ, field)
		return field, member, member != ""
	}
	slot, member, ok := RecordFieldInfo(typ, field)
	return recordSlot(slot), member, ok
}

func emitCPPLayoutOffsetTerm(term layoutOffsetTerm) string {
	if term.member != "" {
		// The alias keeps template argument commas outside the offsetof macro.
		return "[]() consteval { using kir_layout_type = " + cppType(term.container) +
			"; return offsetof(kir_layout_type, " + term.member + "); }()"
	}
	// Contiguous elements cover the array object when their total size equals
	// its size. This proves that an element offset needs only the native stride.
	return fmt.Sprintf("[]() consteval { using kir_layout_array = %s; using kir_layout_element = %s; "+
		"static_assert(sizeof(kir_layout_array) == sizeof(kir_layout_element) * %dULL, "+
		"\"offsetOf requires a fixed array with contiguous storage and no container padding\"); "+
		"return sizeof(kir_layout_element) * %dULL; }()", cppType(term.container), cppType(term.element), term.length, term.index)
}
