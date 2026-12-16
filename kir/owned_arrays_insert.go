package kir

import "fmt"

func ownedArrayInsert(op string) bool {
	return op == "dynamic-box-push" || op == "dynamic-box-insert"
}

func validateOwnedArrayInsert(e Expression) error {
	count := 2
	if e.Op == "dynamic-box-insert" {
		count = 3
	}
	if len(e.Arguments) != count || e.Type != TypeBool {
		return fmt.Errorf("array Box insertion requires matching arity and boolean result")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok || e.Arguments[count-1].Type != OwnedScalarType(payload) || count == 3 && !isRuntimeInteger(e.Arguments[1].Type) {
		return fmt.Errorf("array Box insertion requires an owning array, matching Box and integer position when indexed")
	}
	return nil
}

func emitCPPOwnedArrayInsert(e Expression, prefix string) string {
	if e.Op == "dynamic-box-push" {
		return prefix + "if (kir_box_arg0.size() == kir_box_arg0.max_size()) return false;" + emitCPPOwnedArrayGrowth("kir_box_arg0.push_back(std::move(kir_box_arg1))")
	}
	return prefix + "const bool kir_box_valid = [](auto index, std::size_t length) noexcept { if constexpr (std::is_signed_v<decltype(index)>) { if (index < 0) return false; } return static_cast<std::uint64_t>(index) <= length; }(kir_box_arg1, kir_box_arg0.size()); if (!kir_box_valid || kir_box_arg0.size() == kir_box_arg0.max_size()) return false; using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type;" + emitCPPOwnedArrayGrowth("kir_box_arg0.insert(kir_box_arg0.begin() + static_cast<kir_box_difference>(kir_box_arg1), std::move(kir_box_arg2))")
}
