package kir

import "fmt"

// Keep the field selection inside the checked accessor. GCC can then see
// which part of a returned aggregate is used and eliminate unrelated stores.
// The concrete receiver type also exposes the declared extent to Koichiro.
func cppArrayFieldHelperName(field string, length uint64) string {
	return fmt.Sprintf("kir_native_field_at_%d_%s", length, field)
}

func cppArrayFieldHelpers(receiver, field string, length uint64) string {
	name := cppArrayFieldHelperName(field, length)
	accessor := func(qualifier string) string {
		return fmt.Sprintf(`// @invalidates()
// @returns_into(parent)
[[maybe_unused]] static inline auto& %s(%s%s& parent, std::uint64_t slot) noexcept {
  if (slot < %d) { return parent.%s[slot]; }
  else { kir_trap(); }
}
`, name, qualifier, receiver, length, field)
	}
	return accessor("") + accessor("const ")
}
