package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// Reconstruct concrete substitutions structurally from checked operand types.
// CallableSignature's display strings are deliberately not parsed as type data.
// The frontend has already checked inference and constraints; this adapter
// admits only shapes representable by the common KIR value model.
func (a *adapter) inferGenericType(ref ast.TypeRef, actual kir.Type, types map[string]kir.Type) error {
	if ref.TypeParameter {
		if previous, ok := types[ref.Name]; ok && previous != actual {
			return unsupported(ref, "inconsistent concrete generic argument "+ref.Name)
		}
		types[ref.Name] = actual
		return nil
	}
	if ref.NativeNamed {
		if a.enums[key(ref.ResolvedDeclaration)] != nil {
			typ, err := a.valueType(ref)
			if err != nil {
				return err
			}
			if typ != actual {
				return unsupported(ref, "generic enum operand has a different representation")
			}
			return nil
		}
		if len(ref.GenericArguments) != 0 || ref.LoweredType != nil {
			expanded, err := a.checkedAliasExpansion(ref)
			if err != nil {
				return err
			}
			a.aliasDepth++
			defer func() { a.aliasDepth-- }()
			return a.inferGenericType(expanded, actual, types)
		}
		alias, ok := a.aliases[key(ref.ResolvedDeclaration)]
		if !ok || len(alias.TypeParameters) != 0 {
			return unsupported(ref, "generic nominal types and aliases are not connected")
		}
		return a.inferGenericType(alias.Underlying, actual, types)
	}
	if ref.Element != nil {
		n, element, ok := kir.ArrayInfo(actual)
		if !ok || ref.FixedLength == nil || *ref.FixedLength < 0 || n != uint64(*ref.FixedLength) {
			return unsupported(ref, "generic collection inference requires matching fixed arrays")
		}
		return a.inferGenericType(*ref.Element, element, types)
	}
	if ref.Object {
		fields, ok := kir.RecordInfo(actual)
		if !ok || len(fields) != len(ref.ObjectFields) {
			return unsupported(ref, "generic record inference requires matching value fields")
		}
		for _, field := range ref.ObjectFields {
			name := field.Name
			if field.JSONName != "" {
				name = field.JSONName
			}
			_, typ, ok := kir.RecordFieldInfo(actual, name)
			if !ok {
				return unsupported(ref, "generic record field metadata does not match")
			}
			if err := a.inferGenericType(field.Type, typ, types); err != nil {
				return err
			}
		}
	}
	if ref.Return != nil {
		params, result, ok := kir.FunctionInfo(actual)
		if !ok || len(params) != len(ref.Parameters) {
			return unsupported(ref, "generic callback inference requires a matching concrete signature")
		}
		for i, p := range ref.Parameters {
			if err := a.inferGenericType(p, params[i], types); err != nil {
				return err
			}
		}
		if ref.Return.Name != "void" {
			return a.inferGenericType(*ref.Return, result, types)
		}
	}
	return nil
}
