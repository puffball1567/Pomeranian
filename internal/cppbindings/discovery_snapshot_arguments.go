package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

// Rvalue references bind only adapter-local snapshots. Resolve aliases in their
// declaration scope before checking the same bounded inline-value profile used
// by native value arguments; no mutable source alias or writeback is implied.
func (x discoveryIndex) snapshotRvalueArgument(t, scope string, types map[string]kir.Type, header string) (kir.Type, string, bool, error) {
	if !strings.HasSuffix(t, "&&") {
		return "", "", false, nil
	}
	base := strings.TrimSpace(strings.TrimSuffix(t, "&&"))
	readonly := strings.HasPrefix(base, "const ") || strings.HasSuffix(base, " const")
	base = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(base, "const "), " const"))
	r, err := x.resolveAlias(base, scope)
	if err != nil {
		return "", "", true, err
	}
	readonly = readonly || strings.HasPrefix(r.spelling, "const ") || strings.HasSuffix(r.spelling, " const")
	base = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(r.spelling, "const "), " const"))
	if discoveryVolatileQualifier(t) || discoveryVolatileQualifier(base) {
		return "", "", true, fmt.Errorf("volatile native snapshots are unsupported")
	}
	typ, _, err := x.valueType(base, r.scope, types, false, header)
	if err != nil {
		return "", "", true, err
	}
	if !kir.NativeSnapshotType(typ) {
		return "", "", true, fmt.Errorf("native rvalue arguments require bounded scalar, enum or fixed-array snapshots")
	}
	mode := "rvalue-ref"
	if readonly {
		mode = "const-rvalue-ref"
	}
	return typ, mode, true, nil
}
