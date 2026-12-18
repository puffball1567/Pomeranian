package kirbridge

import (
	"fmt"
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
	"go/constant"
	"go/token"
	"strings"
)

func constantValue(e kir.Expression) constant.Value {
	if e.Type == kir.TypeConstBool || e.Type == kir.TypeBool {
		return constant.MakeBool(e.Value == "true")
	}
	return constant.MakeFromLiteral(e.Value, token.INT, 0)
}
func constantExpression(v constant.Value) kir.Expression {
	typ := kir.TypeConstInt
	if v.Kind() == constant.Bool {
		typ = kir.TypeConstBool
	}
	return kir.Expression{Op: "constant", Type: typ, Value: v.ExactString()}
}
func foldUnary(node ast.Node, e kir.Expression, op token.Token) (kir.Expression, error) {
	var precision uint
	if op == token.XOR && strings.HasPrefix(string(e.Type), "u") {
		precision = integerWidths[e.Type]
	}
	return typedConstant(node, constant.UnaryOp(op, constantValue(e), precision), e.Type)
}

var integerWidths = map[kir.Type]uint{kir.TypeI8: 8, kir.TypeI16: 16, kir.TypeI32: 32, kir.TypeI64: 64, kir.TypeU8: 8, kir.TypeU16: 16, kir.TypeU32: 32, kir.TypeU64: 64}

// Constant arithmetic is exact, unlike runtime integer arithmetic. Reject
// intermediate overflow before it can be hidden by a later operation. Untyped
// intermediates may be wide; KIR validation bounds any value that reaches IR.
func typedConstant(node ast.Node, value constant.Value, typ kir.Type) (kir.Expression, error) {
	if typ == kir.TypeBool || typ == kir.TypeConstBool {
		if value.Kind() != constant.Bool {
			return kir.Expression{}, unsupported(node, "constant is not boolean")
		}
	} else {
		if value.Kind() != constant.Int {
			return kir.Expression{}, unsupported(node, "constant is not an integer")
		}
		if typ != kir.TypeConstInt {
			bits, ok := integerWidths[typ]
			if !ok {
				return kir.Expression{}, unsupported(node, "unsupported constant type")
			}
			minimum := constant.MakeInt64(0)
			if strings.HasPrefix(string(typ), "i") {
				bits--
				minimum = constant.UnaryOp(token.SUB, constant.Shift(constant.MakeInt64(1), token.SHL, bits), 0)
			}
			maximum := constant.BinaryOp(constant.Shift(constant.MakeInt64(1), token.SHL, bits), token.SUB, constant.MakeInt64(1))
			if constant.Compare(value, token.LSS, minimum) || constant.Compare(value, token.GTR, maximum) {
				return kir.Expression{}, unsupported(node, fmt.Sprintf("constant %s is outside %s", value.ExactString(), typ))
			}
		}
	}
	return kir.Expression{Op: "constant", Type: typ, Value: value.ExactString()}, nil
}
func foldBinary(node *ast.BinaryExpr, left, right kir.Expression) (kir.Expression, error) {
	x, y := constantValue(left), constantValue(right)
	ops := map[string]token.Token{"+": token.ADD, "-": token.SUB, "*": token.MUL, "/": token.QUO_ASSIGN, "%": token.REM, "&": token.AND, "|": token.OR, "^": token.XOR, "&^": token.AND_NOT, "&&": token.LAND, "||": token.LOR, "==": token.EQL, "!=": token.NEQ, "<": token.LSS, "<=": token.LEQ, ">": token.GTR, ">=": token.GEQ, "<<": token.SHL, ">>": token.SHR}
	op, ok := ops[node.Operator]
	if !ok {
		return kir.Expression{}, unsupported(node, "constant operator is not connected")
	}
	typ := left.Type
	if typ == kir.TypeConstInt || typ == kir.TypeConstBool {
		typ = right.Type
	}
	if op == token.SHL || op == token.SHR {
		n, ok := constant.Uint64Val(y)
		if !ok || n > 4096 {
			return kir.Expression{}, unsupported(node, "constant shift exceeds bridge normalization limit 4096")
		}
		return typedConstant(node, constant.Shift(x, op, uint(n)), left.Type)
	}
	if (op == token.QUO_ASSIGN || op == token.REM) && constant.Sign(y) == 0 {
		return kir.Expression{}, unsupported(node, "constant integer divisor cannot be zero")
	}
	if _, err := typedConstant(node, x, typ); err != nil {
		return kir.Expression{}, err
	}
	if _, err := typedConstant(node, y, typ); err != nil {
		return kir.Expression{}, err
	}
	if op >= token.EQL && op <= token.GEQ && op != token.ASSIGN && op != token.NOT {
		return constantExpression(constant.MakeBool(constant.Compare(x, op, y))), nil
	}
	return typedConstant(node, constant.BinaryOp(x, op, y), typ)
}
