package kir

import "strings"

func emitCPPValueComparability(arrays, stringsUsed, complexValues bool) string {
	var out strings.Builder
	out.WriteString(`
namespace kir_records {
// C++ also compares function pointers, vectors and maps. Record equality
// and comparable type parameters use the same KIR value rules.
template<class T> inline constexpr bool value_comparable =
  kir_integer<T> || kir_floating<T> || std::is_same_v<T, bool>;
template<class T> requires std::is_enum_v<T>
inline constexpr bool value_comparable<T> =
  kir_integer<std::underlying_type_t<T>>;
template<class T> concept comparable = value_comparable<T>;
template<class... Fields> inline constexpr bool fields_comparable =
  (value_comparable<Fields> && ...);
`)
	if arrays {
		out.WriteString("template<class T, std::size_t N> inline constexpr bool value_comparable<std::array<T, N>> = value_comparable<T>;\n")
	}
	if stringsUsed {
		out.WriteString("template<> inline constexpr bool value_comparable<std::string> = true;\n")
	}
	if complexValues {
		out.WriteString("template<class T> inline constexpr bool value_comparable<kir_complex<T>> = kir_floating<T>;\n")
	}
	out.WriteString("}\n")
	return out.String()
}
