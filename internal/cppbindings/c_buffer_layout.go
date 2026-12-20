package cppbindings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/puffball1567/pomeranian/internal/cppdefine"
)

func validateCBufferLayout(buffer CBuffer, layout *CBufferLayout) error {
	if buffer.CountUnit != "bytes" || buffer.Nullable {
		return fmt.Errorf("layout requires a non-nullable buffer counted in bytes")
	}
	if layout.BytesPerUnit == 0 || layout.InvalidResult == nil {
		return fmt.Errorf("layout needs positive bytesPerUnit and an explicit invalidResult")
	}
	for _, selector := range []string{layout.Width, layout.Height, layout.Stride} {
		for _, part := range strings.Split(selector, ".") {
			if !cppdefine.IsIdentifier(part) {
				return fmt.Errorf("layout needs width, height and stride parameter or field names")
			}
		}
	}
	return nil
}

func (g *cGenerator) cInvalidBufferResult(result cType, value int64) (string, error) {
	bits, signed := cIntegerWidth(result)
	if bits == 0 {
		return "", fmt.Errorf("checked buffer requires a scalar C integer result")
	}
	literal := strconv.FormatInt(value, 10)
	var err error
	if signed {
		_, err = strconv.ParseInt(literal, 10, bits)
	} else {
		_, err = strconv.ParseUint(literal, 10, bits)
	}
	if err != nil {
		return "", fmt.Errorf("buffer invalidResult is outside the C result type's range")
	}
	if literal == "-9223372036854775808" {
		literal = "(-9223372036854775807LL - 1)"
	}
	return "return " + g.fromC(cScalarTypes[result.base], literal) + ";", nil
}

type cBufferGuard struct {
	layout          *CBufferLayout
	bytes, onReject string
}

func (g *cGenerator) cLayoutInput(selector string, params []cNode, args []string, projections map[int]cCallProjection, secondary map[int]bool) (string, error) {
	parts := strings.Split(selector, ".")
	i := slices.IndexFunc(params, func(param cNode) bool { return param.Name == parts[0] })
	if i < 0 || secondary[i] || projections[i].mode != "" {
		return "", fmt.Errorf("layout input %q must refer to an independent C parameter", selector)
	}
	spelling := params[i].Type.Qual
	for j, part := range parts[1:] {
		typ, err := g.index.resolve(spelling)
		if err != nil || typ.stars != 0 || !strings.HasPrefix(typ.base, "struct ") || j >= 8 {
			return "", fmt.Errorf("layout input %q must select by-value C struct fields", selector)
		}
		fields := g.index.tags[typ.base].Inner
		field := slices.IndexFunc(fields, func(node cNode) bool { return node.Kind == "FieldDecl" && node.Name == part })
		if field < 0 {
			return "", fmt.Errorf("layout input %q selects a missing C struct field", selector)
		}
		spelling = fields[field].Type.Qual
	}
	typ, err := g.index.resolve(spelling)
	if bits, _ := cIntegerWidth(typ); err != nil || bits == 0 {
		return "", fmt.Errorf("layout input %q must be a scalar C integer", selector)
	}
	if len(parts) == 1 {
		return args[i], nil
	}
	return args[i] + "." + strings.Join(parts[1:], "."), nil
}

func (g *cGenerator) cLayoutChecks(guard cBufferGuard, params []cNode, args []string, projections map[int]cCallProjection, secondary map[int]bool) ([]string, error) {
	layout, fail := guard.layout, guard.onReject
	lines := []string{"{"}
	for _, dim := range []struct{ name, selector string }{
		{"width", layout.Width}, {"height", layout.Height}, {"stride", layout.Stride},
	} {
		value, err := g.cLayoutInput(dim.selector, params, args, projections, secondary)
		if err != nil {
			return nil, err
		}
		qualifier := "const "
		if dim.name == "stride" && layout.ZeroStrideIsPacked {
			qualifier = ""
		}
		lines = append(lines,
			fmt.Sprintf("  if (!std::in_range<std::size_t>(%s)) %s", value, fail),
			fmt.Sprintf("  %sstd::size_t %s = static_cast<std::size_t>(%s);", qualifier, dim.name, value))
	}
	lines = append(lines,
		fmt.Sprintf("  if (height == 0 || width == 0 || width > %s / %dULL) %s", guard.bytes, layout.BytesPerUnit, fail),
		fmt.Sprintf("  const std::size_t row_bytes = width * %dULL;", layout.BytesPerUnit))
	if layout.ZeroStrideIsPacked {
		lines = append(lines, "  if (stride == 0) stride = row_bytes;")
	}
	// The first check guarantees row_bytes fits and is positive. The second
	// check short circuits before division by an undersized or zero stride.
	lines = append(lines,
		fmt.Sprintf("  if (stride < row_bytes || (height - 1) > (%s - row_bytes) / stride) %s", guard.bytes, fail), "}")
	return lines, nil
}
