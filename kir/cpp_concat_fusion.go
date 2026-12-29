package kir

// Builtin scalars and fixed string values have ordinary value copies. A nested
// concat of these elements can share the outer operation's operand staging
// and result storage. The staging proof runs over the expanded operands.
func fuseCPPConcat(expression Expression) Expression {
	var element Type
	switch expression.Op {
	case "string-concat":
		element = TypeString
	case "array-concat":
		_, element, _ = ArrayInfo(expression.Type)
	case "dynamic-concat":
		element, _ = DynamicArrayInfo(expression.Type)
	default:
		return expression
	}
	if !isRuntimeType(element) && !fixedStringValue(element) {
		return expression
	}

	remaining := 64 - len(expression.Arguments)
	canExpand := func(operand Expression) bool {
		return (operand.Op == expression.Op || expression.Op == "dynamic-concat" && operand.Op == "array-concat") &&
			len(operand.Arguments)-1 <= remaining
	}
	var operands []Expression
	var addOperand func(Expression)
	addOperand = func(operand Expression) {
		if canExpand(operand) {
			remaining -= len(operand.Arguments) - 1
			for _, part := range operand.Arguments {
				addOperand(part)
			}
		} else {
			operands = append(operands, operand)
		}
	}
	for index, operand := range expression.Arguments {
		if operands == nil {
			if !canExpand(operand) {
				continue
			}
			operands = append(make([]Expression, 0, len(expression.Arguments)), expression.Arguments[:index]...)
		}
		addOperand(operand)
	}
	if operands != nil {
		expression.Arguments = operands
	}
	return expression
}
