package kir

// Check the remaining space by subtraction before adding lengths.
// Reserve the destination before moving any owner. Iterate over the
// source, then rebuild the erase interval from its checked offsets.
func emitCPPOwnedArrayRange(prefix string) string {
	return prefix + `
if (!kir_dynamic_count_fits(kir_box_arg2, kir_box_arg1.size())) return false;
const auto kir_box_first = static_cast<std::size_t>(kir_box_arg2);
if (!kir_dynamic_count_fits(kir_box_arg3, kir_box_arg1.size() - kir_box_first) ||
    !kir_dynamic_count_fits(kir_box_arg3, kir_box_arg0.max_size() - kir_box_arg0.size())) return false;
const auto kir_box_count = static_cast<std::size_t>(kir_box_arg3);
if (kir_box_count == 0) return true;
const auto kir_box_last = kir_box_first + kir_box_count;
using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg1)>::difference_type;` +
		emitCPPOwnedArrayGrowth(`kir_box_arg0.reserve(kir_box_arg0.size() + kir_box_count);
  const auto first = kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_first);
  const auto last = first + static_cast<kir_box_difference>(kir_box_count);
  for (auto it = first; it != last; ++it) kir_box_arg0.push_back(std::move(*it));
  kir_box_arg1.erase(kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_first),
                     kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_last))`)
}
