package kir

import (
	"encoding/json"
	"fmt"
)

// NativeObjectTemplateType describes a closed class-template specialization.
// An empty argument list deliberately represents C++ Name<>, not Name.
func NativeObjectTemplateType(header, symbol string, arguments []ForeignTemplateArgument) Type {
	args := canonicalNativeTemplateArguments(symbol, append([]ForeignTemplateArgument{}, arguments...))
	data, _ := json.Marshal(nativeObjectDescriptor{Header: header, Symbol: symbol, TemplateSpecialization: &args})
	return Type("cpp-owned:" + string(data))
}

func NativeObjectTemplateInfo(typ Type) (arguments []ForeignTemplateArgument, specialized bool) {
	d, ok := nativeObjectDescription(typ)
	if !ok || d.TemplateSpecialization == nil {
		return nil, false
	}
	return append([]ForeignTemplateArgument{}, (*d.TemplateSpecialization)...), true
}

func validateNativeClassTemplateArguments(args []ForeignTemplateArgument) error {
	if len(args) > 16 {
		return fmt.Errorf("native class template arguments exceed 16")
	}
	for _, arg := range args {
		if arg.Kind == "type" {
			if arg.Value != "" || !(foreignTemplateType(arg.Type) || NativeSnapshotType(arg.Type) || nativeTemplateClassArgument(arg.Type)) {
				return fmt.Errorf("native class template types require closed scalar, string, enum, fixed-array or native class types")
			}
			continue
		}
		if arg.Kind != "constant" {
			return fmt.Errorf("native class template arguments require type or constant kind")
		}
		if arg.Type != TypeBool && !isRuntimeInteger(arg.Type) {
			return fmt.Errorf("native class template constants require fixed integers or boolean")
		}
		if err := validateForeignTemplateSpecialization(&ForeignCPP{TemplateSpecialization: []ForeignTemplateArgument{arg}}); err != nil {
			return err
		}
	}
	return nil
}

func nativeObjectTemplateArguments(typ Type) []ForeignTemplateArgument {
	args, _ := NativeObjectTemplateInfo(typ)
	return args
}

func cppNativeObjectName(typ Type) string {
	d, ok := nativeObjectDescription(typ)
	if !ok {
		return ""
	}
	if d.TemplateSpecialization == nil {
		return d.Symbol
	}
	args := *d.TemplateSpecialization
	name := d.Symbol + "<>"
	if len(args) != 0 {
		name = cppForeignTarget(&ForeignCPP{Symbol: d.Symbol, TemplateSpecialization: args})
	}
	if d.Member != "" {
		name += "::" + d.Member
	}
	return name
}

func nativeClassTemplateUsesType(module Module, matches func(Type) bool) bool {
	return moduleUsesType(module, func(typ Type) bool {
		for _, arg := range nativeObjectTemplateArguments(typ) {
			if arg.Kind == "type" && matches(arg.Type) {
				return true
			}
		}
		return false
	})
}
