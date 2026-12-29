package cppbindings

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/puffball1567/pomeranian/kir"
)

func (g *cGenerator) recordMember(field cNode, depth int) (kir.Type, error) {
	if !field.Bitfield {
		return g.recordField(field.Type.Qual, depth)
	}
	// The adapter initializes and reads the actual bit-field in the C record.
	// Its declared scalar type carries the value across the wrapper.
	typ, err := g.index.resolve(field.Type.Qual)
	if err == nil && typ.stars == 0 {
		scalar := cScalarTypes[typ.base]
		switch scalar {
		case kir.TypeI8, kir.TypeU8, kir.TypeI16, kir.TypeU16, kir.TypeI32, kir.TypeU32, kir.TypeI64, kir.TypeU64, kir.TypeBool:
			return scalar, nil
		}
	}
	return "", fmt.Errorf("C bit-field requires a supported integer or boolean member")
}

func (g *cGenerator) recordField(spelling string, depth int) (kir.Type, error) {
	t, bounds, err := g.recordFieldDeclarator(spelling)
	if err != nil {
		return "", err
	}
	value, err := g.value(t, depth)
	if err != nil {
		return "", err
	}
	for i := len(bounds) - 1; i >= 0; i-- {
		value = kir.ArrayType(bounds[i], value)
	}
	return value, nil
}

// Keep field extents separate from pointer and function declarators. Clang
// folds constant bounds in qualType but can retain a typedef for a whole row.
func (g *cGenerator) recordFieldDeclarator(spelling string) (cType, []uint64, error) {
	var bounds []uint64
	constant := false
	for aliases := 0; ; aliases++ {
		if aliases > 32 {
			return cType{}, nil, fmt.Errorf("C field typedef chain exceeds 32 levels")
		}
		base, tail, array := strings.Cut(spelling, "[")
		for array {
			size, rest, ok := strings.Cut(tail, "]")
			if !ok || size == "" {
				return cType{}, nil, fmt.Errorf("flexible or incomplete array field requires a runtime extent")
			}
			n, err := strconv.ParseUint(size, 10, 31)
			if err != nil || n == 0 || len(bounds) >= 8 {
				return cType{}, nil, fmt.Errorf("expected positive fixed array bounds in at most 8 dimensions")
			}
			bounds = append(bounds, n)
			tail, array = strings.CutPrefix(rest, "[")
			if !array && tail != "" {
				return cType{}, nil, fmt.Errorf("unsupported C array field declarator %q", spelling)
			}
		}
		spelling = strings.TrimSpace(base)
		// A qualified array typedef carries its extents on the alias.
		words := strings.Fields(spelling)
		aliasName := spelling
		if len(words) == 2 {
			switch {
			case words[0] == "const":
				aliasName = words[1]
			case words[1] == "const":
				aliasName = words[0]
			}
		}
		alias, ok := g.index.typedefs[aliasName]
		if !ok {
			break
		}
		constant = constant || aliasName != spelling
		spelling = alias.Type.Qual
	}
	t, err := g.index.resolve(spelling)
	if t.stars == 0 {
		t.constant = t.constant || constant
	}
	return t, bounds, err
}
