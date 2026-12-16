package kir

import "fmt"

func emitCPPOwnedArrayValueAccess(e Expression, prefix string) string {
	if e.Op == "dynamic-box-at" {
		return prefix + fmt.Sprintf(`%s kir_access_result{};
const auto kir_access_size = kir_box_arg0.size();
const auto kir_access_position = kir_sequence_position(kir_access_size, kir_box_arg1, true);
if (kir_access_position < kir_access_size) {
 kir_access_result.F0 = true; kir_access_result.F1 = kir_box_arg0.at(kir_access_position).read();
} return kir_access_result; }())`, cppType(e.Type))
	}
	start := "std::int64_t{0}"
	if len(e.Arguments) == 3 {
		start = "kir_box_arg2"
	}
	code := prefix + "const auto kir_search_size = kir_box_arg0.size(); "
	if e.Op == "dynamic-box-last-index-of" {
		bound := "kir_search_size"
		if len(e.Arguments) == 3 {
			code += `const auto kir_search_start = kir_box_arg2;
const auto kir_search_bound = [](std::size_t size, std::int64_t index) noexcept -> std::size_t {
 if (index < 0) { const auto distance = std::uint64_t{0} - static_cast<std::uint64_t>(index);
  return distance > size ? 0 : size - static_cast<std::size_t>(distance) + 1; }
 const auto offset = static_cast<std::uint64_t>(index);
 return offset >= size ? size : static_cast<std::size_t>(offset) + 1;
}(kir_search_size, kir_search_start); `
			bound = "kir_search_bound"
		}
		code += "for (std::size_t kir_search_cursor = " + bound + "; kir_search_cursor != 0;) { const auto kir_search_index = --kir_search_cursor; "
	} else {
		code += "const auto kir_search_bound = kir_dynamic_offset(kir_search_size, " + start + "); for (std::size_t kir_search_index = kir_search_bound; kir_search_index < kir_search_size; ++kir_search_index) { "
	}
	found, missing := "static_cast<std::int64_t>(kir_search_index)", "std::int64_t{-1}"
	if e.Op == "dynamic-box-includes" {
		found, missing = "true", "false"
	}
	return code + "if (kir_box_arg0.at(kir_search_index).value_equal(kir_box_arg1)) return " + found + "; } return " + missing + "; }())"
}
