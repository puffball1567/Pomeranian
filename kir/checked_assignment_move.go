package kir

// A direct projection of an edited value can replace its receiver without
// retaining the discarded result fields or a second copy of the receiver.
func cppCheckedAssignmentBindings(s Statement, f Function, bindings map[string]string) map[string]string {
	if s.Op != "assign" || s.Value == nil || s.Value.Op != "record-field" || len(s.Value.Arguments) != 1 ||
		isMoveOnly(s.Value.Type) || !cppHeapStorageValue(s.Value.Type) {
		return bindings
	}
	edit := s.Value.Arguments[0]
	var field string
	switch edit.Op {
	case "dynamic-write", "dynamic-insert", "dynamic-insert-all", "array-write", "sequence-with", "sequence-write", "dynamic-erase-range", "dynamic-replace-range", "map-insert-if-absent", "map-replace", "map-exchange":
		field = "value"
	case "dynamic-pop", "dynamic-shift", "dynamic-remove", "map-take", "dynamic-extract-range", "dynamic-exchange-range":
		field = "rest"
	default:
		return bindings
	}
	if s.Value.Name != field {
		return bindings
	}
	return cppSelfEditBindings(s, edit, f, bindings)
}

// The edit takes the first operand by value. Transferring the destination
// into it is safe when the rest of the expression cannot observe the old
// binding or call code with unknown effects.
func cppSelfEditBindings(s Statement, edit Expression, f Function, bindings map[string]string) map[string]string {
	if !cppCanReuseEditReceiver(s, edit, f) {
		return bindings
	}
	out := copyNames(bindings)
	out[s.Name] = "std::move(" + bindings[s.Name] + ")"
	return out
}

func cppCanReuseEditReceiver(s Statement, edit Expression, f Function) bool {
	if len(edit.Arguments) == 0 {
		return false
	}
	first := edit.Arguments[0]
	if first.Op != "variable" || first.Name != s.Name || first.Type != s.Value.Type {
		return false
	}
	for _, p := range f.Parameters {
		if p.Name == s.Name && p.Ownership != OwnershipValue {
			return false
		}
	}
	for _, a := range edit.Arguments[1:] {
		if !cppReadOnlyOperand(a) || cppReadsEditReceiver(a, s.Name) {
			return false
		}
	}
	return true
}

func cppReadsEditReceiver(e Expression, name string) bool {
	if e.Op == "variable" && e.Name == name {
		return true
	}
	for _, a := range e.Arguments {
		if cppReadsEditReceiver(a, name) {
			return true
		}
	}
	return false
}
