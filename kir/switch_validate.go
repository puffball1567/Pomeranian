package kir

import (
	"fmt"
	"math/big"
)

func validateSwitch(f Function, s Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic, inLoop bool) (bool, error) {
	if s.Name != "" || s.Type != "" || s.Condition != nil || len(s.Then) != 0 || len(s.Else) != 0 || len(s.Body) != 0 || s.Value == nil || (s.Value.Type != TypeBool && !isRuntimeInteger(s.Value.Type) && s.Value.Type != TypeString && !isNativeEnum(s.Value.Type)) {
		return false, fmt.Errorf("switch requires a concrete scalar, native enum or string subject and case scopes")
	}
	if err := validateExpression(f, *s.Value, scope, functions, intrinsics); err != nil {
		return false, err
	}
	if err := validateControlValues(f, s, borrowedControlValueType, "switch"); err != nil {
		return false, err
	}
	defaults := 0
	constants := map[string]bool{}
	for i, c := range s.Cases {
		if c.Default {
			defaults++
		}
		if defaults > 1 || c.Default && len(c.Values) != 0 || !c.Default && len(c.Values) == 0 {
			return false, fmt.Errorf("switch requires nonempty cases and at most one valueless default")
		}
		for _, value := range c.Values {
			if err := validateSwitchValue(f, value, s.Value.Type, scope, functions, intrinsics, constants); err != nil {
				return false, err
			}
		}
		stops, err := validateStatements(f, c.Body, copyScope(scope), functions, intrinsics, false, inLoop, true)
		if err != nil {
			return false, err
		}
		if c.Fallthrough && (i == len(s.Cases)-1 || stops) {
			return false, fmt.Errorf("fallthrough requires a reachable next case")
		}
	}
	return !StatementFallsThrough(s), nil
}

func validateSwitchValue(f Function, value Expression, subject Type, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic, constants map[string]bool) error {
	if err := validateExpression(f, value, scope, functions, intrinsics); err != nil {
		return err
	}
	if !assignable(subject, value.Type) {
		return fmt.Errorf("switch case %s does not match %s", value.Type, subject)
	}
	if value.Op != "constant" && value.Op != "string-literal" {
		return nil
	}
	key := value.Value
	if subject != TypeBool && subject != TypeString {
		if err := validateIntegerConstant(subject, value.Value); err != nil {
			return err
		}
		number, ok := new(big.Int).SetString(value.Value, 0)
		if !ok {
			return fmt.Errorf("invalid switch integer constant")
		}
		key = number.String()
	}
	if constants[key] {
		return fmt.Errorf("duplicate switch constant %s", key)
	}
	constants[key] = true
	return nil
}
