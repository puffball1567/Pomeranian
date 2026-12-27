package kir

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type nativeEnumDescriptor struct {
	Header     string `json:"header"`
	Symbol     string `json:"symbol"`
	Underlying Type   `json:"underlying"`
	Unscoped   bool   `json:"unscoped,omitempty"`
}

// NativeEnumType preserves a scoped native enum's identity and fixed underlying
// integer type. Native compilation verifies both properties against the header.
func NativeEnumType(header, symbol string, underlying Type) Type {
	return nativeEnumDescriptor{Header: header, Symbol: symbol, Underlying: underlying}.encode()
}

// NativeUnscopedEnumType represents a named C++ enum with a fixed integer base.
// Only this form participates in implicit integral conversions.
func NativeUnscopedEnumType(header, symbol string, underlying Type) Type {
	return nativeEnumDescriptor{Header: header, Symbol: symbol, Underlying: underlying, Unscoped: true}.encode()
}

func (d nativeEnumDescriptor) encode() Type {
	b, _ := json.Marshal(d)
	return Type("cpp-enum:" + string(b))
}

func nativeEnumDetails(t Type) (nativeEnumDescriptor, bool) {
	s, found := strings.CutPrefix(string(t), "cpp-enum:")
	var d nativeEnumDescriptor
	if !found || json.Unmarshal([]byte(s), &d) != nil || d.encode() != t || !validForeignHeader(d.Header) || !validForeignSymbol(d.Symbol) || !isRuntimeInteger(d.Underlying) {
		return nativeEnumDescriptor{}, false
	}
	return d, true
}

func IsUnscopedNativeEnum(t Type) bool {
	d, ok := nativeEnumDetails(t)
	return ok && d.Unscoped
}

func NativeEnumInfo(t Type) (header, symbol string, underlying Type, ok bool) {
	d, ok := nativeEnumDetails(t)
	return d.Header, d.Symbol, d.Underlying, ok
}
func isNativeEnum(t Type) bool { _, _, _, ok := NativeEnumInfo(t); return ok }

func nativeEnumTypes(m Module) []Type {
	set := map[Type]bool{}
	var collect func(Type) bool
	collect = func(t Type) bool {
		if isNativeEnum(t) {
			set[t] = true
		}
		for _, dependency := range NativeAggregateAlignmentTypes(t) {
			typeUses(dependency, collect)
		}
		return false
	}
	moduleUsesType(m, collect)
	var result []Type
	for t := range set {
		result = append(result, t)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func validateNativeEnums(m Module) error {
	types := nativeEnumTypes(m)
	if len(types) == 0 {
		return nil
	}
	if m.Memory != MemoryHosted {
		return fmt.Errorf("native enum headers require the hosted native profile")
	}
	for _, t := range types {
		header, _, _, _ := NativeEnumInfo(t)
		for _, f := range m.Functions {
			if f.ForeignCPP != nil && f.ForeignCPP.Header == header && f.ForeignCPP.LanguageLinkage == "c" {
				return fmt.Errorf("native enum headers require C++ linkage")
			}
		}
	}
	for _, f := range m.Functions {
		if !f.ExportC {
			continue
		}
		if typeUses(f.Result, isNativeEnum) {
			return fmt.Errorf("native enum C ABI results require an explicit representation contract")
		}
		for _, p := range f.Parameters {
			if typeUses(p.Type, isNativeEnum) {
				return fmt.Errorf("native enum C ABI parameters require an explicit representation contract")
			}
		}
	}
	return nil
}

func cppNativeEnumHeaders(m Module, headerCode func(string) string) string {
	var b strings.Builder
	headers := map[string]bool{}
	for _, t := range nativeEnumTypes(m) {
		header, _, _, _ := NativeEnumInfo(t)
		if !headers[header] {
			b.WriteString(headerCode(header))
			headers[header] = true
		}
	}
	if len(headers) > 0 {
		b.WriteString("#include <type_traits>\n")
	}
	return b.String()
}

func cppNativeEnumGuards(m Module) string {
	var b strings.Builder
	types := nativeEnumTypes(m)
	if len(types) == 0 {
		return ""
	}
	b.WriteString(cppNativeEnumMemberGuards(m))
	b.WriteString(cppNativeEnumOperatorGuard)
	for _, t := range types {
		d, _ := nativeEnumDetails(t)
		symbol, base := d.Symbol, cppType(d.Underlying)
		fmt.Fprintf(&b, "static_assert(std::is_enum_v<%s> && std::is_same_v<std::underlying_type_t<%s>, %s> && std::is_convertible_v<%s, %s> == %t, \"native enum scope or underlying type mismatch\");\n", symbol, symbol, base, symbol, base, d.Unscoped)
		if d.Unscoped {
			// Direct list initialization from an integer requires a fixed base.
			fmt.Fprintf(&b, "static_assert(requires { %s{0}; }, \"native enum needs a fixed underlying type\");\n", symbol)
		}
		fmt.Fprintf(&b, "static_assert(kir_enum_builtin_comparisons<%s>, \"native enum comparison overloads require an explicit binding\");\n", symbol)
	}
	return b.String()
}

// Native comparisons must not silently call an unreviewed ADL function, including
// rewritten C++20 comparisons. Operator bindings have their own future contract.
const cppNativeEnumOperatorGuard = `
template<class T> inline constexpr bool kir_enum_builtin_comparisons =
  !requires(T a,T b){operator==(a,b);} && !requires(T a,T b){operator!=(a,b);} &&
  !requires(T a,T b){operator<(a,b);} && !requires(T a,T b){operator<=(a,b);} &&
  !requires(T a,T b){operator>(a,b);} && !requires(T a,T b){operator>=(a,b);} &&
  !requires(T a,T b){operator<=>(a,b);};
`

func validateNativeEnumExpression(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 || len(e.Arguments) != 1 {
		return fmt.Errorf("native enum conversion requires one operand without unrelated metadata")
	}
	if e.Op == "enum-value" {
		_, _, u, ok := NativeEnumInfo(e.Arguments[0].Type)
		if ok && u == e.Type {
			return nil
		}
	} else {
		_, _, u, ok := NativeEnumInfo(e.Type)
		if ok && u == e.Arguments[0].Type {
			return nil
		}
	}
	return fmt.Errorf("native enum conversion requires its exact underlying integer type")
}

func validateNativeEnumMember(f Function) error {
	c := f.ForeignCPP
	header, symbol, _, ok := NativeEnumInfo(f.Result)
	member, match := strings.CutPrefix(c.Symbol, symbol+"::")
	if !ok || !match || !isCIdentifier(member) || header != c.Header || len(f.Parameters) != 0 || c.Effects != "pure" || !c.NoThrow || c.Safety != "trusted" || strings.TrimSpace(c.TrustReason) == "" || !isCIdentifier(f.Symbol) {
		return fmt.Errorf("enum-member requires a trusted pure native enum member with no arguments")
	}
	if c.ObjectOperation != "" || c.LanguageLinkage != "" && c.LanguageLinkage != "cpp" || c.NoEscape || c.BorrowParameter != "" || len(c.ParameterPassing) != 0 || c.ResultLifetime != "" || len(c.OutputFields) != 0 || len(c.OutputPassing) != 0 || len(c.NativeArgumentOrder) != 0 || len(c.TemplateArguments) != 0 || len(c.TemplateSpecialization) != 0 {
		return fmt.Errorf("enum-member cannot combine with additional native passing modes")
	}
	return nil
}
