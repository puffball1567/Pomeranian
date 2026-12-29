package kir

// std::string supports direct self-append. A derived suffix that observes
// the destination still needs an independent snapshot before mutation.
func cppStringAppendAssignment(s Statement, f Function) bool {
	if s.Op != "assign" || s.Value == nil || s.Value.Op != "string-concat" || s.Value.Type != TypeString || len(s.Value.Arguments) != 2 {
		return false
	}
	first, suffix := s.Value.Arguments[0], s.Value.Arguments[1]
	if first.Op != "variable" || first.Type != TypeString || first.Name != s.Name || suffix.Type != TypeString || !cppReadOnlyOperand(suffix) {
		return false
	}
	for _, p := range f.Parameters {
		if p.Name == s.Name && p.Ownership != OwnershipValue {
			return false
		}
	}
	if suffix.Op == "variable" {
		return true
	}
	var reads func(Expression) bool
	reads = func(e Expression) bool {
		if e.Op == "variable" && e.Name == s.Name {
			return true
		}
		for _, a := range e.Arguments {
			if reads(a) {
				return true
			}
		}
		return false
	}
	return !reads(suffix)
}
