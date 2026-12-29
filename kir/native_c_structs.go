package kir

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// A C native struct is a native struct whose definition belongs to an
// imported C header. KIR names the declared C type instead of generating a
// C++ definition, so values crossing the boundary are the C type itself and
// member access follows the target compiler's layout, including packing and
// bit-fields. The member list repeats the C declaration order for checking.
//
// Encoding: native-struct:NAME:c=HEX:FIELDS, where HEX is the hexadecimal
// form of the canonical JSON of nativeStructC. Bit widths are listed per
// member; zero marks an ordinary member.
type nativeStructC struct {
	Header    string   `json:"header"`
	Symbol    string   `json:"symbol"`
	BitWidths []uint16 `json:"bitWidths,omitempty"`
}

// NativeStructCType names a by-value C struct declared in header and visible
// to C++ as symbol. widths is nil or has one entry per field.
func NativeStructCType(name, header, symbol string, fields []RecordField, widths []uint16) Type {
	binding, _ := json.Marshal(nativeStructC{Header: header, Symbol: symbol, BitWidths: widths})
	encoded, _ := json.Marshal(fields)
	return Type("native-struct:" + name + ":c=" + hex.EncodeToString(binding) + ":" + string(encoded))
}

// NativeStructCInfo reports the declaring header and C++ spelling of a C
// native struct, and its per-member bit-field widths.
func NativeStructCInfo(t Type) (header, symbol string, widths []uint16, ok bool) {
	binding, ok := nativeStructCBinding(t)
	return binding.Header, binding.Symbol, binding.BitWidths, ok
}

func isNativeCStruct(t Type) bool {
	_, ok := nativeStructCBinding(t)
	return ok
}

func nativeStructCBinding(t Type) (nativeStructC, bool) {
	body, ok := strings.CutPrefix(string(t), "native-struct:")
	if !ok {
		return nativeStructC{}, false
	}
	_, rest, _ := strings.Cut(body, ":")
	text, ok := strings.CutPrefix(rest, "c=")
	if !ok {
		return nativeStructC{}, false
	}
	text, _, _ = strings.Cut(text, ":")
	fields, ok := NativeStructFields(t)
	if !ok {
		return nativeStructC{}, false
	}
	return parseNativeCBinding(text, fields)
}

func parseNativeCBinding(text string, fields []RecordField) (nativeStructC, bool) {
	data, err := hex.DecodeString(text)
	if err != nil || hex.EncodeToString(data) != text {
		return nativeStructC{}, false
	}
	var binding nativeStructC
	if json.Unmarshal(data, &binding) != nil || !validForeignHeader(binding.Header) || !validForeignSymbol(binding.Symbol) {
		return nativeStructC{}, false
	}
	if canonical, _ := json.Marshal(binding); string(canonical) != string(data) {
		return nativeStructC{}, false
	}
	if binding.BitWidths != nil && len(binding.BitWidths) != len(fields) {
		return nativeStructC{}, false
	}
	any := false
	for i, width := range binding.BitWidths {
		if width == 0 {
			continue
		}
		any = true
		if bits, ok := nativeBitFieldBits(fields[i].Type); !ok || uint64(width) > bits {
			return nativeStructC{}, false
		}
	}
	if binding.BitWidths != nil && !any {
		return nativeStructC{}, false
	}
	return binding, true
}

// A bit-field member is an integer or boolean; its width cannot exceed the
// declared type.
func nativeBitFieldBits(t Type) (uint64, bool) {
	if t == TypeBool {
		return 1, true
	}
	bits, _ := integerTypeWidth(t)
	return uint64(bits), isRuntimeInteger(t)
}

// nativeBitField reports the declared width of a bit-field member.
func nativeBitField(t Type, member string) (uint16, bool) {
	binding, ok := nativeStructCBinding(t)
	if !ok || binding.BitWidths == nil {
		return 0, false
	}
	fields, _ := NativeStructFields(t)
	for i, field := range fields {
		if field.Name == member && binding.BitWidths[i] != 0 {
			return binding.BitWidths[i], true
		}
	}
	return 0, false
}

// nativeCStructHeaders lists the headers that declare C native structs used
// by the module, so their definitions are visible before any use.
func nativeCStructHeaders(m Module) []string {
	seen := map[string]bool{}
	var headers []string
	moduleUsesType(m, func(t Type) bool {
		typeUses(t, func(inner Type) bool {
			if binding, ok := nativeStructCBinding(inner); ok && !seen[binding.Header] {
				seen[binding.Header] = true
				headers = append(headers, binding.Header)
			}
			return false
		})
		return false
	})
	return headers
}

// validateNativeBitFieldUse rejects operations that need an addressable
// member. C and C++ cannot form a pointer, reference or offset for a
// bit-field; reads and writes go through the member access itself.
func validateNativeBitFieldUse(e Expression) error {
	switch e.Op {
	case "native-struct-array-read", "native-struct-array-ref", "native-struct-array-write", "native-struct-array-length":
		if len(e.Arguments) != 0 {
			if _, ok := nativeBitField(e.Arguments[0].Type, e.Name); ok {
				return fmt.Errorf("C bit-field %s is not an array member", e.Name)
			}
		}
	}
	return nil
}
