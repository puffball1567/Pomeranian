package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"unicode"
)

// Match a qualifier token, never a substring of a user-defined type name.
func discoveryVolatileQualifier(t string) bool {
	for _, word := range strings.FieldsFunc(t, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if word == "volatile" {
			return true
		}
	}
	return false
}

// Only std::array has the source's fixed-value-array layout here. C arrays,
// spans and arbitrary templates do not acquire an implicit array conversion.
func (x discoveryIndex) arrayValueType(spelling, scope string, types map[string]kir.Type, header string, depth int) (kir.Type, bool, error) {
	r, err := x.resolveAlias(spelling, scope)
	if err != nil {
		return "", false, err
	}
	t := r.spelling
	i := strings.IndexByte(t, '<')
	if i < 0 || strings.TrimSpace(strings.TrimPrefix(t[:i], "::")) != "std::array" {
		return "", false, nil
	}
	if depth >= 8 || !strings.HasSuffix(t, ">") {
		return "", true, fmt.Errorf("native arrays require at most eight fixed dimensions")
	}
	level, comma := 0, -1
	for j, c := range t[i:] {
		switch c {
		case '<':
			level++
		case '>':
			level--
			if level < 0 || level == 0 && i+j != len(t)-1 {
				return "", true, fmt.Errorf("invalid native array type")
			}
		case ',':
			if level == 1 {
				if comma >= 0 {
					return "", true, fmt.Errorf("native arrays require one element type and one extent")
				}
				comma = i + j
			}
		}
	}
	if level != 0 || comma < 0 {
		return "", true, fmt.Errorf("invalid native array specialization")
	}
	extent := strings.TrimSpace(t[comma+1 : len(t)-1])
	n, err := strconv.ParseUint(extent, 10, 32)
	if err != nil || strconv.FormatUint(n, 10) != extent || n > 4096 {
		return "", true, fmt.Errorf("native array extent requires a canonical constant in 0..4096")
	}
	element := strings.TrimSpace(t[i+1 : comma])
	e, array, err := x.arrayValueType(element, r.scope, types, header, depth+1)
	if err != nil {
		return "", true, err
	}
	if !array {
		e, _, err = x.valueType(element, r.scope, types, false, header)
	}
	if err != nil {
		return "", true, err
	}
	result := kir.ArrayType(n, e)
	if !kir.NativeSnapshotType(result) {
		return "", true, fmt.Errorf("native arrays require at most 4096 scalar/enum/owning-string leaves")
	}
	return result, true, nil
}
