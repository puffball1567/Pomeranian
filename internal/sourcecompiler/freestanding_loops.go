package sourcecompiler

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
)

// The injected counter is a source-level execution guard. It is deliberately
// not described as a WCET or native stack bound.
func instrumentFreestandingLoops(module kir.Module, limit uint64) kir.Module {
	module.Functions = append([]kir.Function(nil), module.Functions...)
	for index := range module.Functions {
		function := &module.Functions[index]
		used := map[string]bool{}
		for _, parameter := range function.Parameters {
			used[parameter.Name] = true
		}
		collectFreestandingBindingNames(function.Body, used)
		ordinal := uint64(0)
		function.Body = instrumentFreestandingLoopStatements(function.Body, limit, used, &ordinal)
	}
	return module
}

func collectFreestandingBindingNames(statements []kir.Statement, used map[string]bool) {
	for _, statement := range statements {
		if statement.Name != "" {
			used[statement.Name] = true
		}
		collectFreestandingBindingNames(statement.Then, used)
		collectFreestandingBindingNames(statement.Else, used)
		collectFreestandingBindingNames(statement.Body, used)
		collectFreestandingBindingNames(statement.Post, used)
		for _, entry := range statement.Cases {
			collectFreestandingBindingNames(entry.Body, used)
		}
	}
}

func instrumentFreestandingLoopStatements(statements []kir.Statement, limit uint64, used map[string]bool, ordinal *uint64) []kir.Statement {
	result := make([]kir.Statement, 0, len(statements))
	for _, statement := range statements {
		statement.Then = instrumentFreestandingLoopStatements(statement.Then, limit, used, ordinal)
		statement.Else = instrumentFreestandingLoopStatements(statement.Else, limit, used, ordinal)
		statement.Body = instrumentFreestandingLoopStatements(statement.Body, limit, used, ordinal)
		if len(statement.Cases) != 0 {
			statement.Cases = append([]kir.SwitchCase(nil), statement.Cases...)
			for index := range statement.Cases {
				statement.Cases[index].Body = instrumentFreestandingLoopStatements(statement.Cases[index].Body, limit, used, ordinal)
			}
		}
		if statement.Op != "while" && statement.Op != "for" {
			result = append(result, statement)
			continue
		}
		name := ""
		for name == "" || used[name] {
			name = fmt.Sprintf("__kir_loop_budget_%d", *ordinal)
			*ordinal++
		}
		used[name] = true
		constant := func(value uint64) kir.Expression {
			return kir.Expression{Op: "constant", Type: kir.TypeU64, Value: strconv.FormatUint(value, 10)}
		}
		counter := func() kir.Expression {
			return kir.Expression{Op: "variable", Type: kir.TypeU64, Name: name}
		}
		maximum := constant(limit)
		one := constant(1)
		condition := kir.Expression{Op: "binary", Type: kir.TypeBool, Operator: ">=", Arguments: []kir.Expression{counter(), maximum}}
		increment := kir.Expression{Op: "binary", Type: kir.TypeU64, Operator: "+", Arguments: []kir.Expression{counter(), one}}
		guard := kir.Statement{Op: "if", Condition: &condition, Then: []kir.Statement{{Op: "trap"}}}
		bodyStart := int(statement.LoopBodyStart)
		// A legacy lowered for enters its synthetic while once more to perform the
		// final update and false exit-condition check. Charge only the source
		// body: placing this guard before that control prefix would reject a
		// loop that completed exactly limit iterations, including continue.
		prefix := append([]kir.Statement(nil), statement.Body[:bodyStart]...)
		prefix = append(prefix, guard, kir.Statement{Op: "assign", Name: name, Type: kir.TypeU64, Value: &increment})
		statement.Body = append(prefix, statement.Body[bodyStart:]...)
		statement.LoopBodyStart = 0
		zero := constant(0)
		result = append(result, kir.Statement{Op: "declare", Name: name, Type: kir.TypeU64, Value: &zero}, statement)
	}
	return result
}
