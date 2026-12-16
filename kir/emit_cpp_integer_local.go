package kir

import (
	"fmt"
	"strings"
)

// Keep the bounds as typed constants, including at low optimization levels.
const cppIntegerLimitsPrelude = `
template <typename T> inline constexpr T kir_integer_max = std::numeric_limits<T>::max();
template <typename T> inline constexpr T kir_integer_lowest = std::numeric_limits<T>::lowest();
`

// Keep a local success flag and payload visible to the optimizer. Small
// records crossing a helper's return boundary can require packing both
// fields into one register and then extracting them again. Only reuse
// ordinary scalar loads. Calls, computed paths and contract reads keep
// their single-evaluation lowering.
func cppIntegerLocal(out *strings.Builder, padding, name string, e Expression, bindings, reads map[string]string) string {
	switch e.Op {
	case "integer-convert-checked", "integer-convert-saturating", "integer-bit-ceil-checked", "integer-align-up", "integer-align-down":
	default:
		return ""
	}
	for _, arg := range e.Arguments {
		if arg.Op != "variable" || !isRuntimeInteger(arg.Type) || reads[arg.Name] == "" || bindings[arg.Name] != reads[arg.Name] {
			return ""
		}
	}
	input := e.Arguments[0]
	x := reads[input.Name]
	t := cppType(input.Type)
	if e.Op == "integer-convert-saturating" {
		if !isRuntimeInteger(e.Type) {
			return ""
		}
		fmt.Fprintf(out, "%sconst %s %s_input = %s;\n", padding, t, name, x)
		return cppSaturatingCast(input.Type, e.Type, name+"_input")
	}

	ok := name + "_ok"
	switch e.Op {
	case "integer-convert-checked":
		fields, _ := RecordInfo(e.Type)
		to := cppType(fields[1].Type)
		fmt.Fprintf(out, "%sconst bool %s = std::in_range<%s>(%s);\n", padding, ok, to, x)
		return fmt.Sprintf("{%s, %s ? static_cast<%s>(%s) : %s{}}", ok, ok, to, x, to)
	case "integer-bit-ceil-checked":
		overflow := name + "_overflow"
		fmt.Fprintf(out, "%sconst bool %s = %s > kir_highest_power<%s>;\n", padding, overflow, x, t)
		return fmt.Sprintf("{!%s, %s ? %s{} : std::bit_ceil(%s)}", overflow, overflow, t, x)
	default:
		alignment := reads[e.Arguments[1].Name]
		mask := name + "_mask"
		fmt.Fprintf(out, "%sconst %s %s = static_cast<%s>(%s - %s{1});\n", padding, t, mask, t, alignment, t)
		condition := "std::has_single_bit(" + alignment + ")"
		if e.Op == "integer-align-up" {
			condition += " && " + x + " <= kir_integer_max<" + t + "> - " + mask
			x = "(" + x + " + " + mask + ")"
		}
		fmt.Fprintf(out, "%sconst bool %s = %s;\n", padding, ok, condition)
		return fmt.Sprintf("{%s, %s ? static_cast<%s>(%s & ~%s) : %s{}}", ok, ok, t, x, mask, t)
	}
}

// Compare only against limits representable in the source type. In
// particular, converting a negative lower bound to unsigned would invert
// the range check.
func cppSaturatingCast(from, to Type, value string) string {
	sourceBits, sourceSigned := integerTypeWidth(from)
	targetBits, targetSigned := integerTypeWidth(to)
	result := value
	if sourceSigned {
		sourceBits--
	}
	if targetSigned {
		targetBits--
	}
	bound := func(limit string) string {
		return "static_cast<" + cppType(from) + ">(kir_integer_" + limit + "<" + cppType(to) + ">)"
	}
	if sourceBits > targetBits {
		high := bound("max")
		result = value + " > " + high + " ? " + high + " : " + result
	}
	if sourceSigned && (!targetSigned || sourceBits > targetBits) {
		low := bound("lowest")
		result = value + " < " + low + " ? " + low + " : " + result
	}
	return cppIntegerArgument(to, result)
}
