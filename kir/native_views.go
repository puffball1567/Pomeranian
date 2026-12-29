package kir

import (
	"fmt"
	"strconv"
	"strings"
)

// Native views are C++ objects that refer into storage owned by another
// binding: std::span<T> and std::span<T, N> over std::vector<T> (KIR
// dynamic arrays) and std::array<T, N> (KIR fixed arrays). A view records
// its origin binding. Container operations carry the invalidation effect
// that the C++ standard specifies for them; using a view after an
// operation that may have invalidated it is rejected before emission.

const nativeSpanPrefix = "cpp-span:"

// NativeSpanType returns std::span<element> (extent 0 means dynamic_extent).
func NativeSpanType(element Type, extent uint64) Type {
	if extent == 0 {
		return Type(nativeSpanPrefix + string(element))
	}
	return Type(nativeSpanPrefix + strconv.FormatUint(extent, 10) + ":" + string(element))
}

// NativeSpanInfo returns the element type and the static extent (0 when dynamic).
func NativeSpanInfo(t Type) (Type, uint64, bool) {
	text, ok := strings.CutPrefix(string(t), nativeSpanPrefix)
	if !ok {
		return "", 0, false
	}
	var extent uint64
	if head, rest, found := strings.Cut(text, ":"); found {
		n, err := strconv.ParseUint(head, 10, 64)
		if err != nil || n == 0 || head != strconv.FormatUint(n, 10) {
			return "", 0, false
		}
		extent, text = n, rest
	}
	element := Type(text)
	return element, extent, nativeViewElement(element)
}

func isNativeSpan(t Type) bool { _, _, ok := NativeSpanInfo(t); return ok }

// std::vector<bool> is a proxy container without contiguous bool storage,
// so spans and the mapped vector members accept only these element types.
func nativeViewElement(t Type) bool {
	return t != TypeBool && (isRuntimeInteger(t) || isFloating(t))
}

func nativeViewOperation(op string) bool {
	switch op {
	case "cpp-span-new", "cpp-span-read", "cpp-span-write", "cpp-span-size", "std-vector-member":
		return true
	}
	return false
}

// nativeVectorMembers lists the mapped std::vector members, their result
// and whether they may invalidate iterators, references and spans
// ([vector.capacity], [vector.modifiers]). push_back and reserve invalidate
// only when the capacity changes; capacity is a runtime fact, so the static
// rule treats them as invalidating everything, as Koichiro does.
var nativeVectorMembers = map[string]struct {
	arguments   int
	result      Type // "" means the element type
	invalidates bool
}{
	"push_back": {1, TypeVoid, true},
	"pop_back":  {0, TypeVoid, true},
	"clear":     {0, TypeVoid, true},
	"reserve":   {1, TypeVoid, true},
	"size":      {0, TypeU64, false},
	"capacity":  {0, TypeU64, false},
}

