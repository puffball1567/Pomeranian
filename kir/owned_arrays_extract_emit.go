package kir

import "fmt"

// Extraction returns an independent scalar and destroys exactly the removed
// owner. Bounds checks precede access; no vector reference escapes the lambda.
func emitCPPOwnedArrayExtraction(e Expression, prefix string) string {
	index, item := "std::size_t{0}", "kir_box_arg0.front()"
	valid := "!kir_box_arg0.empty()"
	if e.Op == "dynamic-box-pop" {
		item = "kir_box_arg0.back()"
	}
	if e.Op == "dynamic-box-remove" {
		valid = "kir_dynamic_in_range(kir_box_arg0, kir_box_arg1)"
		index = "static_cast<std::size_t>(kir_box_arg1)"
		item = "kir_box_arg0.at(" + index + ")"
	}
	remove := "kir_box_arg0.pop_back();"
	if e.Op != "dynamic-box-pop" {
		remove = "using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type; kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_box_difference>(" + index + "));"
	}
	return prefix + fmt.Sprintf("%s kir_box_out{}; kir_box_out.F0 = %s; if (kir_box_out.F0) { kir_box_out.F1 = %s.read(); %s } return kir_box_out; }())", cppType(e.Type), valid, item, remove)
}
