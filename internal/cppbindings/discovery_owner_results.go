package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

// Only complete ordinary native classes have an automatic-owner representation.
// Reference, pointer, cv-qualified and template results retain explicit errors.
func (x discoveryIndex) objectResultType(spelling, scope string, types map[string]kir.Type, header string) (kir.Type, error) {
	t, err := x.canonical(spelling, scope)
	if err != nil {
		return "", err
	}
	if x.stringKind(t) != "" {
		typ, _, err := x.valueType(spelling, scope, types, false, header)
		return typ, err
	}
	identity := strings.TrimPrefix(t, "::")
	if typ, found, err := x.classValueType(header, identity); found {
		return typ, err
	}
	typ, _, err := x.valueType(spelling, scope, types, false, header)
	return typ, err
}

func discoveryNativeOwner(t kir.Type) bool {
	_, _, ok := kir.NativeObjectInfo(t)
	return ok
}
