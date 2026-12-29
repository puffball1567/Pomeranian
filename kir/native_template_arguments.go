package kir

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Native class types may be template arguments of a native class-template
// specialization. The argument names the C++ class itself, not a language
// owner, so the emitted spelling is the plain C++ type.
const maxNativeTemplateNesting = 6

func nativeTemplateClassArgument(typ Type) bool {
	return isNativeObject(typ) && nativeTemplateNesting(typ) <= maxNativeTemplateNesting
}

func nativeTemplateNesting(typ Type) int {
	depth := 0
	for _, arg := range nativeObjectTemplateArguments(typ) {
		if arg.Kind == "type" && isNativeObject(arg.Type) {
			depth = max(depth, 1+nativeTemplateNesting(arg.Type))
		}
	}
	return depth
}

func cppTemplateArgumentType(typ Type) string {
	if isNativeObject(typ) {
		return cppNativeObjectName(typ)
	}
	return cppType(typ)
}

// NativeObjectMemberType names a member type of a class-template
// specialization, such as std::map<K, V>::node_type. The result is an opaque
// native owner: catalogs may construct it, and it is destroyed normally, but
// no other native operation may use it yet.
func NativeObjectMemberType(base Type, member string) Type {
	d, ok := nativeObjectDescription(base)
	if !ok || d.TemplateSpecialization == nil || !validForeignSymbol(member) {
		return ""
	}
	if d.Member != "" {
		member = d.Member + "::" + member
	}
	d.Member = member
	data, _ := json.Marshal(d)
	return Type("cpp-owned:" + string(data))
}

// NativeObjectMemberInfo returns the specialization and member path of a
// native member type.
func NativeObjectMemberInfo(typ Type) (base Type, member string, ok bool) {
	d, ok := nativeObjectDescription(typ)
	if !ok || d.Member == "" {
		return "", "", false
	}
	member = d.Member
	d.Member = ""
	data, _ := json.Marshal(d)
	return Type("cpp-owned:" + string(data)), member, true
}

func isNativeMemberType(typ Type) bool {
	_, _, ok := NativeObjectMemberInfo(typ)
	return ok
}

// Member types have no operations other than construction until their
// reference and iteration rules are defined.
func validateNativeMemberTypeUse(function Function) error {
	if function.ForeignCPP == nil {
		return nil
	}
	for _, p := range function.Parameters {
		if isNativeMemberType(p.Type) {
			return fmt.Errorf("native member type %s has no supported operations", cppNativeObjectName(p.Type))
		}
	}
	if isNativeMemberType(function.Result) && function.ForeignCPP.ObjectOperation != "constructor" {
		return fmt.Errorf("native member type %s can only be produced by its constructor", cppNativeObjectName(function.Result))
	}
	return nil
}

// Default template arguments specified by the C++ standard library interface.
// Trailing arguments equal to their defaults are removed, so an omitted and an
// explicitly spelled default name one language type, as they name one C++
// type. Each use is also checked by the C++ compiler with std::is_same_v.
// Defaults that cannot be spelled as template arguments (allocators of
// std::pair<const Key, T>) are not listed.
type nativeTemplateDefault func(prefix []ForeignTemplateArgument) (ForeignTemplateArgument, bool)

func nativeStandardTemplate(header, symbol string, parameter int) nativeTemplateDefault {
	return func(prefix []ForeignTemplateArgument) (ForeignTemplateArgument, bool) {
		if parameter >= len(prefix) || prefix[parameter].Kind != "type" {
			return ForeignTemplateArgument{}, false
		}
		typ := NativeObjectTemplateType(header, symbol, []ForeignTemplateArgument{{Kind: "type", Type: prefix[parameter].Type}})
		return ForeignTemplateArgument{Kind: "type", Type: typ}, true
	}
}

// std::priority_queue compares Container::value_type, which is T for the
// standard sequence containers.
func nativePriorityQueueCompare(prefix []ForeignTemplateArgument) (ForeignTemplateArgument, bool) {
	if len(prefix) != 2 || prefix[0].Kind != "type" || prefix[1].Kind != "type" {
		return ForeignTemplateArgument{}, false
	}
	element := []ForeignTemplateArgument{{Kind: "type", Type: prefix[0].Type}}
	for _, container := range []struct{ header, symbol string }{{"vector", "std::vector"}, {"deque", "std::deque"}} {
		if prefix[1].Type == NativeObjectTemplateType(container.header, container.symbol, element) {
			return nativeStandardTemplate("functional", "std::less", 0)(prefix)
		}
	}
	return ForeignTemplateArgument{}, false
}

