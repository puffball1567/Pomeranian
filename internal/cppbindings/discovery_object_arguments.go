package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func (x discoveryIndex) objectArgumentType(spelling, scope string, types map[string]kir.Type, header string) (kir.Type, string, error) {
	r, err := x.resolveAlias(spelling, scope)
	if err != nil {
		return "", "", err
	}
	t := strings.TrimSpace(r.spelling)
	if !discoveryVolatileQualifier(t) {
		base := t
		mode := "value"
		if strings.HasSuffix(base, "&&") {
			base = strings.TrimSpace(strings.TrimSuffix(base, "&&"))
			mode = "rvalue-ref"
		} else if strings.HasSuffix(base, "&") {
			base = strings.TrimSpace(strings.TrimSuffix(base, "&"))
			mode = "ref"
		}
		readonly := false
		if strings.HasPrefix(base, "const ") {
			base = strings.TrimSpace(strings.TrimPrefix(base, "const "))
			readonly = true
		}
		resolved, err := x.resolveAlias(base, r.scope)
		if err != nil {
			return "", "", err
		}
		base = resolved.spelling
		if strings.HasPrefix(base, "const ") {
			readonly = true
			base, err = x.canonical(strings.TrimSpace(strings.TrimPrefix(base, "const ")), resolved.scope)
			if err != nil {
				return "", "", err
			}
		}
		identity := strings.TrimPrefix(base, "::")
		if typ, found, err := x.classValueType(header, identity); found {
			if err != nil {
				return "", "", err
			}
			if readonly && mode == "ref" {
				mode = "const-ref"
			}
			if readonly && mode == "rvalue-ref" {
				mode = "const-rvalue-ref"
			}
			return typ, mode, nil
		}
	}
	return x.valueType(spelling, scope, types, true, header)
}

func discoveryArgument(name string, typ kir.Type, mode string) kir.Value {
	p := kir.Value{Name: name, Type: typ}
	if discoveryNativeOwner(typ) {
		p.Ownership, _ = kir.NativeObjectArgumentOwnership(mode)
	}
	return p
}
