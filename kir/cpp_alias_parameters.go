package kir

import (
	"fmt"
	"strings"
)

func cppAliasType(t Type) bool {
	for {
		_, element, ok := ArrayInfo(t)
		if !ok {
			return nativeAggregateScalar(t) || isNativeStruct(t)
		}
		t = element
	}
}

// Alias parameters denote the caller's storage for one synchronous
// call. The KIR operand is the lvalue, including for a single-pointee pointer.
// No expression of pointer type enters the value or callable type systems.
func (f Function) hasCPPAliasParameters() bool {
	for _, p := range f.Parameters {
		if p.CPPAlias != "" {
			return true
		}
	}
	return false
}

func (p Value) cppConstAlias() bool {
	return strings.HasPrefix(p.CPPAlias, "const-")
}

func (p Value) cppRValueAlias() bool {
	return strings.HasSuffix(p.CPPAlias, "rvalue")
}

// Direct calls may borrow a value or a subobject of a returned struct.
// Mutable lvalue references and pointers still require existing storage.
func (p Value) cppArgumentTemporaryRoot(arg *Expression) *Expression {
	if !p.cppRValueAlias() && p.CPPAlias != "const-lvalue" && p.CPPAlias != "const-c-array-ref" {
		return nil
	}
	return cppAliasTemporaryRoot(arg, p.Type, p.CPPAlias)
}

func (p Value) cppPointerAlias() bool {
	return strings.HasSuffix(p.CPPAlias, "pointer")
}

func validateCPPAliasParameters(f Function, m Module) error {
	if !f.hasCPPAliasParameters() {
		return nil
	}
	if f.ForeignCPP != nil || f.ExportC || f.Symbol == m.Entry || len(f.TypeParameters) != 0 ||
		f.Throws || f.Result != TypeVoid && !cppAliasType(f.Result) {
		return fmt.Errorf("native aliases require a private nonthrowing function with a supported value result")
	}
	for _, export := range m.Exports {
		if export.Symbol == f.Symbol {
			return fmt.Errorf("native aliases cannot cross a public value signature")
		}
	}
	for _, p := range f.Parameters {
		switch p.CPPAlias {
		case "c-array-ref", "c-array-pointer", "c-array-rvalue", "const-c-array-ref", "const-c-array-pointer", "const-c-array-rvalue":
			if _, _, ok := NativeStructArrayShape(p.Type); !ok {
				return fmt.Errorf("C array parameter requires a nonempty native array shape")
			}
		case "", "lvalue", "const-lvalue", "rvalue", "const-rvalue", "pointer", "const-pointer":
		default:
			return fmt.Errorf("invalid C++ parameter alias %q", p.CPPAlias)
		}
		if !cppAliasType(p.Type) || p.Ownership != OwnershipValue || p.NoConsume {
			return fmt.Errorf("native aliases require plain scalar, native struct or fixed array parameters without owner transfer")
		}
	}
	return nil
}

func cppAliasParameterType(p Value) string {
	typ := cppAliasObjectType(p.Type, p.CPPAlias)
	if p.cppConstAlias() {
		typ = "const " + typ
	}
	if p.cppPointerAlias() {
		return typ + "* const"
	}
	if p.cppRValueAlias() {
		return typ + "&&"
	}
	return typ + "&"
}

// A nested call can mutate a local observed by a sibling argument. Evaluating
// all calls before reading those siblings would lose the earlier value.
func containsCPPAliasCall(e Expression, functions map[string]Function) bool {
	if e.Op == "call" && functions[e.Target].hasCPPAliasParameters() {
		return true
	}
	for _, a := range e.Arguments {
		if containsCPPAliasCall(a, functions) {
			return true
		}
	}
	return false
}

// Construct the value result explicitly when its source is borrowed storage.
// Plain structs and fixed arrays are returned as independent values.
// Ordinary local variables keep their normal return-value optimization.
func cppAggregateAliasResult(f Function, e Expression) bool {
	if !isNativeStruct(f.Result) && !isArray(f.Result) {
		return false
	}
	root, ok := cppAliasRoot(e)
	if !ok {
		return false
	}
	for _, p := range f.Parameters {
		if p.Name == root {
			return p.CPPAlias != ""
		}
	}
	return statementsMatchKoichiro(f.Body, func(s Statement) bool {
		return s.CPPAlias != "" && s.Name == root
	})
}
