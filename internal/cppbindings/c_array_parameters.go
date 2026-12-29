package cppbindings

import (
	"fmt"
	"strings"

	"github.com/puffball1567/pomeranian/kir"
)

// Clang reports adjusted parameter types. A one-dimensional array becomes
// a scalar pointer, while a multidimensional parameter retains its row type.
func (g *cGenerator) cRowPointer(typ discoveryType) (cType, uint64, bool, error) {
	spelling := typ.Desugared
	if spelling == "" {
		spelling = typ.Qual
	}
	base, tail, grouped := strings.Cut(spelling, "(")
	if grouped {
		declarator, dimensions, closed := strings.Cut(tail, ")")
		if !closed || !strings.HasPrefix(strings.TrimSpace(dimensions), "[") {
			return cType{}, 0, false, nil
		}
		pointerQualifiers, pointer := strings.CutPrefix(strings.TrimSpace(declarator), "*")
		if !pointer {
			return cType{}, 0, false, nil
		}
		for _, word := range strings.Fields(pointerQualifiers) {
			if word != "const" && word != "restrict" && word != "__restrict" && word != "__restrict__" {
				return cType{}, 0, true, fmt.Errorf("C row buffer requires a single pointer to a fixed scalar row")
			}
		}
		spelling = strings.TrimSpace(base) + strings.TrimSpace(dimensions)
	} else {
		// A typedef for the whole row can remain in the adjusted spelling.
		row, declarator, pointer := strings.Cut(spelling, "*")
		if !pointer {
			return cType{}, 0, false, nil
		}
		for _, word := range strings.Fields(declarator) {
			if word != "const" && word != "restrict" && word != "__restrict" && word != "__restrict__" {
				return cType{}, 0, false, nil
			}
		}
		spelling = strings.TrimSpace(row)
	}
	element, dimensions, err := g.recordFieldDeclarator(spelling)
	if !grouped && len(dimensions) == 0 {
		return cType{}, 0, false, nil
	}
	if err != nil || len(dimensions) != 1 || element.stars != 0 {
		return cType{}, 0, true, fmt.Errorf("C row buffer requires exactly one positive fixed column extent with scalar elements")
	}
	return element, dimensions[0], true, nil
}

