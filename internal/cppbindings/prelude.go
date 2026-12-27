package cppbindings

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"maps"
	"slices"
	"sort"
	"strings"
)

// Prelude is a private frontend transport, not user source syntax. Contracts
// are quoted data; the driver validates the returned KIR again before emission.
func (c *Catalog) Prelude() ([]byte, error) {
	if c == nil {
		return nil, fmt.Errorf("missing C++ binding catalog")
	}
	var libraries []string
	for name := range c.libraries {
		libraries = append(libraries, name)
	}
	sort.Strings(libraries)
	var out strings.Builder
	for _, lib := range libraries {
		var names []string
		for name := range c.libraries[lib] {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			f := c.libraries[lib][name]
			contract, err := json.Marshal(f.ForeignCPP)
			if err != nil {
				return nil, err
			}
			if len(contract) > 65536 {
				return nil, fmt.Errorf("C++ binding contract exceeds frontend string limit")
			}
			placeholder := name
			if strings.HasPrefix(lib, cLibraryPrefix) {
				// The import supplies the local name. The C spelling is the quoted binding key.
				placeholder = "pomec_c_import"
			}
			fmt.Fprintf(&out, "declare cpp %s %s %s function %s(", sourceQuote(lib), sourceQuote(name), sourceQuote(string(contract)), placeholder)
			for i, p := range f.Parameters {
				typ, err := sourceType(p.Type)
				if err != nil {
					return nil, err
				}
				if i != 0 {
					out.WriteByte(',')
				}
				fmt.Fprintf(&out, "p%d:%s", i, typ)
			}
			result, err := sourceType(f.Result)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&out, "):%s;\n", result)
		}
	}
	for _, lib := range slices.Sorted(maps.Keys(c.enumTypes)) {
		for _, name := range slices.Sorted(maps.Keys(c.enumTypes[lib])) {
			binding := c.enumTypes[lib][name]
			typ, err := sourceType(binding.typ)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&out, "declare cpp %s %s enum %s {", sourceQuote(lib), sourceQuote(name), typ)
			for i, member := range binding.members {
				if i != 0 {
					out.WriteByte(',')
				}
				out.WriteString(sourceQuote(member))
			}
			out.WriteString("};\n")
		}
	}
	for _, lib := range slices.Sorted(maps.Keys(c.types)) {
		for _, name := range slices.Sorted(maps.Keys(c.types[lib])) {
			typ, err := sourceType(c.types[lib][name])
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&out, "declare cpp %s %s type %s;\n", sourceQuote(lib), sourceQuote(name), typ)
		}
	}
	if out.Len() > 8*1024*1024 {
		return nil, fmt.Errorf("C++ binding prelude exceeds 8 MiB")
	}
	return []byte(out.String()), nil
}
func sourceType(typ kir.Type) (string, error) {
	if element, ok := kir.DynamicArrayInfo(typ); ok {
		inner, err := sourceType(element)
		return "Array<" + inner + ">", err
	}
	if params, result, ok := kir.FunctionInfo(typ); ok {
		parts := make([]string, len(params))
		for i, param := range params {
			inner, err := sourceType(param)
			if err != nil {
				return "", err
			}
			parts[i] = fmt.Sprintf("arg%d:%s", i, inner)
		}
		inner, err := sourceType(result)
		return "(" + strings.Join(parts, ",") + ")=>" + inner, err
	}
	if header, symbol, underlying, ok := kir.NativeEnumInfo(typ); ok {
		inner, err := sourceType(underlying)
		name := "CppEnum"
		if kir.IsUnscopedNativeEnum(typ) {
			name = "CppUnscopedEnum"
		}
		return name + "<" + sourceQuote(header) + "," + sourceQuote(symbol) + "," + inner + ">", err
	}
	if base, member, ok := kir.NativeObjectMemberInfo(typ); ok {
		inner, err := sourceType(base)
		for _, name := range strings.Split(member, "::") {
			inner += "[" + sourceQuote(name) + "]"
		}
		return inner, err
	}
	if header, symbol, ok := kir.NativeObjectInfo(typ); ok {
		base := "CppObject<" + sourceQuote(header) + "," + sourceQuote(symbol)
		if args, specialized := kir.NativeObjectTemplateInfo(typ); specialized {
			var parts []string
			for _, arg := range args {
				inner, err := sourceType(arg.Type)
				if err != nil {
					return "", err
				}
				if arg.Kind == "constant" {
					inner = "CppValue<" + inner + "," + arg.Value + ">"
				}
				parts = append(parts, inner)
			}
			base += ",[" + strings.Join(parts, ",") + "]"
		}
		return base + ">", nil
	}
	if _, _, _, ok := kir.NativeStructCInfo(typ); ok {
		// The complete descriptor, including the C binding, is private
		// transport between the binding generator and the frontend.
		if len(typ) > 65536 {
			return "", fmt.Errorf("native C struct descriptor exceeds the frontend string limit")
		}
		return "CStruct<" + sourceQuote(string(typ)) + ">", nil
	}
	if fields, ok := kir.RecordInfo(typ); ok {
		var parts []string
		for _, field := range fields {
			if !sourceName(field.Name) {
				return "", fmt.Errorf("unsupported binding record field %q", field.Name)
			}
			inner, err := sourceType(field.Type)
			if err != nil {
				return "", err
			}
			parts = append(parts, field.Name+":"+inner)
		}
		return "{" + strings.Join(parts, ";") + "}", nil
	}
	if length, element, isArray := kir.ArrayInfo(typ); isArray {
		var suffix strings.Builder
		for isArray {
			fmt.Fprintf(&suffix, "[%d]", length)
			typ = element
			length, element, isArray = kir.ArrayInfo(typ)
		}
		inner, err := sourceType(typ)
		return inner + suffix.String(), err
	}
	switch typ {
	case kir.TypeVoid:
		return "void", nil
	case kir.TypeString:
		return "string", nil
	case kir.TypeBool:
		return "boolean", nil
	case kir.TypeF32:
		return "float32", nil
	case kir.TypeF64:
		return "float64", nil
	case kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64:
		return "int" + string(typ)[1:], nil
	case kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64:
		return "uint" + string(typ)[1:], nil
	default:
		return "", fmt.Errorf("unsupported C++ binding source type %s", typ)
	}
}
func sourceQuote(text string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, b := range []byte(text) {
		if b >= 32 && b < 127 && b != '"' && b != '\\' {
			out.WriteByte(b)
		} else {
			fmt.Fprintf(&out, "\\x%02x", b)
		}
	}
	out.WriteByte('"')
	return out.String()
}
