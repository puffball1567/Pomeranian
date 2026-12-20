package cppbindings

import (
	"fmt"
	"math"
	"strconv"

	"github.com/puffball1567/pomeranian/kir"
)

func (g *cGenerator) cBufferProjection(buffer CBuffer, pointer, count int, params []cNode, result cType) (cCallProjection, error) {
	ptr, err := g.index.resolve(params[pointer].Type.Qual)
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
	if buffer.Nullable {
		projection.sourceType = kir.RecordType([]kir.RecordField{
			{Name: "present", Type: kir.TypeBool},
			{Name: "value", Type: projection.sourceType},
		})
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
