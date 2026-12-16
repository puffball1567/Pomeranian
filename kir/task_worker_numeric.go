package kir

// These operations have already passed ordinary expression/type validation.
// They use only copied scalars and checked scalar snapshots: no owner, reference,
// external call, allocator or synchronization capability can be constructed here.
func taskWorkerNumericOperation(op string) bool {
	switch op {
	case "float-math", "float-to-integer",
		"checked-add", "checked-sub", "checked-mul",
		"integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs",
		"integer-compare", "integer-in-range",
		"integer-convert-checked", "integer-convert-saturating",
		"integer-midpoint", "integer-try-gcd", "integer-try-lcm",
		"integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned":
		return true
	}
	return false
}
