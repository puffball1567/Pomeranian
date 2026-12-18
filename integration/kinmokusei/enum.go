package kirbridge

import (
	"go/constant"
	"go/token"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

type enumValue struct {
	owner identity
	value kir.Expression
}

// The checked source keeps enum identity and rejects implicit nominal mixing.
// Closed-world value lowering uses the exact integer representation: no method
// tables, reflection, foreign type identity, or runtime membership checks exist
// in this path. Unlisted representable values remain valid, just as in Go.
func (a *adapter) collectEnums(program *ast.Program) error {
	a.enums = map[identity]*ast.EnumDecl{}
	a.enumMembers = map[identity]enumValue{}
	for _, raw := range program.Declarations {
		if enum, ok := raw.(*ast.EnumDecl); ok {
			a.enums[key(enum.NameSpan)] = enum
		}
	}
	for _, raw := range program.Declarations {
		enum, ok := raw.(*ast.EnumDecl)
		if !ok {
			continue
		}
		typ, err := a.valueType(enum.Underlying)
		if err != nil {
			return err
		}
		if integerWidths[typ] == 0 || len(enum.Members) == 0 {
			return unsupported(enum, "enum requires a fixed-width integer underlying type and checked members")
		}
		for _, member := range enum.Members {
			value, err := enumConstant(enum, member, typ)
			if err != nil {
				return err
			}
			a.enumMembers[key(member.NameSpan)] = enumValue{owner: key(enum.NameSpan), value: value}
		}
	}
	return nil
}

func enumConstant(node ast.Node, member ast.EnumMember, typ kir.Type) (kir.Expression, error) {
	value := constant.MakeFromLiteral(member.ResolvedValue, token.INT, 0)
	if value.Kind() != constant.Int {
		return kir.Expression{}, unsupported(node, "enum member lacks a checked integer value")
	}
	return typedConstant(node, value, typ)
}

// ResolvedValue supplies numbering but must not hide overflow in a typed
// intermediate initializer. Check expressions after global constants are
// registered/resolved, before entering any local or generic environment.
func (a *adapter) checkEnumInitializers(program *ast.Program) error {
	for _, raw := range program.Declarations {
		enum, ok := raw.(*ast.EnumDecl)
		if !ok {
			continue
		}
		for _, member := range enum.Members {
			if member.Value == nil {
				continue
			}
			want := a.enumMembers[key(member.NameSpan)].value
			got, err := a.expressionExpected(member.Value, want.Type)
			if err != nil {
				return err
			}
			if got.Op != "constant" || got.Value != want.Value {
				return unsupported(enum, "enum initializer does not match its checked constant value")
			}
		}
	}
	return nil
}

func (a *adapter) enumMember(node *ast.MemberExpr) (kir.Expression, error) {
	object, ok := node.Object.(*ast.IdentifierExpr)
	if !ok || !node.Static || !node.Constant || node.Go || node.GoField || node.VirtualDispatch || node.GenericMethod {
		return kir.Expression{}, unsupported(node, "enum member requires checked static declaration identities")
	}
	enum := a.enums[key(object.ResolvedDeclaration)]
	if enum == nil {
		return kir.Expression{}, unsupported(node, "unresolved enum declaration identity")
	}
	member, ok := a.enumMembers[key(node.ResolvedDeclaration)]
	if ok && member.owner == key(enum.NameSpan) {
		return member.value, nil
	}
	return kir.Expression{}, unsupported(node, "unresolved enum member identity")
}