func (g *cGenerator) cRowBufferProjection(buffer CBuffer, element cType, columns uint64, pointer, count int, params []cNode, result cType) (cCallProjection, error) {
	if buffer.Nullable || buffer.Layout != nil {
		return cCallProjection{}, fmt.Errorf("C row buffers require non-nullable fixed rows without a layout contract")
	}
	if buffer.Writable && element.constant {
		return cCallProjection{}, fmt.Errorf("writable C row buffer requires mutable rows")
	}
	if !buffer.Writable && !element.constant {
		return cCallProjection{}, fmt.Errorf("C row buffer requires a non-nullable read-only pointer to const rows")
	}
	if buffer.Extent == nil || *buffer.Extent == 0 {
		return cCallProjection{}, fmt.Errorf("C row buffer requires a fixed row extent")
	}
	rows := *buffer.Extent
	if minimum := params[pointer].Minimum; rows < minimum {
		return cCallProjection{}, fmt.Errorf("fixed row extent %d is below the static C array minimum %d", rows, minimum)
	}
	typ := kir.ArrayType(rows, kir.ArrayType(columns, cScalarTypes[element.base]))
	_, _, scalar, ok := kir.CRowBufferInfo(typ)
	if !ok {
		return cCallProjection{}, fmt.Errorf("C row buffer requires supported scalars and at most 256 elements")
	}
	mode, qualifier := kir.CRowBufferParameter, "const "
	if buffer.Writable {
		if bits, _ := cIntegerWidth(result); bits == 0 {
			return cCallProjection{}, fmt.Errorf("writable C row buffer requires an integer result")
		}
		if buffer.InvalidResult != nil {
			if _, err := g.cInvalidBufferResult(result, *buffer.InvalidResult); err != nil {
				return cCallProjection{}, err
			}
		}
		mode, qualifier = kir.CWritableRowBufferParameter, ""
	}
	projection := cCallProjection{
		sourceType: typ,
		mode:       mode,
		signature:  []string{fmt.Sprintf("%sstd::array<std::array<%s, %d>, %d>& $arg", qualifier, g.native(scalar), columns, rows)},
		argument:   "$arg_rows",
		pairedAt:   count,
	}
	if count >= 0 {
		if buffer.CountUnit == "bytes" {
			return cCallProjection{}, fmt.Errorf("C row buffer count measures rows")
		}
		size, err := g.index.resolve(params[count].Type.Qual)
		bits, signed := cIntegerWidth(size)
		if err != nil || bits == 0 {
			return cCallProjection{}, fmt.Errorf("row count must be a scalar C integer")
		}
		if signed {
			bits--
		}
		if bits < 64 && rows >= uint64(1)<<bits {
			return cCallProjection{}, fmt.Errorf("fixed row extent %d exceeds the C count range", rows)
		}
		nativeCount := g.spelling(size)
		projection.before = append(projection.before, fmt.Sprintf(
			"static_assert(std::in_range<%s>(std::size_t{%d}), \"fixed row extent exceeds the C count range\");", nativeCount, rows))
		projection.paired = fmt.Sprintf("static_cast<%s>(%d)", nativeCount, rows)
	}
	native := g.spelling(element)
	if buffer.Adapter != CAdapterCopyRows {
		// The direct form lends the caller's storage. std::array is a standard
		// layout aggregate whose first member is the C array, so a pointer to
		// the first row is pointer-interconvertible with that row. The checks
		// require the rows to be contiguous with the C row stride.
		if element.base == "long long" || element.base == "unsigned long long" {
			return cCallProjection{}, fmt.Errorf("C row element %s differs from the source integer type; select adapter %q", element.base, CAdapterCopyRows)
		}
		source := g.native(scalar)
		row := fmt.Sprintf("std::array<%s, %d>", source, columns)
		projection.before = append(projection.before,
			fmt.Sprintf("static_assert(std::is_same_v<%s, %s>, \"direct C rows require the source element type\");", native, source),
			fmt.Sprintf("static_assert(std::is_standard_layout_v<%s> && sizeof(%s) == sizeof(%s[%d]) && alignof(%s) == alignof(%s[%d]), \"direct C rows require the C row layout\");",
				row, row, native, columns, row, native, columns),
			fmt.Sprintf("static_assert(sizeof(std::array<%s, %d>) == %d * sizeof(%s[%d]), \"direct C rows require contiguous rows\");", row, rows, rows, native, columns),
			fmt.Sprintf("%s%s (*const $arg_rows)[%d] = reinterpret_cast<%s%s (*)[%d]>($arg.data());", qualifier, native, columns, qualifier, native, columns))
		return projection, nil
	}
	// The copy adapter builds real C array objects with the declared stride.
	projection.before = append(projection.before,
		fmt.Sprintf("static_assert(sizeof(%s) == sizeof(%s), \"C row element width differs from source type\");", native, g.native(scalar)),
		fmt.Sprintf("%s%s $arg_rows[%d][%d] = {", qualifier, native, rows, columns))
	for row := range rows {
		projection.before = append(projection.before, "  {")
		for column := range columns {
			input := fmt.Sprintf("    static_cast<%s>($arg[%d][%d]),", native, row, column)
			projection.before = append(projection.before, input)
			if buffer.Writable {
				projection.after = append(projection.after, fmt.Sprintf("$arg[%d][%d] = static_cast<%s>($arg_rows[%d][%d]);", row, column, g.native(scalar), row, column))
			}
		}
		projection.before = append(projection.before, "  },")
	}
	projection.before = append(projection.before, "};")
	return projection, nil
}
