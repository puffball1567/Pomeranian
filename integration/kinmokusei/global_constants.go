package kirbridge

import (
	"fmt"
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

const maxGlobalConstantDepth = 128

func (a *adapter) collectGlobalConstants(program *ast.Program) {
	a.globals = map[identity]*ast.VariableDecl{}
	a.globalValues = map[identity]kir.Expression{}
	a.globalActive = map[identity]bool{}
	for _, raw := range program.Declarations {
		variable, ok := raw.(*ast.VariableDecl)
		if !ok {
			continue
		}
		if _, arrow := variable.Value.(*ast.ArrowExpr); arrow && variable.Constant {
			continue
		}
		a.globals[key(variable.NameSpan)] = variable
	}
}

// Resolve by checked declaration identity, not spelling or source-file order.
// All globals are checked eagerly before bodies: unused runtime initializers
// must not disappear, and local/generic environments must not affect constants.
func (a *adapter) globalConstant(id identity) (kir.Expression, error) {
	if value, ok := a.globalValues[id]; ok {
		return value, nil
	}
	decl := a.globals[id]
	if decl == nil {
		return kir.Expression{}, fmt.Errorf("unresolved global constant declaration identity")
	}
	if !decl.Constant || decl.Value == nil {
		return kir.Expression{}, unsupported(decl, "top-level scalar functions, const arrows and compile-time scalar constants are connected; mutable globals are not")
	}
	if a.globalActive[id] {
		return kir.Expression{}, unsupported(decl, "cyclic global constant dependency")
	}
	if len(a.globalActive) >= maxGlobalConstantDepth {
		return kir.Expression{}, unsupported(decl, "global constant dependency depth exceeds 128")
	}
	a.globalActive[id] = true
	defer delete(a.globalActive, id)
	typ, err := a.valueType(decl.ResolvedType)
	if err != nil {
		return kir.Expression{}, err
	}
	if integerWidths[typ] == 0 && typ != kir.TypeBool {
		return kir.Expression{}, unsupported(decl, "global constants require fixed-width integer or boolean values")
	}
	value, err := a.expressionExpected(decl.Value, typ)
	if err != nil {
		return kir.Expression{}, err
	}
	if value.Op != "constant" {
		return kir.Expression{}, unsupported(decl, "global const initializer must be compile-time; runtime initialization is not connected")
	}
	value, err = typedConstant(decl, constantValue(value), typ)
	if err != nil {
		return kir.Expression{}, err
	}
	a.globalValues[id] = value
	return value, nil
}
