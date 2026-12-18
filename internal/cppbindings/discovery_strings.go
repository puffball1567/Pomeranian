package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

// Target probes preserve inline namespaces and the selected standard-library
// ABI. Similar class names and alternative traits/allocators are not strings.
func (x discoveryIndex) stringKind(t string) string {
	t = strings.TrimPrefix(t, "::")
	for _, kind := range []string{"string", "string_view"} {
		if p := x.probes[kind]; p != "" && t == strings.TrimPrefix(p, "::") {
			return kind
		}
	}
	return ""
}

func discoveryStringResultMode(mode string) bool {
	return mode == "string-value" || kir.NativeStringViewResultMode(mode)
}

// Reference arguments borrow only the wrapper's owning source snapshot. View
// temporaries bind for the full call; none of these modes exports a source alias.
func (x discoveryIndex) stringReferenceArgument(t, scope string) (string, bool, error) {
	if discoveryVolatileQualifier(t) {
		return "", false, nil
	}
	rvalue := strings.HasSuffix(t, "&&")
	if !strings.HasSuffix(t, "&") {
		return "", false, nil
	}
	suffix := "&"
	if rvalue {
		suffix = "&&"
	}
	base := strings.TrimSpace(strings.TrimSuffix(t, suffix))
	readonly := strings.HasPrefix(base, "const ") || strings.HasSuffix(base, " const")
	base = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(base, "const "), " const"))
	r, err := x.resolveAlias(base, scope)
	if err != nil {
		return "", false, err
	}
	readonly = readonly || strings.HasPrefix(r.spelling, "const ") || strings.HasSuffix(r.spelling, " const")
	base = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(r.spelling, "const "), " const"))
	base, err = x.canonical(base, r.scope)
	if err != nil {
		return "", false, err
	}
	switch x.stringKind(base) {
	case "string":
		if rvalue {
			if readonly {
				return "string-const-rvalue-ref", true, nil
			}
			return "string-rvalue-ref", true, nil
		}
	case "string_view":
		if rvalue {
			if readonly {
				return "string-view-const-rvalue-ref", true, nil
			}
			return "string-view-rvalue-ref", true, nil
		}
		if !rvalue && readonly {
			return "string-view-const-ref", true, nil
		}
	}
	return "", false, nil
}

func (x discoveryIndex) stringResult(f *definition, s DiscoverySelection, spelling, scope string) error {
	if f.Result != kir.TypeString {
		if discoveryStringResultMode(s.ResultPassing) {
			return fmt.Errorf("string result selection requires a native string")
		}
		return nil
	}
	r, err := x.resolveAlias(spelling, scope)
	if err != nil {
		return err
	}
	kind := x.stringKind(r.spelling)
	switch kind {
	case "string":
		if s.ResultPassing != "" && s.ResultPassing != "string-value" {
			return fmt.Errorf("native string value requires string-value mode")
		}
		f.Contract.ResultPassing = "string-value"
	case "string_view":
		if s.ResultPassing != "string-view-copy" || s.ResultLifetime != "until-copy" {
			return fmt.Errorf("native string views require explicit until-copy selection")
		}
		f.Contract.ResultPassing = "string-view-copy"
		f.Contract.ResultLifetime = "until-copy"
	default:
		return fmt.Errorf("native string result has an incompatible signature")
	}
	return nil
}
