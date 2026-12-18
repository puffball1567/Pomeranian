package kirbridge

import (
	"fmt"
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
	"go/constant"
	"go/token"
	"strings"
)

func (a *adapter) expression(raw ast.Expression) (kir.Expression, error) {
	var e kir.Expression
	switch node := raw.(type) {
	case *ast.ArrowExpr:
		variable := &ast.VariableDecl{Name: "anonymous", NameSpan: node.Span, Span: node.Span, Constant: true, Value: node}
		if err := a.localArrow(variable); err != nil {
			return e, err
		}
		return functionReference(a.localFunctions[key(variable.NameSpan)]), nil
	case *ast.ObjectLiteralExpr:
		return a.recordLiteral(node)
	case *ast.MemberExpr:
		if _, ok := a.methods[key(node.ResolvedDeclaration)]; ok {
			return e, unsupported(node, "bound method values require receiver capture and are not connected; use a direct method call")
		}
		if node.Static && node.Constant {
			return a.enumMember(node)
		}
		return a.recordField(node)
	case *ast.ArrayLiteralExpr:
		return a.arrayLiteral(node)
	case *ast.IndexExpr:
		return a.arrayIndex(node)
	case *ast.IdentifierExpr:
		b, ok := a.bindings[key(node.ResolvedDeclaration)]
		if !ok {
			if a.globals[key(node.ResolvedDeclaration)] != nil {
				return a.globalConstant(key(node.ResolvedDeclaration))
			}
			if f, exists := a.lookupFunction(key(node.ResolvedDeclaration)); exists {
				return functionReference(f), nil
			}
			return e, unsupported(node, "unresolved value identity")
		}
		if b.constant != nil {
			return *b.constant, nil
		}
		return kir.Expression{Op: "variable", Name: b.name, Type: b.typ}, nil
	case *ast.LiteralExpr:
		if node.Kind == ast.BooleanLiteral {
			return kir.Expression{Op: "constant", Type: kir.TypeConstBool, Value: node.Text}, nil
		}
		if node.Kind != ast.IntegerLiteral {
			return e, unsupported(node, "only integer and boolean literals are connected")
		}
		v := constant.MakeFromLiteral(node.Text, token.INT, 0)
		if v.Kind() != constant.Int {
			return e, unsupported(node, "invalid integer literal")
		}
		return kir.Expression{Op: "constant", Type: kir.TypeConstInt, Value: v.ExactString()}, nil
	case *ast.UnaryExpr:
		v, err := a.expression(node.Operand)
		if err != nil {
			return e, err
		}
		ops := map[string]token.Token{"+": token.ADD, "-": token.SUB, "^": token.XOR, "!": token.NOT}
		op, ok := ops[node.Operator]
		if !ok {
			return e, unsupported(node, "unary operator is not connected")
		}
		if v.Op == "constant" {
			return foldUnary(node, v, op)
		}
		operator := node.Operator
		if operator == "^" {
			operator = "~"
		}
		return kir.Expression{Op: "unary", Type: v.Type, Operator: operator, Arguments: []kir.Expression{v}}, nil
	case *ast.BinaryExpr:
		if node.Operator == "===" || node.Operator == "!==" {
			// Accepted KIR values have no coercive equality. Preserve the
			// checked AST while normalizing the equivalent strict spelling.
			copy := *node
			copy.Operator = node.Operator[:2]
			node = &copy
		}
		if nilLiteral(node.Left) || nilLiteral(node.Right) {
			return a.functionNilComparison(node)
		}
		left, err := a.expression(node.Left)
		if err != nil {
			return e, err
		}
		right, err := a.expression(node.Right)
		if err != nil {
			return e, err
		}
		if left.Op == "constant" && right.Op == "constant" {
			return foldBinary(node, left, right)
		}
		typ := left.Type
		if typ == kir.TypeConstInt || typ == kir.TypeConstBool {
			typ = right.Type
		}
		if strings.Contains(" == != < <= > >= && || ", " "+node.Operator+" ") {
			typ = kir.TypeBool
		}
		if node.Operator == "<<" || node.Operator == ">>" {
			typ = left.Type
			// Preserve an untyped runtime expression only inside this adapter;
			// contextualization must resolve it before KIR validation/emission.
		}
		return kir.Expression{Op: "binary", Type: typ, Operator: node.Operator, Arguments: []kir.Expression{left, right}}, nil
	case *ast.CallExpr:
		if member, ok := node.Callee.(*ast.MemberExpr); ok {
			if fn, ok := a.methods[key(member.ResolvedDeclaration)]; ok {
				return a.methodCall(node, member, fn)
			}
		}
		if node.Builtin == ast.MinCall || node.Builtin == ast.MaxCall {
			return a.minMaxCall(node)
		}
		if node.Builtin == ast.LenCall || node.Builtin == ast.CapCall {
			return a.arrayLength(node)
		}
		if id, ok := node.Callee.(*ast.IdentifierExpr); ok && !node.Conversion {
			if f, exists := a.generics[key(id.ResolvedDeclaration)]; exists {
				return a.genericCall(node, f)
			}
		}
		if node.Expanded || !node.Conversion && (len(node.TypeArguments) != 0 || len(node.ResolvedTypeArguments) != 0) || node.Builtin != ast.NotBuiltinCall {
			return e, unsupported(node, "expanded, builtin or unresolved generic calls are not connected")
		}
		if node.Conversion {
			if len(node.Arguments) != 1 {
				return e, unsupported(node, "conversion metadata is incomplete")
			}
			ref := node.ConversionType
			if ref == nil {
				// The frontend marks ordinary builtin conversions with Conversion
				// alone; ConversionType is reserved for expanded/complex types.
				id, ok := node.Callee.(*ast.IdentifierExpr)
				if !ok {
					return e, unsupported(node, "conversion lacks builtin type identity")
				}
				ref = &ast.TypeRef{Name: id.Name, Span: id.Span}
				if id.ResolvedDeclaration.Path != "" {
					ref.NativeNamed = true
					ref.ResolvedDeclaration = id.ResolvedDeclaration
				}
			}
			typ, err := a.valueType(*ref)
			if err != nil {
				return e, err
			}
			v, err := a.expressionExpected(node.Arguments[0], typ)
			if err != nil {
				return e, err
			}
			if v.Op == "constant" {
				return typedConstant(node, constantValue(v), typ)
			}
			if v.Type == typ {
				// A checked transparent alias conversion is a value identity,
				// including record/array/function values; evaluate its operand once.
				return v, nil
			}
			return kir.Expression{Op: "convert", Type: typ, Target: string(typ), Arguments: []kir.Expression{v}}, nil
		}
		id, ok := node.Callee.(*ast.IdentifierExpr)
		if !ok {
			return a.valueCall(node)
		}
		if _, bound := a.bindings[key(id.ResolvedDeclaration)]; bound {
			return a.valueCall(node)
		}
		callee, ok := a.lookupFunction(key(id.ResolvedDeclaration))
		if !ok {
			return e, unsupported(node, "unresolved function identity")
		}
		e = kir.Expression{Op: "call", Type: callee.Result, Target: callee.Symbol}
		if len(node.Arguments) != len(callee.Parameters) {
			return e, unsupported(node, "call argument metadata is incomplete")
		}
		for i, argument := range node.Arguments {
			v, err := a.expressionExpected(argument, callee.Parameters[i].Type)
			if err != nil {
				return e, err
			}
			e.Arguments = append(e.Arguments, v)
		}
		return e, nil
	default:
		return e, unsupported(raw, fmt.Sprintf("expression %T is not connected", raw))
	}
}
