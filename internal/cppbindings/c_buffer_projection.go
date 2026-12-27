package cppbindings

import (
	"fmt"
	"math"
	"strconv"

	"github.com/puffball1567/pomeranian/kir"
)

func (g *cGenerator) cBufferProjection(buffer CBuffer, pointer, count int, params []cNode, result cType) (cCallProjection, error) {
	ptr, err := g.index.resolve(params[pointer].Type.Qual)
	if err != nil {
		element, columns, array, err := g.cRowPointer(params[pointer].Type)
		if array {
			if err != nil {
				return cCallProjection{}, err
			}
			return g.cRowBufferProjection(buffer, element, columns, pointer, count, params, result)
		}
	}
	if buffer.Adapter == CAdapterCopyRows {
		return cCallProjection{}, fmt.Errorf("adapter %q requires a pointer to fixed C rows", CAdapterCopyRows)
	}
	mode, qualifier := kir.CBufferParameter, "const "
	if buffer.Writable {
		mode, qualifier = kir.CWritableBufferParameter, ""
	}
	if err != nil || ptr.stars != 1 || ptr.constant == buffer.Writable {
		if buffer.Writable {
			return cCallProjection{}, fmt.Errorf("requires a pointer to mutable scalar elements")
		}
		return cCallProjection{}, fmt.Errorf("requires a pointer to const scalar elements")
	}
	element, ok := cScalarTypes[ptr.base]
	if !ok || element == kir.TypeBool || ptr.base == "long long" || ptr.base == "unsigned long long" {
		return cCallProjection{}, fmt.Errorf("unsupported contiguous C buffer element %q", ptr.base)
	}
	minimum := params[pointer].Minimum
	if minimum != 0 {
		if buffer.Nullable {
			return cCallProjection{}, fmt.Errorf("static C array parameter requires a non-nullable buffer")
		}
		if buffer.Extent != nil && *buffer.Extent < minimum {
			return cCallProjection{}, fmt.Errorf("fixed extent %d is below the static C array minimum %d", *buffer.Extent, minimum)
		}
	}
	projection := cCallProjection{
		sourceType: kir.DynamicArrayType(element),
		mode:       mode,
		signature:  []string{qualifier + g.native(element) + "* $arg", "std::size_t $arg_count"},
		argument:   "$arg",
		pairedAt:   count,
	}
	if buffer.Extent != nil {
		if *buffer.Extent > math.MaxInt32 {
			return cCallProjection{}, fmt.Errorf("fixed extent exceeds the array type limit")
		}
		projection.sourceType = kir.ArrayType(*buffer.Extent, element)
	}
	switch {
	case buffer.Nullable && buffer.Adapter == CAdapterOptionalRecord:
		projection.sourceType = kir.RecordType([]kir.RecordField{
			{Name: "present", Type: kir.TypeBool},
			{Name: "value", Type: projection.sourceType},
		})
	case buffer.Nullable:
		// The direct nullable form lends a dynamic array: an empty array is
		// the null pointer, and any other array must supply the C extent.
		projection.sourceType = kir.DynamicArrayType(element)
		projection.before = append(projection.before,
			fmt.Sprintf("if ($arg_count != 0U && $arg_count < %dULL) kir_trap();", *buffer.Extent))
	}
	if count < 0 {
		projection.before = append(projection.before, "static_cast<void>($arg_count);")
		return projection, nil
	}
	size, err := g.index.resolve(params[count].Type.Qual)
	if bits, _ := cIntegerWidth(size); err != nil || bits == 0 {
		return cCallProjection{}, fmt.Errorf("count must be a scalar C integer")
	}
	reject := "kir_trap();"
	invalid := buffer.InvalidResult
	if layout := buffer.Layout; layout != nil {
		invalid = layout.InvalidResult
	}
	if invalid != nil {
		reject, err = g.cInvalidBufferResult(result, *invalid)
		if err != nil {
			return cCallProjection{}, err
		}
	}
	if minimum != 0 && buffer.Extent == nil {
		projection.before = append(projection.before, fmt.Sprintf("if ($arg_count < %dULL) %s", minimum, reject))
	}
	length := "$arg_count"
	if buffer.CountUnit == "bytes" && element != kir.TypeU8 && element != kir.TypeI8 {
		width := "sizeof(" + g.native(element) + ")"
		projection.before = append(projection.before,
			"if ($arg_count > std::numeric_limits<std::size_t>::max() / "+width+") "+reject,
			"const std::size_t $arg_bytes = $arg_count * "+width+";")
		length = "$arg_bytes"
	}
	if buffer.Layout != nil {
		projection.guard = cBufferGuard{buffer.Layout, length, reject}
	}
	sizeC := g.spelling(size)
	projection.before = append(projection.before, "if (!std::in_range<"+sizeC+">("+length+")) "+reject)
	projection.paired = fmt.Sprintf("static_cast<%s>(%s)", sizeC, length)
	return projection, nil
}

func cIntegerWidth(t cType) (bits int, signed bool) {
	if t.stars != 0 {
		return 0, false
	}
	typ := string(cScalarTypes[t.base])
	if len(typ) == 0 || typ[0] != 'i' && typ[0] != 'u' {
		return 0, false
	}
	bits, _ = strconv.Atoi(typ[1:])
	return bits, typ[0] == 'i'
}
