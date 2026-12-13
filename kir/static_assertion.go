package kir

import "fmt"

func staticAssertionOperand(e Expression) bool {
	switch e.Op {
	case "constant", "enum-member", "layout-size", "layout-align", "layout-offset", "atomic-always-lock-free", "atomic-required-alignment":
		return true
	case "unary", "convert", "enum-value":
	case "binary":
		if e.Operator == "/" || e.Operator == "%" || e.Operator == "<<" || e.Operator == ">>" {
			return false
		}
	default:
		return false
	}
	for _, a := range e.Arguments {
		if !staticAssertionOperand(a) {
			return false
		}
	}
	return true
}

func validateStaticAssertion(e Expression) error {
	if e.Type != TypeBool || len(e.Arguments) != 1 || e.Arguments[0].Type != TypeBool || !staticAssertionOperand(e.Arguments[0]) {
		return fmt.Errorf("static assertion requires a boolean constant/layout expression")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("static assertion carries unrelated metadata")
	}
	return nil
}

func emitCPPStaticAssertion(condition string) string {
	return `([]() constexpr noexcept -> bool { static_assert(` + condition + `, "KIR static assertion failed"); return true; }())`
}
