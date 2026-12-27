package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

var discoveryScalars = []struct {
	name, native string
	typ          kir.Type
}{
	{"i8", "std::int8_t", kir.TypeI8}, {"u8", "std::uint8_t", kir.TypeU8},
	{"i16", "std::int16_t", kir.TypeI16}, {"u16", "std::uint16_t", kir.TypeU16},
	{"i32", "std::int32_t", kir.TypeI32}, {"u32", "std::uint32_t", kir.TypeU32},
	{"i64", "std::int64_t", kir.TypeI64}, {"u64", "std::uint64_t", kir.TypeU64},
	{"boolean", "bool", kir.TypeBool}, {"f32", "float", kir.TypeF32}, {"f64", "double", kir.TypeF64},
}

func (x discoveryIndex) scalarTypes() (map[string]kir.Type, error) {
	types := map[string]kir.Type{}
	for _, s := range discoveryScalars {
		t, ok := x.probes[s.name]
		if !ok {
			return nil, fmt.Errorf("missing Clang target probe %s", s.name)
		}
		if t == "" || strings.ContainsAny(t, "*&<>()[]") {
			return nil, fmt.Errorf("unsupported target scalar %s", t)
		}
		if _, duplicate := types[t]; duplicate {
			return nil, fmt.Errorf("ambiguous target scalar %s", t)
		}
		types[t] = s.typ
	}
	return types, nil
}

func (x discoveryIndex) valueType(spelling, scope string, types map[string]kir.Type, param bool, header string) (kir.Type, string, error) {
	resolved, err := x.resolveAlias(spelling, scope)
	if err != nil {
		return "", "", err
	}
	t, scope := resolved.spelling, resolved.scope
	if param {
		if mode, found, err := x.stringReferenceArgument(t, scope); found || err != nil {
			return kir.TypeString, mode, err
		}
		if typ, mode, found, err := x.snapshotRvalueArgument(t, scope, types, header); found || err != nil {
			return typ, mode, err
		}
	}
	mode := "value"
	if discoveryVolatileQualifier(t) || strings.Contains(t, "&&") {
		return "", "", fmt.Errorf("unsupported native type %s", spelling)
	}
	if strings.HasSuffix(t, "&") {
		if !param {
			return "", "", fmt.Errorf("reference results need an explicit lifetime contract")
		}
		t = strings.TrimSpace(strings.TrimSuffix(t, "&"))
		mode = "const-ref"
		value, e := x.resolveAlias(strings.TrimSpace(strings.TrimPrefix(t, "const ")), scope)
		if e != nil {
			return "", "", e
		}
		if !strings.HasPrefix(t, "const ") && !strings.HasPrefix(value.spelling, "const ") {
			return "", "", fmt.Errorf("mutable native references require an explicit binding")
		}
		t, scope = value.spelling, value.scope
	}
	if param {
		t = strings.TrimSpace(strings.TrimPrefix(t, "const "))
		value, e := x.resolveAlias(t, scope)
		err = e
		if err != nil {
			return "", "", err
		}
		t, scope = strings.TrimSpace(strings.TrimPrefix(value.spelling, "const ")), value.scope
	}
	if t == "void" && !param {
		return kir.TypeVoid, mode, nil
	}
	if kind := x.stringKind(t); kind != "" {
		if param {
			if kind == "string_view" {
				if mode != "value" {
					return "", "", fmt.Errorf("string view parameters require value passing")
				}
				mode = "string-view"
			} else if mode == "const-ref" {
				mode = "string-const-ref"
			} else {
				mode = "string-value"
			}
		}
		return kir.TypeString, mode, nil
	}
	if typ, array, err := x.arrayValueType(t, scope, types, header, 0); array || err != nil {
		return typ, mode, err
	}
	typ, ok := types[t]
	if !ok {
		identity := strings.TrimPrefix(t, "::")
		if e, found := x.enums[identity]; found {
			typ, err = x.enumValueType(header, identity, e, types)
			return typ, mode, err
		}
	}
	if !ok {
		return "", "", fmt.Errorf("native type %q has no exact supported value mapping", spelling)
	}
	return typ, mode, nil
}

func discoveryFunctionType(q string) (string, bool, error) {
	result, suffix, err := discoveryFunctionShape(q)
	if err != nil {
		return "", false, err
	}
	nothrow, err := discoveryExceptionSuffix(suffix)
	return result, nothrow, err
}

func discoveryMemberType(q string) (string, bool, bool, string, error) {
	result, suffix, err := discoveryFunctionShape(q)
	if err != nil {
		return "", false, false, "", err
	}
	readonly := suffix == "const" || strings.HasPrefix(suffix, "const ")
	if readonly {
		suffix = strings.TrimSpace(strings.TrimPrefix(suffix, "const"))
	}
	qualifier := ""
	for _, prefix := range []string{"&&", "&"} {
		if suffix == prefix || strings.HasPrefix(suffix, prefix+" ") {
			qualifier = prefix
			suffix = strings.TrimSpace(strings.TrimPrefix(suffix, prefix))
			break
		}
	}
	nothrow, err := discoveryExceptionSuffix(suffix)
	if err != nil && computedNoexceptSuffix(suffix) {
		// The AST spelling cannot establish a nonthrowing contract. Live
		// discovery asks Clang to check the generated adapter.
		nothrow, err = false, nil
	}
	return result, nothrow, readonly, qualifier, err
}

func discoveryFunctionShape(q string) (string, string, error) {
	i := strings.IndexByte(q, '(')
	if i < 0 {
		return "", "", fmt.Errorf("unsupported native function type %q", q)
	}
	end := discoveryClosingParen(q, i)
	if end < 0 {
		return "", "", fmt.Errorf("invalid native function type")
	}
	result := strings.TrimSpace(q[:i])
	suffix := strings.TrimSpace(q[end+1:])
	if result == "auto" {
		// A lambda or member access inside noexcept may contain its own arrow.
		for j := 0; j < len(suffix); j++ {
			if strings.HasPrefix(suffix[j:], "-> ") {
				return strings.TrimSpace(suffix[j+2:]), strings.TrimSpace(suffix[:j]), nil
			}
			if suffix[j] == '(' {
				j = discoveryClosingParen(suffix, j)
				if j < 0 {
					return "", "", fmt.Errorf("invalid native function suffix")
				}
			}
		}
	}
	return result, suffix, nil
}

func discoveryExceptionSuffix(suffix string) (bool, error) {
	switch suffix {
	case "":
		return false, nil
	case "noexcept", "noexcept(true)", "noexcept(1)":
		return true, nil
	case "noexcept(false)", "noexcept(0)":
		return false, nil
	default:
		return false, fmt.Errorf("unsupported exception/calling-convention type %q", suffix)
	}
}
