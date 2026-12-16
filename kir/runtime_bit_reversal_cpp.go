package kir

import (
	"fmt"
	"strings"
)

// A known width can use the compiler operation directly. The template
// remains available for generic words and targets without the intrinsic.
func cppReversalName(t Type, bits bool) string {
	width, _ := integerTypeWidth(t)
	if width == 0 {
		return fmt.Sprintf("kir_reverse_word<%s, %t>", cppType(t), bits)
	}
	if bits {
		return fmt.Sprintf("kir_reverse_bits%d", width)
	}
	return fmt.Sprintf("kir_reverse_bytes%d", width)
}

func cppReversalPrelude(m Module, output *strings.Builder) string {
	used := make(map[string]bool)
	byteOrder := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			switch e.Op {
			case "bytes-encode-le", "bytes-encode-be", "bytes-decode-le", "bytes-decode-be":
				byteOrder = true
				return
			}
			if e.Op != "bit-transform" || (e.Operator != "reverseBits" && e.Operator != "reverseBytes") {
				return
			}
			t := e.Type
			if isNativeEnum(t) {
				_, _, t, _ = NativeEnumInfo(t)
			}
			if width, _ := integerTypeWidth(t); width == 8 && e.Operator == "reverseBytes" {
				return
			}
			used[cppReversalName(t, e.Operator == "reverseBits")] = true
		})
	}
	if len(used) == 0 && !byteOrder {
		return ""
	}
	output.WriteString(cppBitReversalPrelude)
	if byteOrder {
		output.WriteString(cppByteOrderPrelude)
	}
	var cleanup strings.Builder
	for _, t := range []Type{TypeU8, TypeU16, TypeU32, TypeU64} {
		width, _ := integerTypeWidth(t)
		for _, bits := range []bool{true, false} {
			name := cppReversalName(t, bits)
			if !used[name] {
				continue
			}
			op := "bswap"
			if bits {
				op = "bitreverse"
			}
			builtin := fmt.Sprintf("__builtin_%s%d", op, width)
			fmt.Fprintf(output, `#ifdef %[1]s
#error "reserved bit operation macro"
#endif
#if defined(__has_builtin)
#if __has_builtin(%[2]s)
#ifdef __clang__
// @invalidates()
extern "C" %[3]s %[2]s(%[3]s);
#endif
#define %[1]s %[2]s
#endif
#endif
#ifndef %[1]s
#define %[1]s kir_reverse_word<%[3]s, %[4]t>
#endif
`, name, builtin, cppType(t), bits)
			fmt.Fprintf(&cleanup, "#undef %s\n", name)
		}
	}
	return cleanup.String()
}

// Exchange neighboring groups in parallel. The first three stages reverse
// each byte internally. Both operations then reverse the order of bytes.
// Every shift is smaller than the unsigned working width.
const cppBitReversalPrelude = `
// @invalidates()
template <typename T, bool ReverseBits>
static constexpr T kir_reverse_word(T value) noexcept {
  using W = kir_work_t<T>;
  W x = value;
  if constexpr (ReverseBits) {
    constexpr W ones = W(0x5555555555555555ULL);
    constexpr W pairs = W(0x3333333333333333ULL);
    constexpr W nibbles = W(0x0f0f0f0f0f0f0f0fULL);
    x = ((x & ones) << 1) | ((x >> 1) & ones);
    x = ((x & pairs) << 2) | ((x >> 2) & pairs);
    x = ((x & nibbles) << 4) | ((x >> 4) & nibbles);
  }
  if constexpr (sizeof(T) >= 2) {
    constexpr W bytes = W(0x00ff00ff00ff00ffULL);
    x = ((x & bytes) << 8) | ((x >> 8) & bytes);
  }
  if constexpr (sizeof(T) >= 4) {
    constexpr W halves = W(0x0000ffff0000ffffULL);
    x = ((x & halves) << 16) | ((x >> 16) & halves);
  }
  if constexpr (sizeof(T) == 8) x = (x << 32) | (x >> 32);
  return static_cast<T>(x);
}

`
