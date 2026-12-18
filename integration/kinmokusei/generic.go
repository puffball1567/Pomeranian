package kirbridge

import (
	"encoding/json"
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// These are compiler expansion guards, not generated-program memory/work bounds.
const maxGenericSpecializations = 256
const maxGenericTypeBytes = 16384

func (a *adapter) genericCall(node *ast.CallExpr, f *ast.FunctionDecl) (kir.Expression, error) {
	if node.Expanded || node.Builtin != ast.NotBuiltinCall || len(node.Arguments) != len(f.Parameters) {
		return kir.Expression{}, unsupported(node, "generic calls require ordinary fixed-arity arguments")
	}
	types := map[string]kir.Type{}
	explicit := node.TypeArguments
	if len(node.ResolvedTypeArguments) != 0 {
		explicit = node.ResolvedTypeArguments
	}
	if len(explicit) > len(f.TypeParameters) {
		return kir.Expression{}, unsupported(node, "generic type argument metadata is incomplete")
	}
	for i, ref := range explicit {
		typ, err := a.valueType(ref)
		if err != nil {
			return kir.Expression{}, err
		}
		types[f.TypeParameters[i].Name] = typ
	}
	args := make([]kir.Expression, len(node.Arguments))
	for i, raw := range node.Arguments {
		if nilLiteral(raw) {
			continue // Needs the final checked parameter context.
		}
		value, err := a.expression(raw)
		if err != nil {
			return kir.Expression{}, err
		}
		args[i] = value
		if value.Type == kir.TypeConstInt || value.Type == kir.TypeConstBool {
			continue // Typed operands take precedence over untyped constants.
		}
		if err := a.inferGenericType(f.Parameters[i].Type, value.Type, types); err != nil {
			return kir.Expression{}, err
		}
	}
	for i, value := range args {
		if value.Type == kir.TypeConstBool {
			if err := a.inferGenericType(f.Parameters[i].Type, kir.TypeBool, types); err != nil {
				return kir.Expression{}, err
			}
		}
	}
	concrete := make([]kir.Type, len(f.TypeParameters))
	for i, p := range f.TypeParameters {
		concrete[i] = types[p.Name]
		if concrete[i] == "" {
			return kir.Expression{}, unsupported(node, "generic type argument "+p.Name+" needs an explicit supported type or a typed operand; machine-width defaults are not guessed")
		}
		if len(concrete[i]) > maxGenericTypeBytes {
			return kir.Expression{}, unsupported(node, "generic type exceeds compiler expansion size limit")
		}
	}
	fn, err := a.specializeFunction(node, f, types, concrete)
	if err != nil {
		return kir.Expression{}, err
	}
	for i, raw := range node.Arguments {
		if nilLiteral(raw) {
			args[i], err = typedFunctionNil(raw, fn.Parameters[i].Type)
		} else {
			args[i], err = contextualize(raw, args[i], fn.Parameters[i].Type)
		}
		if err != nil {
			return kir.Expression{}, err
		}
	}
	return kir.Expression{Op: "call", Type: fn.Result, Target: fn.Symbol, Arguments: args}, nil
}

func (a *adapter) specializeFunction(node ast.Node, f *ast.FunctionDecl, types map[string]kir.Type, concrete []kir.Type) (kir.Function, error) {
	id := key(f.NameSpan)
	encoded, _ := json.Marshal(concrete)
	instance := fmt.Sprintf("%s:%d:%s", id.path, id.offset, encoded)
	if previous, recursive := a.ancestry[id]; recursive && previous != instance {
		return kir.Function{}, unsupported(node, "polymorphic recursion changing generic arguments is not connected")
	}
	if fn, ok := a.instances[instance]; ok {
		return fn, nil
	}
	if len(a.instances) >= maxGenericSpecializations {
		return kir.Function{}, unsupported(node, "generic specialization limit (256) exceeded")
	}
	previous := a.typeBindings
	a.typeBindings = types
	name := fmt.Sprintf("kir_generic_%d", len(a.work))
	for suffix := 0; ; suffix++ {
		collision := false
		for _, other := range a.module.Functions {
			collision = collision || other.Name == name
		}
		if !collision {
			break
		}
		name = fmt.Sprintf("kir_generic_%d_%d", len(a.work), suffix)
	}
	fn, err := a.functionSignature(f, name)
	a.typeBindings = previous
	if err != nil {
		return kir.Function{}, err
	}
	ancestry := make(map[identity]string, len(a.ancestry)+1)
	for parent, value := range a.ancestry {
		ancestry[parent] = value
	}
	ancestry[id] = instance
	// Cache before visiting the body so same-type recursive calls reuse it.
	a.instances[instance] = fn
	a.module.Functions = append(a.module.Functions, fn)
	a.work = append(a.work, functionWork{declaration: f, types: types, locals: map[identity]kir.Function{}, ancestry: ancestry})
	return fn, nil
}
