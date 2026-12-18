package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// forStatement normalizes checked scalar for clauses to existing KIR control
// flow. Binding identities, not names, preserve initializer/body shadowing.
// No runtime flag, extra allocation, or fixture-specific iteration bound is
// introduced. General ownership-bearing loops still fail KIR's scalar-loop
// validation: moving a post into a body scope is not a cleanup/lifetime rule
// for future aggregate owners or captured iteration variables.
func (a *adapter) forStatement(node *ast.ForStmt) (kir.Statement, error) {
	if node.Body == nil {
		return kir.Statement{}, unsupported(node, "for body is required")
	}
	var init, post []kir.Statement
	var err error
	if node.Initializer != nil {
		switch node.Initializer.(type) {
		case *ast.VariableDecl, *ast.AssignmentStmt, *ast.IncDecStmt, *ast.ExpressionStmt:
		default:
			return kir.Statement{}, unsupported(node.Initializer, "for initializer requires a scalar binding, identifier update or direct call")
		}
		init, err = a.statements([]ast.Statement{node.Initializer})
		if err != nil {
			return kir.Statement{}, err
		}
	}
	condition := kir.Expression{Op: "constant", Type: kir.TypeConstBool, Value: "true"}
	if node.Condition != nil {
		condition, err = a.expressionExpected(node.Condition, kir.TypeBool)
		if err != nil {
			return kir.Statement{}, err
		}
	}
	// Resolve post before introducing body locals. The checker has already
	// resolved declarations, but this ordering also guards this adapter's map.
	if node.Post != nil {
		switch node.Post.(type) {
		case *ast.AssignmentStmt, *ast.IncDecStmt, *ast.ExpressionStmt:
		default:
			return kir.Statement{}, unsupported(node.Post, "for post requires an identifier update or direct call")
		}
		post, err = a.statements([]ast.Statement{node.Post})
		if err != nil {
			return kir.Statement{}, err
		}
	}
	body, err := a.statements(node.Body.Statements)
	if err != nil {
		return kir.Statement{}, err
	}
	body, fallsThrough := sequenceForPost(body, post)
	loopBody := []kir.Statement{{Op: "block", Body: body}}
	if fallsThrough {
		loopBody = append(loopBody, post...)
	}
	loop := kir.Statement{Op: "while", Condition: &condition, Body: loopBody}
	return kir.Statement{Op: "block", Body: append(init, loop)}, nil
}

// sequenceForPost inserts the post once on each continue edge of this loop,
// never on a nested loop's edges or break/return edges. The boolean describes
// fallthrough, not return: it matches KIR's conservative block termination
// rules and prevents appending an unreachable post after all-jump branches.
// Unreachable source statements are retained so normal validation rejects
// them; normalization must not silently turn invalid source into valid KIR.
func sequenceForPost(body, post []kir.Statement) ([]kir.Statement, bool) {
	result := make([]kir.Statement, 0, len(body))
	fallsThrough := true
	for _, original := range body {
		s := original
		continues := true
		switch s.Op {
		case "continue":
			if len(post) != 0 {
				steps := append([]kir.Statement(nil), post...)
				s = kir.Statement{Op: "block", Body: append(steps, s)}
			}
			continues = false
		case "return", "break":
			continues = false
		case "block":
			s.Body, continues = sequenceForPost(s.Body, post)
		case "if":
			var thenFalls, elseFalls bool
			s.Then, thenFalls = sequenceForPost(s.Then, post)
			s.Else, elseFalls = sequenceForPost(s.Else, post)
			continues = thenFalls || elseFalls
		case "switch":
			// Switch consumes break, but continue still belongs to this loop.
			// Copy case descriptors before rewriting to preserve the input tree.
			s.Cases = append([]kir.SwitchCase(nil), s.Cases...)
			for i := range s.Cases {
				s.Cases[i].Body, _ = sequenceForPost(s.Cases[i].Body, post)
			}
			continues = kir.StatementFallsThrough(s)
			// A nested while (including an already normalized for) owns its
			// own break/continue targets and keeps a possible exit path.
		}
		fallsThrough = fallsThrough && continues
		result = append(result, s)
	}
	return result, fallsThrough
}
