package kir

import "fmt"

func ownedArrayStorage(op string) bool {
	return op == "dynamic-box-empty" || op == "dynamic-box-reserve" || op == "dynamic-box-capacity"
}

func validateOwnedArrayStorage(e Expression) error {
	count, result := 1, TypeI64
	if e.Op == "dynamic-box-empty" {
		result = TypeBool
	}
	if e.Op == "dynamic-box-reserve" {
		count, result = 2, TypeBool
	}
	if len(e.Arguments) != count || e.Type != result || !isOwnedArray(e.Arguments[0].Type) {
		return fmt.Errorf("array Box storage requires an owning array and matching arity/result")
	}
	if count == 2 && !isRuntimeInteger(e.Arguments[1].Type) {
		return fmt.Errorf("array Box reserve requires a fixed-width integer capacity")
	}
	return nil
}

func emitCPPOwnedArrayStorage(e Expression, prefix string) string {
	if e.Op == "dynamic-box-empty" {
		return prefix + "return kir_box_arg0.empty(); }())"
	}
	if e.Op == "dynamic-box-capacity" {
		return prefix + "return static_cast<std::int64_t>(kir_box_arg0.capacity()); }())"
	}
	return prefix + "const bool kir_box_ok = [](auto count, std::size_t limit) noexcept { if constexpr (std::is_signed_v<decltype(count)>) { if (count < 0) return false; } return static_cast<std::uint64_t>(count) <= limit; }(kir_box_arg1, kir_box_arg0.max_size()); if (!kir_box_ok) return false;" + emitCPPOwnedArrayGrowth("kir_box_arg0.reserve(static_cast<std::size_t>(kir_box_arg1))")
}
