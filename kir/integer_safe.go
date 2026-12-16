package kir

import "fmt"

func integerSafeMode(op string) int {
	switch op {
	case "integer-try-div":
		return 0
	case "integer-try-rem":
		return 1
	case "integer-try-neg":
		return 2
	case "integer-try-abs":
		return 3
	case "integer-saturating-neg":
		return 4
	case "integer-saturating-abs":
		return 5
	}
	return -1
}

func integerSafeResultType(t Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: t}})
}

func moduleUsesIntegerSafe(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || integerSafeMode(e.Op) >= 0 })
	}
	return found
}

func validateIntegerSafe(f Function, e Expression) error {
	mode := integerSafeMode(e.Op)
	arity := 1
	if mode == 0 || mode == 1 {
		arity = 2
	}
	if mode < 0 || len(e.Arguments) != arity || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("safe integer operation arity or metadata mismatch")
	}
	t := e.Arguments[0].Type
	if !isRuntimeInteger(t) && !integerParameterConstraint(typeParameterConstraint(f, t)) {
		return fmt.Errorf("safe integer operation requires a fixed-width integer or integer constraint")
	}
	if arity == 2 && e.Arguments[1].Type != t {
		return fmt.Errorf("safe integer operands must match exactly")
	}
	want := t
	if mode < 4 {
		want = integerSafeResultType(t)
	}
	if e.Type != want {
		return fmt.Errorf("safe integer result type mismatch")
	}
	return nil
}

func emitCPPIntegerSafe(e Expression, args []string) string {
	callee := fmt.Sprintf("kir_integer_safe<%s, %d>", cppType(e.Type), integerSafeMode(e.Op))
	return cppIntegerCall(e, args, callee)
}
