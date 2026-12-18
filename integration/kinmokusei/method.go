package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// A direct value-receiver call becomes a private helper with an explicit first
// value argument. Dispatch uses the frontend's method declaration identity,
// never the erased scalar representation or the spelling of the method name.
func (a *adapter) registerMethods(program *ast.Program) error {
	a.methods = map[identity]kir.Function{}
	for _, raw := range program.Declarations {
		method, ok := raw.(*ast.MethodDecl)
		if !ok {
			continue
		}
		if !method.External || method.PointerReceiver || method.Static || method.Virtual || method.Override || method.Final || len(method.TypeParameters) != 0 || method.ReceiverType.Pointee != nil {
			return unsupported(method, "only external nongeneric scalar value-receiver methods are connected")
		}
		id := key(method.ReceiverType.ResolvedDeclaration)
		decl := a.aliases[id]
		if a.enums[id] == nil && (decl == nil || decl.Alias) {
			return unsupported(method, "method receiver requires a checked enum or distinct scalar declaration")
		}
		receiver, err := a.valueType(method.ReceiverType)
		if err != nil {
			return err
		}
		if integerWidths[receiver] == 0 && receiver != kir.TypeBool {
			return unsupported(method, "method receiver requires a fixed-width integer or boolean representation")
		}
		name := fmt.Sprintf("kir_method_%d", len(a.work))
		for suffix := 0; ; suffix++ {
			collision := false
			for _, fn := range a.module.Functions {
				collision = collision || fn.Name == name
			}
			if !collision {
				break
			}
			name = fmt.Sprintf("kir_method_%d_%d", len(a.work), suffix)
		}
		parameters := []ast.Parameter{{Name: method.ReceiverName, Type: method.ReceiverType, Span: method.ReceiverNameSpan}}
		parameters = append(parameters, method.Parameters...)
		f := &ast.FunctionDecl{Name: name, NameSpan: method.NameSpan, Parameters: parameters, ReturnType: method.ReturnType, Body: method.Body, Span: method.Span}
		fn, err := a.functionSignature(f, name)
		if err != nil {
			return err
		}
		a.methods[key(method.NameSpan)] = fn
		a.work = append(a.work, functionWork{declaration: f, locals: map[identity]kir.Function{}})
		a.module.Functions = append(a.module.Functions, fn)
	}
	return nil
}

func (a *adapter) methodCall(node *ast.CallExpr, member *ast.MemberExpr, fn kir.Function) (kir.Expression, error) {
	if node.Conversion || node.Expanded || node.Builtin != ast.NotBuiltinCall || len(node.TypeArguments) != 0 || len(node.ResolvedTypeArguments) != 0 || member.Static || member.Go || member.GoField || member.GoFieldViaPointer || member.VirtualDispatch || member.GenericMethod || member.Super || len(fn.Parameters) != len(node.Arguments)+1 {
		return kir.Expression{}, unsupported(node, "method call requires a resolved ordinary value receiver and fixed-arity arguments")
	}
	args := []ast.Expression{member.Object}
	args = append(args, node.Arguments...)
	e := kir.Expression{Op: "call", Type: fn.Result, Target: fn.Symbol}
	for i, raw := range args {
		value, err := a.expressionExpected(raw, fn.Parameters[i].Type)
		if err != nil {
			return kir.Expression{}, err
		}
		e.Arguments = append(e.Arguments, value)
	}
	return e, nil
}
