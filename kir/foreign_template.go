package kir

import (
	"fmt"
	"strings"
)

// Template type arguments are structured KIR value types, never C++ text.
// Matching template declarations and constraints remain native compiler checks.
func validateForeignTemplateArguments(arguments []Type) error {
	if len(arguments) > 16 {
		return fmt.Errorf("native template arguments exceed 16")
	}
	for _, typ := range arguments {
		if !foreignTemplateType(typ) {
			return fmt.Errorf("native template type arguments require scalars, strings or fixed value arrays up to rank eight")
		}
	}
	return nil
}

func foreignTemplateType(typ Type) bool {
	return isRuntimeType(typ) || typ == TypeString || foreignArrayValueType(typ)
}

func foreignTemplateUsesType(module Module, matches func(Type) bool) bool {
	for _, function := range module.Functions {
		f := function.ForeignCPP
		if f == nil {
			continue
		}
		for _, typ := range f.TemplateArguments {
			if matches(typ) {
				return true
			}
		}
		for _, arg := range f.TemplateSpecialization {
			if arg.Kind == "type" && matches(arg.Type) {
				return true
			}
		}
	}
	return false
}

func cppForeignTarget(contract *ForeignCPP) string {
	if len(contract.TemplateSpecialization) != 0 {
		arguments := make([]string, len(contract.TemplateSpecialization))
		for i, argument := range contract.TemplateSpecialization {
			arguments[i] = cppTemplateArgumentType(argument.Type)
			if argument.Kind == "constant" {
				value := argument.Value
				if argument.Type != TypeBool {
					value = cppIntegerLiteral(value)
				}
				arguments[i] = "static_cast<" + cppType(argument.Type) + ">(" + value + ")"
			}
		}
		return contract.Symbol + "<" + strings.Join(arguments, ", ") + ">"
	}
	if len(contract.TemplateArguments) == 0 {
		return contract.Symbol
	}
	arguments := make([]string, len(contract.TemplateArguments))
	for i, typ := range contract.TemplateArguments {
		arguments[i] = cppType(typ)
	}
	return contract.Symbol + "<" + strings.Join(arguments, ", ") + ">"
}
