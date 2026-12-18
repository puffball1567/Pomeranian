package kirbridge

import (
	"fmt"
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) statements(source []ast.Statement) ([]kir.Statement, error) {
	var result []kir.Statement
	for _, raw := range source {
		var s kir.Statement
		switch node := raw.(type) {
		case *ast.ValueSwitchStmt:
			var err error
			s, err = a.switchStatement(node)
			if err != nil {
				return nil, err
			}
		case *ast.ForRangeStmt:
			var err error
			if node.Kind == ast.CollectionRange {
				s, err = a.arrayRange(node)
			} else {
				s, err = a.integerRange(node)
			}
			if err != nil {
				return nil, err
			}
		case *ast.VariableDecl:
			if _, ok := node.Value.(*ast.ArrowExpr); ok && node.Constant {
				if err := a.localArrow(node); err != nil {
					return nil, err
				}
				continue
			}
			typ, err := a.valueType(node.ResolvedType)
			if err != nil {
				return nil, err
			}
			s = kir.Statement{Op: "declare", Name: fmt.Sprintf("v%d", a.next), Type: typ}
			a.next++
			if node.Value != nil {
				e, err := a.expressionExpected(node.Value, typ)
				if err != nil {
					return nil, err
				}
				s.Value = &e
			}
			b := binding{name: s.Name, typ: typ, readOnly: node.Constant}
			if node.Constant && s.Value != nil && s.Value.Op == "constant" {
				// A pure compile-time initializer can be substituted, but its
				// declared width must survive subsequent folding and conversions.
				e, err := typedConstant(node, constantValue(*s.Value), typ)
				if err != nil {
					return nil, err
				}
				b.constant = &e
				a.bindings[key(node.NameSpan)] = b
				continue
			}
			// Resolve the initializer before introducing this declaration.
			// Runtime const initializers still create a value slot exactly once;
			// substituting their expressions would repeat calls or later reads.
			a.bindings[key(node.NameSpan)] = b
			if !node.Used {
				// Kinmokusei allows unused locals. Preserve initialization and
				// mutation semantics, while explicitly marking the scalar value
				// used for Go and warning-clean C++ emission.
				value := kir.Expression{Op: "variable", Name: s.Name, Type: typ}
				result = append(result, s, kir.Statement{Op: "discard", Value: &value})
				continue
			}
		case *ast.ReturnStmt:
			if node.ResultKind != ast.NormalReturn || node.CrossesTry {
				return nil, unsupported(node, "requires an ordinary scalar value return")
			}
			if a.result == kir.TypeVoid {
				if node.Value != nil {
					return nil, unsupported(node, "void function cannot return a value")
				}
				result = append(result, kir.Statement{Op: "return"})
				continue
			}
			if node.Value == nil {
				return nil, unsupported(node, "non-void function requires a value return")
			}
			e, err := a.expressionExpected(node.Value, a.result)
			if err != nil {
				return nil, err
			}
			s = kir.Statement{Op: "return", Value: &e}
		case *ast.ExpressionStmt:
			e, err := a.expression(node.Value)
			if err != nil {
				return nil, err
			}
			if e.Op != "call" && e.Op != "indirect-call" {
				return nil, unsupported(node, "expression statement requires a direct function call")
			}
			s = kir.Statement{Op: "discard", Value: &e}
		case *ast.BlockStmt:
			body, err := a.statements(node.Statements)
			if err != nil {
				return nil, err
			}
			s = kir.Statement{Op: "block", Body: body}
		case *ast.WhileStmt:
			e, err := a.expressionExpected(node.Condition, kir.TypeBool)
			if err != nil {
				return nil, err
			}
			if node.Body == nil {
				return nil, unsupported(node, "while body is required")
			}
			body, err := a.statements(node.Body.Statements)
			if err != nil {
				return nil, err
			}
			s = kir.Statement{Op: "while", Condition: &e, Body: body}
		case *ast.ForStmt:
			var err error
			s, err = a.forStatement(node)
			if err != nil {
				return nil, err
			}
		case *ast.BranchStmt:
			if node.Label != "" {
				return nil, unsupported(node, "labeled loop jumps are not connected")
			}
			switch node.Kind {
			case ast.BreakBranch:
				s = kir.Statement{Op: "break"}
			case ast.ContinueBranch:
				s = kir.Statement{Op: "continue"}
			default:
				return nil, unsupported(node, "only unlabeled break and continue are connected")
			}
		case *ast.IfStmt:
			e, err := a.expressionExpected(node.Condition, kir.TypeBool)
			if err != nil {
				return nil, err
			}
			body, err := a.statements(node.Then.Statements)
			if err != nil {
				return nil, err
			}
			s = kir.Statement{Op: "if", Condition: &e, Then: body}
			if node.Else != nil {
				s.Else, err = a.statements([]ast.Statement{node.Else})
				if err != nil {
					return nil, err
				}
			}
		case *ast.AssignmentStmt:
			if member, ok := node.Target.(*ast.MemberExpr); ok {
				var err error
				s, err = a.recordWrite(member, node.Operator, node.Value)
				if err != nil {
					return nil, err
				}
				result = append(result, s)
				continue
			}
			if index, ok := node.Target.(*ast.IndexExpr); ok {
				var err error
				s, err = a.arrayAssignment(node, index)
				if err != nil {
					return nil, err
				}
				result = append(result, s)
				continue
			}
			b, err := a.assignmentBinding(node.Target)
			if err != nil {
				return nil, err
			}
			expected := b.typ
			if node.Operator == "<<=" || node.Operator == ">>=" {
				// A shift count is not converted to the target's type.
				expected = ""
			}
			e, err := a.expressionExpected(node.Value, expected)
			if err != nil {
				return nil, err
			}
			s, err = a.assignment(node.Target, node.Operator, e)
			if err != nil {
				return nil, err
			}
		case *ast.IncDecStmt:
			operator := map[string]string{"++": "+=", "--": "-="}[node.Operator]
			if operator == "" {
				return nil, unsupported(node, "unknown increment/decrement operator")
			}
			if member, ok := node.Target.(*ast.MemberExpr); ok {
				var err error
				s, err = a.recordWrite(member, operator, nil)
				if err != nil {
					return nil, err
				}
				result = append(result, s)
				continue
			}
			if index, ok := node.Target.(*ast.IndexExpr); ok {
				var err error
				s, err = a.arrayWrite(index, operator, nil)
				if err != nil {
					return nil, err
				}
				result = append(result, s)
				continue
			}
			var err error
			s, err = a.assignment(node.Target, operator, kir.Expression{Op: "constant", Type: kir.TypeConstInt, Value: "1"})
			if err != nil {
				return nil, err
			}
		default:
			return nil, unsupported(raw, fmt.Sprintf("statement %T is not connected", raw))
		}
		result = append(result, s)
	}
	return result, nil
}
