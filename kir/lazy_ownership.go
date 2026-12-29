package kir

// Lazy operators sequence their guard before one selected value path. They
// return values, owner transfers or lexically checked reference selections.
func lazyOwnershipExpression(e Expression) bool {
	return e.Op == "select" && len(e.Arguments) == 3 ||
		e.Op == "binary" && len(e.Arguments) == 2 && (e.Operator == "&&" || e.Operator == "||")
}

func conditionalHasBox(e Expression) bool {
	if ownerSelectionType(e.Type) {
		return true
	}
	for _, a := range e.Arguments {
		if conditionalHasBox(a) {
			return true
		}
	}
	return false
}

// Preserve copy-value/type-argument restrictions while allowing checked owner
// arguments. Ordinary call/type validation and ownership flow check the complete
// tree; admission here grants no borrow or consume exemption.
func conditionalBoxArgument(e Expression) bool {
	// Reading a scalar member of a named native struct leaves the aggregate
	// in place. The selected branch can use that scalar by value.
	if e.Op == "native-struct-read" && isRuntimeType(e.Type) && plainNativeMemberPath(e) {
		return true
	}
	if checkedSequenceArgument(e, false, true) {
		return true
	}
	shallow := e
	shallow.Arguments = nil
	if !checkedSequenceArgument(shallow, false, true) {
		return false
	}
	for i, a := range e.Arguments {
		if conditionalOwnerArgument(e, i, a) {
			continue
		}
		if !conditionalBoxArgument(a) {
			return false
		}
	}
	return true
}

func validateLazyOwnershipExpression(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	if err := validateOwnershipExpression(e.Arguments[0], flow, functions); err != nil {
		return err
	}
	left, right := copyOwnershipFlow(*flow), copyOwnershipFlow(*flow)
	validateBranch := validateOwnershipExpression
	if e.Op == "select" && ownerSelectionType(e.Type) {
		validateBranch = validateSelectedOwner
	}
	if err := validateBranch(e.Arguments[1], &left, functions); err != nil {
		return err
	}
	if e.Op == "select" {
		if err := validateBranch(e.Arguments[2], &right, functions); err != nil {
			return err
		}
	}
	// For a logical operator, right represents skipping its RHS. Even when
	// only one branch consumes, later code cannot assume the owner remains.
	for name := range flow.types {
		flow.moved[name] = left.moved[name] || right.moved[name]
	}
	return nil
}