func nativeStandardTemplateDefaults(symbol string) []nativeTemplateDefault {
	allocator := nativeStandardTemplate("memory", "std::allocator", 0)
	less := nativeStandardTemplate("functional", "std::less", 0)
	hash := nativeStandardTemplate("functional", "std::hash", 0)
	equal := nativeStandardTemplate("functional", "std::equal_to", 0)
	switch symbol {
	case "std::vector", "std::deque", "std::list", "std::forward_list":
		return []nativeTemplateDefault{nil, allocator}
	case "std::set", "std::multiset":
		return []nativeTemplateDefault{nil, less, allocator}
	case "std::map", "std::multimap":
		return []nativeTemplateDefault{nil, nil, less}
	case "std::unordered_set", "std::unordered_multiset":
		return []nativeTemplateDefault{nil, hash, equal, allocator}
	case "std::unordered_map", "std::unordered_multimap":
		return []nativeTemplateDefault{nil, nil, hash, equal}
	case "std::stack", "std::queue":
		return []nativeTemplateDefault{nil, nativeStandardTemplate("deque", "std::deque", 0)}
	case "std::priority_queue":
		return []nativeTemplateDefault{nil, nativeStandardTemplate("vector", "std::vector", 0), nativePriorityQueueCompare}
	}
	return nil
}

func nativeTemplateDefaultAt(symbol string, prefix []ForeignTemplateArgument) (ForeignTemplateArgument, bool) {
	defaults := nativeStandardTemplateDefaults(symbol)
	if len(prefix) >= len(defaults) || defaults[len(prefix)] == nil {
		return ForeignTemplateArgument{}, false
	}
	return defaults[len(prefix)](prefix)
}

func canonicalNativeTemplateArguments(symbol string, args []ForeignTemplateArgument) []ForeignTemplateArgument {
	for len(args) != 0 {
		last := len(args) - 1
		value, ok := nativeTemplateDefaultAt(symbol, args[:last])
		if !ok || value != args[last] {
			break
		}
		args = args[:last]
	}
	return args
}

func expandedNativeTemplateArguments(symbol string, args []ForeignTemplateArgument) []ForeignTemplateArgument {
	expanded := append([]ForeignTemplateArgument{}, args...)
	for {
		value, ok := nativeTemplateDefaultAt(symbol, expanded)
		if !ok {
			return expanded
		}
		expanded = append(expanded, value)
	}
}

// nativeTemplateTypes visits every native class type reachable from typ
// through template arguments, including the omitted standard defaults.
func nativeTemplateTypes(typ Type, visit func(Type)) {
	d, ok := nativeObjectDescription(typ)
	if !ok {
		return
	}
	visit(typ)
	if d.TemplateSpecialization == nil {
		return
	}
	for _, arg := range expandedNativeTemplateArguments(d.Symbol, *d.TemplateSpecialization) {
		if arg.Kind == "type" {
			nativeTemplateTypes(arg.Type, visit)
		}
	}
}

func cppNativeTemplateDefaultChecks(module Module) string {
	seen := map[Type]bool{}
	var out strings.Builder
	moduleUsesType(module, func(root Type) bool {
		nativeTemplateTypes(root, func(typ Type) {
			d, _ := nativeObjectDescription(typ)
			if d.Member != "" || d.TemplateSpecialization == nil || seen[typ] {
				return
			}
			seen[typ] = true
			args := *d.TemplateSpecialization
			expanded := expandedNativeTemplateArguments(d.Symbol, args)
			if len(expanded) == len(args) {
				return
			}
			short := cppNativeObjectName(typ)
			long := cppForeignTarget(&ForeignCPP{Symbol: d.Symbol, TemplateSpecialization: expanded})
			fmt.Fprintf(&out, "static_assert(std::is_same_v<%s, %s>, \"standard default template arguments\");\n", short, long)
		})
		return false
	})
	return out.String()
}
