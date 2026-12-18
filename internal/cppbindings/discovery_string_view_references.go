package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func (x discoveryIndex) stringResultType(f *definition, s DiscoverySelection, spelling, scope string, types map[string]kir.Type, header string) error {
	if p, ok := kir.NativeStringViewResultProjection(s.ResultPassing); ok {
		r, err := x.resolveAlias(spelling, scope)
		if err != nil {
			return err
		}
		t := r.spelling
		rvalue := strings.HasSuffix(t, "&&")
		if !strings.HasSuffix(t, "&") || rvalue != p.Rvalue || discoveryVolatileQualifier(t) {
			return fmt.Errorf("string view reference result kind does not match projection")
		}
		ref := "&"
		if rvalue {
			ref = "&&"
		}
		base := strings.TrimSpace(strings.TrimSuffix(t, ref))
		readonly := strings.HasPrefix(base, "const ") || strings.HasSuffix(base, " const")
		base = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(base, "const "), " const"))
		value, err := x.resolveAlias(base, r.scope)
		if err != nil {
			return err
		}
		readonly = readonly || strings.HasPrefix(value.spelling, "const ") || strings.HasSuffix(value.spelling, " const")
		base, err = x.canonical(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value.spelling, "const "), " const")), value.scope)
		if err != nil || readonly != p.Const || discoveryVolatileQualifier(base) || x.stringKind(base) != "string_view" {
			return fmt.Errorf("string view reference result type or constness does not match projection")
		}
		f.Result = kir.TypeString
		f.Contract.ResultPassing, f.Contract.ResultLifetime = s.ResultPassing, s.ResultLifetime
		return nil
	}
	var err error
	f.Result, err = x.objectResultType(spelling, scope, types, header)
	if err == nil {
		err = x.stringResult(f, s, spelling, scope)
	}
	return err
}
