package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func scalar(ref ast.TypeRef) (kir.Type, error) {
	if ref.Qualifier != "" || len(ref.GenericArguments) != 0 || ref.Element != nil || ref.Pointee != nil || ref.Return != nil || ref.Object || ref.GoStruct || ref.Struct || ref.Interface || ref.TypeParameter || ref.NativeNamed || ref.Nullable || ref.LoweredType != nil {
		return "", unsupported(ref, "requires a builtin fixed-width scalar type")
	}
	types := map[string]kir.Type{"boolean": kir.TypeBool, "bool": kir.TypeBool, "int8": kir.TypeI8, "int16": kir.TypeI16, "int32": kir.TypeI32, "int64": kir.TypeI64, "uint8": kir.TypeU8, "uint16": kir.TypeU16, "uint32": kir.TypeU32, "uint64": kir.TypeU64, "byte": kir.TypeU8, "rune": kir.TypeI32}
	if typ, ok := types[ref.Name]; ok {
		return typ, nil
	}
	return "", unsupported(ref, "unsupported scalar type "+ref.Name)
}

func (a *adapter) functionResult(ref ast.TypeRef) (kir.Type, error) {
	if ref.Name == "void" {
		// Preserve the ordinary shape restrictions: void is not an array,
		// nullable value, type parameter, or alias of an unrelated type.
		ref.Name = "boolean"
		if _, err := scalar(ref); err != nil {
			return "", err
		}
		return kir.TypeVoid, nil
	}
	return a.valueType(ref)
}

func (a *adapter) valueType(ref ast.TypeRef) (kir.Type, error) {
	return a.resolveValueType(ref, map[identity]bool{})
}

func (a *adapter) resolveValueType(ref ast.TypeRef, active map[identity]bool) (kir.Type, error) {
	if ref.Nullable {
		base := ref
		base.Nullable = false
		typ, err := a.resolveValueType(base, active)
		if err != nil {
			return "", err
		}
		if _, _, ok := kir.FunctionInfo(typ); !ok {
			return "", unsupported(ref, "nullable values are connected only for concrete functions")
		}
		// The checked frontend owns narrowing; native Go/C++ function values
		// already have nil storage, so no optional box or cast is introduced.
		return typ, nil
	}
	if ref.TypeParameter {
		if typ, ok := a.typeBindings[ref.Name]; ok && ref.Element == nil && ref.Pointee == nil && ref.Return == nil && len(ref.GenericArguments) == 0 {
			return typ, nil
		}
		return "", unsupported(ref, "type parameter lacks a concrete specialization")
	}
	if ref.NativeNamed {
		if enum := a.enums[key(ref.ResolvedDeclaration)]; enum != nil {
			if ref.Qualifier != "" || len(ref.GenericArguments) != 0 || ref.LoweredType != nil || ref.Element != nil || ref.Pointee != nil || ref.Return != nil || active[key(ref.ResolvedDeclaration)] {
				return "", unsupported(ref, "enum type metadata is not a concrete nonrecursive value")
			}
			id := key(ref.ResolvedDeclaration)
			active[id] = true
			typ, err := a.resolveValueType(enum.Underlying, active)
			delete(active, id)
			return typ, err
		}
		if len(ref.GenericArguments) != 0 || ref.LoweredType != nil {
			expanded, err := a.checkedAliasExpansion(ref)
			if err != nil {
				return "", err
			}
			a.aliasDepth++
			defer func() { a.aliasDepth-- }()
			return a.resolveValueType(expanded, active)
		}
		id := key(ref.ResolvedDeclaration)
		alias, ok := a.aliases[id]
		if !ok || len(alias.TypeParameters) != 0 || len(ref.GenericArguments) != 0 || ref.Nullable || ref.Element != nil || ref.Pointee != nil || active[id] {
			return "", unsupported(ref, "only nonrecursive nongeneric value aliases are connected")
		}
		active[id] = true
		if !alias.Alias {
			typ, err := a.definedScalar(alias, active)
			delete(active, id)
			return typ, err
		}
		typ, err := a.resolveValueType(alias.Underlying, active)
		delete(active, id)
		return typ, err
	}
	if ref.Return != nil {
		return a.callableType(ref, active)
	}
	if ref.Object {
		return a.recordType(ref, active)
	}
	if ref.Element == nil {
		return scalar(ref)
	}
	if ref.FixedLength == nil || *ref.FixedLength < 0 {
		return "", unsupported(ref, "only fixed-length scalar arrays are connected")
	}
	shape := ref
	shape.Name, shape.Element, shape.FixedLength = "boolean", nil, nil
	if _, err := scalar(shape); err != nil {
		return "", err
	}
	element, err := a.resolveValueType(*ref.Element, active)
	if err != nil {
		return "", err
	}
	typ := kir.ArrayType(uint64(*ref.FixedLength), element)
	if _, _, ok := kir.ArrayInfo(typ); !ok {
		return "", unsupported(ref, "array length exceeds the portable signed-32-bit range")
	}
	return typ, nil
}