func validateNativeViewExpression(e Expression) error {
	if len(e.TypeArguments) != 0 {
		return fmt.Errorf("%s does not take type arguments", e.Op)
	}
	switch e.Op {
	case "cpp-span-new":
		element, extent, ok := NativeSpanInfo(e.Type)
		if !ok || len(e.Arguments) != 1 || e.Arguments[0].Op != "variable" {
			return fmt.Errorf("std::span requires a named std::vector or std::array of a supported element type")
		}
		source := e.Arguments[0].Type
		if vectorElement, ok := DynamicArrayInfo(source); ok {
			if vectorElement != element || extent != 0 {
				return fmt.Errorf("std::span over std::vector requires a dynamic extent and the same element type")
			}
			return nil
		}
		if length, arrayElement, ok := ArrayInfo(source); ok && arrayElement == element && length != 0 && (extent == 0 || extent == length) {
			return nil
		}
		return fmt.Errorf("std::span requires a std::vector or a nonempty std::array with the same element type and a matching extent")
	case "cpp-span-read", "cpp-span-write", "cpp-span-size":
		count := map[string]int{"cpp-span-read": 2, "cpp-span-write": 3, "cpp-span-size": 1}[e.Op]
		if len(e.Arguments) != count || e.Arguments[0].Op != "variable" {
			return fmt.Errorf("%s requires a named std::span and %d operands", e.Op, count-1)
		}
		element, _, ok := NativeSpanInfo(e.Arguments[0].Type)
		if !ok {
			return fmt.Errorf("%s requires a std::span operand", e.Op)
		}
		if count > 1 && !isRuntimeInteger(e.Arguments[1].Type) {
			return fmt.Errorf("std::span index requires a fixed-width integer")
		}
		switch e.Op {
		case "cpp-span-read":
			if e.Type != element {
				return fmt.Errorf("std::span element read must have the element type")
			}
		case "cpp-span-write":
			if e.Type != TypeVoid || e.Arguments[2].Type != element || e.Operator != "" {
				return fmt.Errorf("std::span element write requires a value of the element type")
			}
		default:
			if e.Type != TypeU64 {
				return fmt.Errorf("std::span size has type uint64")
			}
		}
		return nil
	case "std-vector-member":
		member, ok := nativeVectorMembers[e.Operator]
		if !ok {
			return fmt.Errorf("std::vector member %q is not mapped", e.Operator)
		}
		if len(e.Arguments) != member.arguments+1 || e.Arguments[0].Op != "variable" {
			return fmt.Errorf("std::vector::%s requires a named vector and %d arguments", e.Operator, member.arguments)
		}
		element, ok := DynamicArrayInfo(e.Arguments[0].Type)
		if !ok || !nativeViewElement(element) {
			return fmt.Errorf("std::vector::%s requires a vector of fixed-width integers or floating values", e.Operator)
		}
		if e.Type != member.result {
			return fmt.Errorf("std::vector::%s has result %s", e.Operator, member.result)
		}
		switch e.Operator {
		case "push_back":
			if e.Arguments[1].Type != element {
				return fmt.Errorf("std::vector::push_back requires the element type")
			}
		case "reserve":
			if e.Arguments[1].Type != TypeU64 {
				return fmt.Errorf("std::vector::reserve requires a uint64 capacity")
			}
		}
		return nil
	}
	return fmt.Errorf("unknown native view operation %s", e.Op)
}

func usesNativeViews(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || nativeViewOperation(e.Op) })
	}
	return found
}

func cppNativeSpanType(t Type) string {
	element, extent, _ := NativeSpanInfo(t)
	if extent == 0 {
		return "std::span<" + cppType(element) + ">"
	}
	return "std::span<" + cppType(element) + ", " + strconv.FormatUint(extent, 10) + ">"
}

func emitCPPNativeView(e Expression, arguments []string) string {
	switch e.Op {
	case "cpp-span-new":
		return cppNativeSpanType(e.Type) + "(" + arguments[0] + ")"
	case "cpp-span-read":
		return "kir_span_at(" + arguments[0] + ", " + arguments[1] + ")"
	case "cpp-span-write":
		return "(void)(kir_span_at(" + arguments[0] + ", " + arguments[1] + ") = " + arguments[2] + ")"
	case "cpp-span-size":
		return "static_cast<std::uint64_t>(" + arguments[0] + ".size())"
	}
	switch e.Operator {
	case "pop_back":
		return "kir_vector_pop_back(" + arguments[0] + ")"
	case "reserve":
		return arguments[0] + ".reserve(kir_vector_capacity(" + arguments[1] + "))"
	case "size", "capacity":
		return "static_cast<std::uint64_t>(" + arguments[0] + "." + e.Operator + "())"
	}
	return arguments[0] + "." + e.Operator + "(" + strings.Join(arguments[1:], ", ") + ")"
}

// Out-of-range element access and pop_back on an empty vector are undefined
// behavior in C++; these helpers stop the program instead.
const cppNativeViewPrelude = `
#include <span>
#include <vector>
// @invalidates()
template <typename T, std::size_t E, typename I>
static inline T& kir_span_at(std::span<T, E> view, I index) noexcept {
  if constexpr (std::is_signed_v<I>) { if (index < 0) kir_trap(); }
  if (static_cast<std::uint64_t>(index) >= view.size()) kir_trap();
  return view[static_cast<std::size_t>(index)];
}
template <typename T>
static inline void kir_vector_pop_back(std::vector<T>& values) noexcept {
  if (values.empty()) kir_trap();
  values.pop_back();
}
static inline std::size_t kir_vector_capacity(std::uint64_t capacity) noexcept {
  if (capacity > static_cast<std::uint64_t>(SIZE_MAX)) kir_trap();
  return static_cast<std::size_t>(capacity);
}
`
