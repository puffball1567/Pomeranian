package kir

import "fmt"

func emitCPPOwnedArrayRangeMutation(e Expression, prefix string) string {
	if ownedArraySegment(e.Op) {
		return emitCPPOwnedArraySegment(e, prefix)
	}
	if e.Op == "dynamic-box-reverse" {
		return prefix + "const auto kir_range_size = kir_box_arg0.size(); std::reverse(kir_box_arg0.begin(), kir_box_arg0.end()); return static_cast<std::int64_t>(kir_range_size); }())"
	}
	start, end := "std::int64_t{0}", "kir_range_size"
	if e.Op == "dynamic-box-fill" {
		if len(e.Arguments) > 2 {
			start = "kir_box_arg2"
		}
		if len(e.Arguments) > 3 {
			end = "kir_dynamic_offset(kir_range_size, kir_box_arg3)"
		}
	} else {
		start = "kir_box_arg2"
		if len(e.Arguments) > 3 {
			end = "kir_dynamic_offset(kir_range_size, kir_box_arg3)"
		}
	}
	code := prefix + fmt.Sprintf("const auto kir_range_size = kir_box_arg0.size(); const auto kir_range_first = kir_dynamic_offset(kir_range_size, %s); const auto kir_range_last = %s; ", start, end)
	if e.Op == "dynamic-box-fill" {
		return code + "if (kir_range_first >= kir_range_last) return std::int64_t{0}; for (std::size_t kir_range_index = kir_range_first; kir_range_index < kir_range_last; ++kir_range_index) kir_box_arg0[kir_range_index].write(kir_box_arg1); return static_cast<std::int64_t>(kir_range_last - kir_range_first); }())"
	}
	// Clamped offsets and the minimum of both remaining lengths bound
	// every index below size. Copy payloads without moving the boxes.
	code += `const auto kir_range_target = kir_dynamic_offset(kir_range_size, kir_box_arg1);
const auto kir_range_available = kir_range_first < kir_range_last ? kir_range_last - kir_range_first : std::size_t{0};
const auto kir_range_count = std::min(kir_range_available, kir_range_size - kir_range_target);
if (kir_range_count == 0 || kir_range_target == kir_range_first) return static_cast<std::int64_t>(kir_range_count);
const bool kir_range_backward = kir_range_target > kir_range_first &&
    kir_range_target - kir_range_first < kir_range_count;
for (std::size_t cursor = 0; cursor < kir_range_count; ++cursor) {
  const auto offset = kir_range_backward ? kir_range_count - 1 - cursor : cursor;
  kir_box_arg0[kir_range_target + offset].write(kir_box_arg0[kir_range_first + offset].read());
}
return static_cast<std::int64_t>(kir_range_count); }())`
	return code
}
