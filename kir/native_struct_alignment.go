package kir

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type nativeAlignment struct {
	bytes uint64
	typ   Type
}

func splitNativeAlignment(body string) (string, string, bool) {
	if rest, present := strings.CutPrefix(body, "align="); present {
		alignments, fields, ok := strings.Cut(rest, ":")
		return alignments, fields, ok && alignments != ""
	}
	return "", body, true
}

// The first slot describes the aggregate. The remaining slots follow member
// declaration order. All-zero alignment keeps the existing KIR descriptor.
func parseNativeAlignments(text string, count int) ([][]nativeAlignment, bool) {
	if text == "" {
		return nil, true
	}
	values := strings.Split(text, ",")
	if len(values) != count {
		return nil, false
	}
	alignments := make([][]nativeAlignment, count)
	any := false
	for i, slot := range values {
		if slot == "0" {
			continue
		}
		for _, value := range strings.Split(slot, "+") {
			alignment, ok := parseNativeAlignment(value)
			if !ok {
				return nil, false
			}
			alignments[i] = append(alignments[i], alignment)
		}
		any = true
	}
	return alignments, any
}

func parseNativeAlignment(value string) (nativeAlignment, bool) {
	if encoded, symbolic := strings.CutPrefix(value, "@"); symbolic {
		decoded, err := hex.DecodeString(encoded)
		typ := Type(decoded)
		ok := err == nil && hex.EncodeToString(decoded) == encoded && validNativeAlignmentType(typ)
		return nativeAlignment{typ: typ}, ok
	}
	n, err := strconv.ParseUint(value, 10, 64)
	ok := err == nil && strconv.FormatUint(n, 10) == value && n != 0 && n&(n-1) == 0
	return nativeAlignment{bytes: n}, ok
}

func validNativeAlignmentType(typ Type) bool {
	if nativeAggregateScalar(typ) || isNativeStruct(typ) || isNativeUnion(typ) {
		return true
	}
	_, _, ok := NativeStructArrayShape(typ)
	return ok
}

// NativeAggregateAlignmentTypes lists type dependencies used by alignas clauses.
func NativeAggregateAlignmentTypes(t Type) []Type {
	if strings.HasPrefix(string(t), "native-union:") {
		_, spec, _ := nativeUnionDescriptor(t)
		return nativeAlignmentTypes(spec)
	}
	return NativeStructAlignmentTypes(t)
}

// NativeStructAlignmentTypes lists types named by a native struct's alignas clauses.
func NativeStructAlignmentTypes(t Type) []Type {
	_, spec, _ := nativeStructDescriptor(t)
	return nativeAlignmentTypes(spec)
}

func nativeAlignmentTypes(spec [][]nativeAlignment) []Type {
	var types []Type
	for _, slot := range spec {
		for _, alignment := range slot {
			if alignment.typ != "" {
				types = append(types, alignment.typ)
			}
		}
	}
	return types
}

func cppNativeAlignments(spec [][]nativeAlignment, slot int) []string {
	if len(spec) == 0 {
		return nil
	}
	values := make([]string, 0, len(spec[slot]))
	for _, alignment := range spec[slot] {
		if alignment.typ != "" {
			values = append(values, "alignof("+cppType(alignment.typ)+")")
		} else {
			values = append(values, fmt.Sprintf("%dULL", alignment.bytes))
		}
	}
	return values
}

func cppStrongestAlignment(values []string) string {
	switch len(values) {
	case 0:
		return ""
	case 1:
		return values[0]
	}
	return "kir_strictest_native_alignment<" + strings.Join(values, ", ") + ">()"
}

// Check every request even when another request determines the final layout.
const cppStrongestAlignmentHelper = `template<std::uint64_t Request>
struct alignas(Request) kir_native_alignment_probe {};

template<std::uint64_t First, std::uint64_t... Requests>
consteval std::uint64_t kir_strictest_native_alignment() noexcept {
  static_assert(alignof(kir_native_alignment_probe<First>) == First &&
                ((alignof(kir_native_alignment_probe<Requests>) == Requests) && ...),
                "unsupported native alignment request");
  std::uint64_t strongest = First;
  ((strongest = strongest < Requests ? Requests : strongest), ...);
  return strongest;
}
`
