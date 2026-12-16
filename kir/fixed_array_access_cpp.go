package kir

// Keep the buffer and extent together for Koichiro. Check the full index
// width before any pointer arithmetic or conversion to std::size_t.
const cppFixedArrayElement = `
// @counted_by(buffer: length)
// @invalidates()
template <typename T>
static inline T& kir_fixed_array_element(T* buffer, std::size_t length, std::uint64_t slot) noexcept {
  if (slot < length) { return buffer[slot]; }
  else { kir_trap(); }
}

`

// When the optimizer proves the range, retaining the std::array type lets
// it distinguish different rows and reuse a previously stored scalar.
// Unknown and out-of-range indices still take the checked buffer path.
const cppProvenArraySlot = `#if defined(__GNUC__)
  if (__builtin_constant_p(slot < N) && slot < N) return value.at(slot);
#endif
`

func cppFixedArrayAccess(freestanding bool) string {
	proven := ""
	if !freestanding {
		proven = cppProvenArraySlot
	}
	accessor := func(qualifier string) string {
		return `// @invalidates()
template <typename T, std::size_t N, typename I>
static inline ` + qualifier + `T& kir_array_at(` + qualifier + `std::array<T, N>& value, I index) noexcept {
  if constexpr (std::is_signed_v<I>) { if (index < 0) kir_trap(); }
  const auto slot = static_cast<std::uint64_t>(index);
` + proven + `  return kir_fixed_array_element(value.data(), value.size(), slot);
}

`
	}
	return cppFixedArrayElement + accessor("") + accessor("const ")
}
