package kir

import "fmt"

func integerNumberTheoryMode(op string) int {
	switch op {
	case "integer-midpoint":
		return 0
	case "integer-try-gcd":
		return 1
	case "integer-try-lcm":
		return 2
	}
	return -1
}

func cppNumberTheorySupport(m Module) string {
	var midpoint, checked bool
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			midpoint = midpoint || e.Op == "integer-midpoint"
			checked = checked || integerNumberTheoryMode(e.Op) > 0
		})
	}
	var code string
	if midpoint {
		code = "#include <numeric>\n"
	}
	if checked {
		code += cppIntegerNumberTheoryPrelude
	}
	return code
}

func validateIntegerNumberTheory(f Function, e Expression) error {
	mode := integerNumberTheoryMode(e.Op)
	if mode < 0 || len(e.Arguments) != 2 || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("midpoint/GCD/LCM arity or metadata mismatch")
	}
	t := e.Arguments[0].Type
	if !satisfiesIntegerConstraint(f, t, "integer") || e.Arguments[1].Type != t {
		return fmt.Errorf("midpoint/GCD/LCM require matching integer operands and constraints")
	}
	want := t
	if mode != 0 {
		want = integerSafeResultType(t)
	}
	if e.Type != want {
		return fmt.Errorf("midpoint/GCD/LCM result type mismatch")
	}
	return nil
}

func emitCPPIntegerNumberTheory(e Expression, args []string) string {
	if e.Op == "integer-midpoint" {
		return cppIntegerCall(e, args, "std::midpoint")
	}
	callee := fmt.Sprintf("kir_integer_number_theory<%s, %d>", cppType(e.Type), integerNumberTheoryMode(e.Op))
	return cppIntegerCall(e, args, callee)
}
