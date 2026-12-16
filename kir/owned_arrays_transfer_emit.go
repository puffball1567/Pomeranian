package kir

// Both arrays are borrowed in source order before evaluating any indices.
// Exchanging storage preserves the vector buffers and does not move elements.
func emitCPPOwnedArrayTransfer(e Expression, prefix string) string {
	switch e.Op {
	case "dynamic-box-swap-storage":
		return prefix + "kir_box_arg0.swap(kir_box_arg1); }())"
	case "dynamic-box-exchange":
		return prefix + `
if (!kir_dynamic_in_range(kir_box_arg0, kir_box_arg2) ||
    !kir_dynamic_in_range(kir_box_arg1, kir_box_arg3)) return false;
kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg2)).swap(
    kir_box_arg1.at(static_cast<std::size_t>(kir_box_arg3)));
return true; }())`
	}
	prefix += "if (std::addressof(kir_box_arg0) == std::addressof(kir_box_arg1)) return false; "
	switch e.Op {
	case "dynamic-box-transfer":
		// The allocator runs before the nonthrowing move of the source Box.
		return prefix + `
if (!kir_dynamic_in_range(kir_box_arg1, kir_box_arg2) ||
    kir_box_arg0.size() == kir_box_arg0.max_size()) return false;
const auto kir_box_index = static_cast<std::size_t>(kir_box_arg2);
using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg1)>::difference_type;` +
			emitCPPOwnedArrayGrowth(`kir_box_arg0.push_back(std::move(kir_box_arg1.at(kir_box_index)));
  kir_box_arg1.erase(kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_index))`)
	case "dynamic-box-transfer-all":
		return prefix + `
if (kir_box_arg1.size() > kir_box_arg0.max_size() - kir_box_arg0.size()) return false;` +
			emitCPPOwnedArrayGrowth(`kir_box_arg0.reserve(kir_box_arg0.size() + kir_box_arg1.size());
  for (auto& kir_box_item : kir_box_arg1) kir_box_arg0.push_back(std::move(kir_box_item));
  kir_box_arg1.clear()`)
	default:
		return emitCPPOwnedArrayRange(prefix)
	}
}
