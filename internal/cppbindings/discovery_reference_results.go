package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func validateDiscoveryReferenceResult(s DiscoverySelection) error {
	if s.ResultPassing == "" && s.ResultLifetime == "" {
		return nil
	}
	if discoveryStringResultMode(s.ResultPassing) {
		life := ""
		if kir.NativeStringViewResultMode(s.ResultPassing) {
			life = "until-copy"
		}
		if s.ResultLifetime != life || s.Kind != "" {
			return fmt.Errorf("invalid native string result selection: %s", s.Name)
		}
		return nil
	}
	lifetime, ok := kir.NativeReferenceResultLifetime(s.ResultPassing)
	if !ok || s.ResultLifetime != lifetime || s.Kind != "" {
		return fmt.Errorf("native reference projection requires an explicit mode and matching lifetime: %s", s.Name)
	}
	return nil
}

func (x discoveryIndex) projectedReferenceResult(spelling, scope, owner, header string, types map[string]kir.Type, mode string) (kir.Type, error) {
	projection, ok := kir.NativeReferenceResultProjection(mode)
	if !ok {
		return "", fmt.Errorf("unknown native reference projection")
	}
	resolved, err := x.resolveAlias(spelling, scope)
	if err != nil {
		return "", err
	}
	t := resolved.spelling
	rvalue := strings.HasSuffix(t, "&&")
	if !strings.HasSuffix(t, "&") || rvalue != projection.Rvalue || discoveryVolatileQualifier(t) {
		return "", fmt.Errorf("native reference result kind does not match projection")
	}
	ref := "&"
	if rvalue {
		ref = "&&"
	}
	base := strings.TrimSpace(strings.TrimSuffix(t, ref))
	readonly := strings.HasPrefix(base, "const ")
	base = strings.TrimSpace(strings.TrimPrefix(base, "const "))
	value, err := x.resolveAlias(base, resolved.scope)
	if err != nil {
		return "", err
	}
	readonly = readonly || strings.HasPrefix(value.spelling, "const ")
	base, err = x.canonical(strings.TrimSpace(strings.TrimPrefix(value.spelling, "const ")), value.scope)
	if err != nil || discoveryVolatileQualifier(base) {
		return "", fmt.Errorf("unsupported native reference result type")
	}
	if readonly != projection.Const {
		return "", fmt.Errorf("native reference result constness does not match projection")
	}
	if projection.Discard {
		if strings.TrimPrefix(base, "::") != owner {
			return "", fmt.Errorf("discarded native result must reference the receiver class")
		}
		return kir.TypeVoid, nil
	}
	if kind := x.stringKind(base); kind != "" {
		if kind != "string" {
			return "", fmt.Errorf("reference copies require std::string, not string-view references")
		}
		return kir.TypeString, nil
	}
	result, err := x.objectResultType(base, value.scope, types, header)
	if err != nil {
		return "", err
	}
	if !kir.NativeSnapshotType(result) {
		return "", fmt.Errorf("native reference copies require scalar, enum or fixed value array results")
	}
	return result, nil
}
