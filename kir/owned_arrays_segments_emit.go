package kir

import "fmt"

func emitCPPOwnedArraySegment(e Expression, prefix string) string {
	start := "std::size_t{0}"
	if len(e.Arguments) > 1 {
		start = "kir_dynamic_offset(kir_segment_size, kir_box_arg1)"
	}
	code := prefix + `const auto kir_segment_size = kir_box_arg0.size();
const auto kir_segment_first = ` + start + `;
using kir_segment_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type;
`
	if e.Op == "dynamic-box-rotate-at" {
		return code + `if (kir_segment_first != 0 && kir_segment_first != kir_segment_size)
 std::rotate(kir_box_arg0.begin(), kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_first), kir_box_arg0.end());
return static_cast<std::int64_t>(kir_segment_size); }())`
	}
	end := "kir_segment_size"
	if len(e.Arguments) == 3 {
		end = "kir_dynamic_offset(kir_segment_size, kir_box_arg2)"
	}
	code += fmt.Sprintf("const auto kir_segment_last = %s; ", end)
	// slice consumes the input vector. extractRange keeps the source alive
	// and erases the moved slots only after constructing the result.
	if e.Op == "dynamic-box-extract-range" || e.Op == "dynamic-slice" {
		code += fmt.Sprintf(`if (kir_segment_first >= kir_segment_last) return {};
const auto first = kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_first);
const auto last = kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_last);
%s kir_segment_out(std::make_move_iterator(first), std::make_move_iterator(last));
`, cppType(e.Type))
		if e.Op == "dynamic-box-extract-range" {
			code += "kir_box_arg0.erase(first, last); "
		}
		return code + "return kir_segment_out; }())"
	}
	return code + `if (kir_segment_first >= kir_segment_last) return std::int64_t{0};
kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_first),
 kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_last));
return static_cast<std::int64_t>(kir_segment_last - kir_segment_first); }())`
}
