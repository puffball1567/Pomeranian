package compiler

import (
	"fmt"

	kinir "github.com/puffball1567/pomeranian/kir"
)

// lowerKIR is the first frontend adapter into Kinmokusei's product-neutral
// IR. The current adapter starts from the already checked freestanding model;
// a Kinmokusei frontend can construct the same public kir.Module directly.
func lowerKIR(source FreestandingIRModule) (kinir.Module, error) {
	module := kinir.Module{Version: kinir.Version, Name: source.Package, Entry: source.EntrySymbol}
	for _, sourceFunction := range source.Functions {
		if len(sourceFunction.Results) != 1 {
			return kinir.Module{}, fmt.Errorf("lower KIR function %s requires one result", sourceFunction.GoName)
		}
		resultType, err := kirType(sourceFunction.Results[0].Type)
		if err != nil {
			return kinir.Module{}, fmt.Errorf("lower KIR function %s result: %w", sourceFunction.GoName, err)
		}
		function := kinir.Function{
			Name: sourceFunction.GoName, Symbol: sourceFunction.Symbol,
			Result: resultType, ExportC: sourceFunction.Symbol == source.EntrySymbol,
		}
		for _, sourceParameter := range sourceFunction.Parameters {
			typ, err := kirType(sourceParameter.Type)
			if err != nil {
				return kinir.Module{}, fmt.Errorf("lower KIR function %s parameter %s: %w", sourceFunction.GoName, sourceParameter.Name, err)
			}
			function.Parameters = append(function.Parameters, kinir.Value{Name: sourceParameter.Name, Type: typ})
		}
		if sourceFunction.ReturnExpression != nil {
			expression, err := lowerKIRExpression(*sourceFunction.ReturnExpression)
			if err != nil {
				return kinir.Module{}, fmt.Errorf("lower KIR function %s: %w", sourceFunction.GoName, err)
			}
			function.Body = []kinir.Statement{{Op: "return", Value: &expression}}
		} else {
			function.Body, err = lowerKIRStatements(sourceFunction.Body)
			if err != nil {
				return kinir.Module{}, fmt.Errorf("lower KIR function %s: %w", sourceFunction.GoName, err)
			}
		}
		module.Functions = append(module.Functions, function)
	}
	if err := kinir.Validate(module); err != nil {
		return kinir.Module{}, fmt.Errorf("validate lowered KIR: %w", err)
	}
	return module, nil
}

func lowerKIRStatements(source []FreestandingIRStatement) ([]kinir.Statement, error) {
	result := make([]kinir.Statement, 0, len(source))
	for _, statement := range source {
		lowered := kinir.Statement{Op: statement.Code, Name: statement.Name}
		var err error
		if statement.Type != "" {
			lowered.Type, err = kirType(statement.Type)
			if err != nil {
				return nil, err
			}
		}
		if statement.Expression != nil {
			expression, expressionErr := lowerKIRExpression(*statement.Expression)
			if expressionErr != nil {
				return nil, expressionErr
			}
			lowered.Value = &expression
		}
		if statement.Condition != nil {
			condition, conditionErr := lowerKIRExpression(*statement.Condition)
			if conditionErr != nil {
				return nil, conditionErr
			}
			lowered.Condition = &condition
		}
		lowered.Then, err = lowerKIRStatements(statement.Then)
		if err != nil {
			return nil, err
		}
		lowered.Else, err = lowerKIRStatements(statement.Else)
		if err != nil {
			return nil, err
		}
		lowered.Body, err = lowerKIRStatements(statement.Body)
		if err != nil {
			return nil, err
		}
		result = append(result, lowered)
	}
	return result, nil
}

func lowerKIRExpression(source FreestandingIRExpression) (kinir.Expression, error) {
	typ, err := kirType(source.Type)
	if err != nil {
		return kinir.Expression{}, err
	}
	lowered := kinir.Expression{
		Op: source.Code, Type: typ, Name: source.Name, Value: source.Value,
		Operator: source.Operator, Target: source.Target,
	}
	if source.Code == "unary" && source.Operator == "^" {
		lowered.Operator = "~"
	}
	if source.Code == "binary" {
		switch source.Operator {
		case "<<", ">>", "/", "%":
			lowered.GoFixedWidth = true
		}
	}
	if source.Code == "convert" {
		target, err := kirType(source.Target)
		if err != nil {
			return kinir.Expression{}, err
		}
		lowered.Target = string(target)
	}
	for _, argument := range source.Arguments {
		value, err := lowerKIRExpression(argument)
		if err != nil {
			return kinir.Expression{}, err
		}
		lowered.Arguments = append(lowered.Arguments, value)
	}
	return lowered, nil
}

func kirType(source string) (kinir.Type, error) {
	underlying := directCUnderlyingTypeID(source)
	switch underlying {
	case "bool":
		return kinir.TypeBool, nil
	case "i8":
		return kinir.TypeI8, nil
	case "i16":
		return kinir.TypeI16, nil
	case "i32":
		return kinir.TypeI32, nil
	case "i64":
		return kinir.TypeI64, nil
	case "u8":
		return kinir.TypeU8, nil
	case "u16":
		return kinir.TypeU16, nil
	case "u32":
		return kinir.TypeU32, nil
	case "u64":
		return kinir.TypeU64, nil
	case "const-bool":
		return kinir.TypeConstBool, nil
	case "const-int":
		return kinir.TypeConstInt, nil
	default:
		return "", fmt.Errorf("type %s is outside the KIR scalar profile", source)
	}
}
