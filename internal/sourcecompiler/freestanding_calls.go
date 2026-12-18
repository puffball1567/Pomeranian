package sourcecompiler

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"sort"
)

// This bounds direct source-function nesting, not native stack bytes or the
// number of calls performed by loops.
func validateFreestandingCallDepth(module kir.Module, limit uint64) error {
	graph := make(map[string][]string, len(module.Functions))
	names := make(map[string]string, len(module.Functions))
	for _, function := range module.Functions {
		names[function.Symbol] = function.Name
		callees := map[string]bool{}
		collectFreestandingCalls(function.Body, callees)
		for name := range callees {
			graph[function.Symbol] = append(graph[function.Symbol], name)
		}
		sort.Strings(graph[function.Symbol])
	}
	state := make(map[string]uint8, len(graph))
	depths := make(map[string]uint64, len(graph))
	var depth func(string) (uint64, error)
	depth = func(name string) (uint64, error) {
		switch state[name] {
		case 1:
			return 0, fmt.Errorf("freestanding source call graph is recursive at %s", names[name])
		case 2:
			return depths[name], nil
		}
		state[name] = 1
		longest := uint64(1)
		for _, callee := range graph[name] {
			child, err := depth(callee)
			if err != nil {
				return 0, err
			}
			if child+1 > longest {
				longest = child + 1
			}
		}
		state[name] = 2
		depths[name] = longest
		return longest, nil
	}
	for _, function := range module.Functions {
		count, err := depth(function.Symbol)
		if err != nil {
			return err
		}
		if count > limit {
			return fmt.Errorf("freestanding function %s has source call depth %d, exceeding configured maximum %d", function.Name, count, limit)
		}
	}
	return nil
}

func collectFreestandingCalls(statements []kir.Statement, callees map[string]bool) {
	for _, statement := range statements {
		for _, expression := range []*kir.Expression{statement.Value, statement.Condition, statement.Index} {
			if expression != nil {
				collectFreestandingExpressionCalls(*expression, callees)
			}
		}
		for _, expression := range statement.Indices {
			collectFreestandingExpressionCalls(expression, callees)
		}
		for _, step := range statement.Path {
			if step.Index != nil {
				collectFreestandingExpressionCalls(*step.Index, callees)
			}
		}
		collectFreestandingCalls(statement.Then, callees)
		collectFreestandingCalls(statement.Else, callees)
		collectFreestandingCalls(statement.Body, callees)
		collectFreestandingCalls(statement.Post, callees)
		for _, entry := range statement.Cases {
			for _, expression := range entry.Values {
				collectFreestandingExpressionCalls(expression, callees)
			}
			collectFreestandingCalls(entry.Body, callees)
		}
	}
}

func collectFreestandingExpressionCalls(expression kir.Expression, callees map[string]bool) {
	if expression.Op == "call" {
		callees[expression.Target] = true
	}
	for _, argument := range expression.Arguments {
		collectFreestandingExpressionCalls(argument, callees)
	}
}
