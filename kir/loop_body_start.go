package kir

import "fmt"

// Legacy KIR for-loop lowering evaluates its update and exit condition in the first
// two statements of a while(true) body. This marker lets source-level
// instrumentation charge only entered user-body iterations.
func validateLoopBodyStart(statement Statement) error {
	if statement.LoopBodyStart == 0 {
		return nil
	}
	if statement.Op != "while" || statement.LoopBodyStart != 2 || statement.Condition == nil ||
		statement.Condition.Op != "constant" || statement.Condition.Type != TypeBool || statement.Condition.Value != "true" ||
		len(statement.Body) != 3 || statement.Body[0].Op != "if" || statement.Body[1].Op != "if" || statement.Body[2].Op != "block" ||
		statement.Body[0].Condition == nil || statement.Body[0].Condition.Op != "variable" || statement.Body[0].Condition.Type != TypeBool ||
		len(statement.Body[0].Then) != 1 || statement.Body[0].Then[0].Op != "assign" ||
		statement.Body[0].Then[0].Name != statement.Body[0].Condition.Name || statement.Body[0].Then[0].Type != TypeBool ||
		statement.Body[0].Then[0].Value == nil || statement.Body[0].Then[0].Value.Op != "constant" ||
		statement.Body[0].Then[0].Value.Type != TypeBool || statement.Body[0].Then[0].Value.Value != "false" ||
		statement.Body[1].Condition == nil || statement.Body[1].Condition.Op != "unary" || statement.Body[1].Condition.Operator != "!" ||
		len(statement.Body[1].Then) != 1 || statement.Body[1].Then[0].Op != "break" || len(statement.Body[1].Else) != 0 {
		return fmt.Errorf("loopBodyStart requires the checked lowered-for control shape")
	}
	return nil
}
