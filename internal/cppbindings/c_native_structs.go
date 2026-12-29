package cppbindings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/kir"
)

// A C struct listed in nativeStructs keeps its declared C type. The KIR type
// names the header binding and the C++ spelling of the type, and repeats the
// members in declaration order with their bit-field widths. It describes no
// offsets: the target compiler lays out the type from the imported header,
// and the layout probes compare that layout with a C compilation of the same
// header. Nested struct members become native types of the same header.
func (g *cGenerator) nativeStructSelected(t cType) bool {
	name := g.cStructName(t)
	return slices.Contains(g.config.NativeStructs, name) ||
		slices.Contains(g.config.NativeStructs, strings.TrimPrefix(t.base, "struct "))
}

// cStructName is the C++ spelling of a C struct type at global scope.
func (g *cGenerator) cStructName(t cType) string {
	spelling := strings.TrimPrefix(g.spelling(cType{base: t.base}), "struct ")
	return strings.TrimPrefix(spelling, "::")
}

func validateNativeStructNames(config CHeader) error {
	seen := map[string]bool{}
	for _, name := range config.NativeStructs {
		if !cppdefine.IsIdentifier(name) || seen[name] {
			return fmt.Errorf("nativeStructs entry %q must be a distinct C identifier", name)
		}
		seen[name] = true
	}
	return nil
}

func (g *cGenerator) nativeStruct(t cType, node cNode, depth int) (kir.Type, error) {
	if depth >= 8 {
		return "", fmt.Errorf("C struct nesting exceeds 8 levels")
	}
	if typ, ok := g.nativeStructs[t.base]; ok {
		return typ, nil
	}
	name := g.cStructName(t)
	if !cppdefine.IsIdentifier(name) {
		return "", fmt.Errorf("native C struct %s requires a named struct or typedef", t.base)
	}
	members, err := cRecordMembers(node)
	if err != nil {
		return "", err
	}
	var fields []kir.RecordField
	var widths []uint16
	bitFields := false
	for _, member := range members {
		if member.anonymous != nil {
			return "", fmt.Errorf("native C struct %s: anonymous members require the projected record", name)
		}
		field := member.field
		var value kir.Type
		width := uint16(0)
		if field.Bitfield {
			if value, err = g.recordMember(field, depth+1); err != nil {
				return "", fmt.Errorf("field %s: %w", field.Name, err)
			}
			parsed, err := strconv.ParseUint(cLayoutConstant(field), 10, 16)
			if err != nil || parsed == 0 {
				return "", fmt.Errorf("field %s: Clang did not report the bit-field width", field.Name)
			}
			width, bitFields = uint16(parsed), true
		} else {
			native, bounds, err := g.recordFieldDeclarator(field.Type.Qual)
			if err != nil {
				return "", fmt.Errorf("field %s: %w", field.Name, err)
			}
			if native.stars != 0 || strings.HasPrefix(native.base, "enum ") {
				return "", fmt.Errorf("field %s: native C structs support scalar, struct and fixed array members", field.Name)
			}
			if scalar, ok := cScalarTypes[native.base]; ok {
				value = scalar
			} else if nested, ok := g.index.tags[native.base]; ok && strings.HasPrefix(native.base, "struct ") && nested.Complete {
				if value, err = g.nativeStruct(native, nested, depth+1); err != nil {
					return "", err
				}
			} else {
				return "", fmt.Errorf("field %s: unsupported C member type %s", field.Name, native.base)
			}
			for i := len(bounds) - 1; i >= 0; i-- {
				value = kir.ArrayType(bounds[i], value)
			}
		}
		fields = append(fields, kir.RecordField{Name: field.Name, Type: value})
		widths = append(widths, width)
	}
	if len(fields) == 0 {
		return "", fmt.Errorf("native C struct %s has no named members", name)
	}
	if !bitFields {
		widths = nil
	}
	typ := kir.NativeStructCType(name, g.header, name, fields, widths)
	if _, ok := kir.NativeStructFields(typ); !ok {
		return "", fmt.Errorf("unsupported native C struct %s", name)
	}
	if err := g.noteCRecordLayout(t.base, node); err != nil {
		return "", err
	}
	if g.nativeStructs == nil {
		g.nativeStructs = map[string]kir.Type{}
	}
	g.nativeStructs[t.base] = typ
	return typ, nil
}
