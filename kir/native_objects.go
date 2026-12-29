package kir

import (
	"encoding/json"
	"sort"
	"strings"
)

type nativeObjectDescriptor struct {
	Header                 string                     `json:"header"`
	Symbol                 string                     `json:"symbol"`
	TemplateSpecialization *[]ForeignTemplateArgument `json:"templateSpecialization,omitempty"`
	Member                 string                     `json:"member,omitempty"`
}

// NativeObjectType identifies an inline, move-only C++ owner. Construction and
// methods require a separate trusted binding contract; this is not raw C++ text.
func NativeObjectType(header, symbol string) Type {
	data, _ := json.Marshal(nativeObjectDescriptor{Header: header, Symbol: symbol})
	return Type("cpp-owned:" + string(data))
}

func NativeObjectInfo(typ Type) (header, symbol string, ok bool) {
	d, ok := nativeObjectDescription(typ)
	if !ok {
		return "", "", false
	}
	return d.Header, d.Symbol, true
}

func nativeObjectDescription(typ Type) (nativeObjectDescriptor, bool) {
	body, found := strings.CutPrefix(string(typ), "cpp-owned:")
	var d nativeObjectDescriptor
	if !found || json.Unmarshal([]byte(body), &d) != nil ||
		!validForeignHeader(d.Header) || !validForeignSymbol(d.Symbol) {
		return nativeObjectDescriptor{}, false
	}
	canonical := NativeObjectType(d.Header, d.Symbol)
	if d.TemplateSpecialization != nil {
		if err := validateNativeClassTemplateArguments(*d.TemplateSpecialization); err != nil {
			return nativeObjectDescriptor{}, false
		}
		canonical = NativeObjectTemplateType(d.Header, d.Symbol, *d.TemplateSpecialization)
		if d.Member != "" {
			canonical = NativeObjectMemberType(canonical, d.Member)
		}
	} else if d.Member != "" {
		return nativeObjectDescriptor{}, false
	}
	return d, canonical == typ
}

func isNativeObject(typ Type) bool { _, _, ok := NativeObjectInfo(typ); return ok }

func nativeObjectHeaders(module Module) []string {
	headers := map[string]bool{}
	check := func(typ Type) {
		nativeTemplateTypes(typ, func(object Type) {
			h, _, _ := NativeObjectInfo(object)
			headers[h] = true
			for _, arg := range nativeObjectTemplateArguments(object) {
				for t := arg.Type; ; {
					if h, _, _, ok := NativeEnumInfo(t); ok {
						headers[h] = true
						break
					}
					_, element, ok := ArrayInfo(t)
					if !ok {
						break
					}
					t = element
				}
			}
		})
	}
	var body func([]Statement)
	body = func(statements []Statement) {
		for _, s := range statements {
			check(s.Type)
			for _, nested := range statementBodies(s) {
				body(nested)
			}
		}
	}
	for _, f := range module.Functions {
		check(f.Result)
		for _, p := range f.Parameters {
			check(p.Type)
		}
		body(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) { check(e.Type) })
	}
	var result []string
	for header := range headers {
		result = append(result, header)
	}
	sort.Strings(result)
	return result
}
