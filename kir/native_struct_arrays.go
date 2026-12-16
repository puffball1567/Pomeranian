package kir

import (
	"fmt"
	"strconv"
	"strings"
)

func nativeStructArrayAccess(op string) bool {
	return op == "native-struct-array-ref" || op == "native-struct-array-read" || op == "native-struct-array-write" || op == "native-struct-array-length"
}

func nativeStructArrayIndices(e Expression) []Expression {
	end := len(e.Arguments)
	if nativeStructWrite(e.Op) {
		end--
	}
	return e.Arguments[1:end]
}

const nativeArrayStorageLimit = 4096

// NativeStructArrayShape describes nonempty C++ array storage in a struct
// member. Standalone array values use std::array and may be empty.
func NativeStructArrayShape(t Type) ([]uint64, Type, bool) {
	dimensions, element, _, ok := nativeStructArrayLayout(t)
	return dimensions, element, ok
}

func nativeStructArrayLayout(t Type) ([]uint64, Type, uint64, bool) {
	var dimensions []uint64
	count := uint64(1)
	for strings.HasPrefix(string(t), "array:") {
		length, next, ok := arrayDescriptor(t)
		if !ok || length == 0 || length > nativeArrayStorageLimit/count || len(dimensions) == 8 {
			return nil, "", 0, false
		}
		dimensions = append(dimensions, length)
		count *= length
		t = next
	}
	if len(dimensions) == 0 {
		return nil, "", 0, false
	}
	units, ok := nativeStructMemberStorage(t)
	if !ok || units > nativeArrayStorageLimit/count {
		return nil, "", 0, false
	}
	return dimensions, t, count * units, true
}

func nativeStructMemberStorage(t Type) (uint64, bool) {
	if nativeAggregateScalar(t) {
		return 1, true
	}
	if strings.HasPrefix(string(t), "array:") {
		_, _, units, ok := nativeStructArrayLayout(t)
		return units, ok
	}
	fields, _, ok := nativeStructDescriptor(t)
	if !ok {
		return 0, false
	}
	var total uint64
	for _, field := range fields {
		units, ok := nativeStructMemberStorage(field.Type)
		if !ok {
			return 0, false
		}
		total = min(total+units, nativeArrayStorageLimit+1)
	}
	return max(total, 1), true
}

func nativeStructArrayElement(t Type) Type {
	if !strings.Contains(string(t), "native-struct:") {
		return ""
	}
	for {
		_, element, ok := arrayDescriptor(t)
		if !ok {
			return ""
		}
		if strings.HasPrefix(string(element), "native-struct:") {
			return element
		}
		t = element
	}
}

func nativeStructArrayValue(t Type) bool {
	leaf := nativeStructArrayElement(t)
	if leaf == "" {
		return false
	}
	units, ok := nativeStructMemberStorage(leaf)
	if !ok {
		return false
	}
	for rank := 0; t != leaf; rank++ {
		length, next, _ := arrayDescriptor(t)
		length = max(length, 1)
		if rank == 8 || length > nativeArrayStorageLimit/units {
			return false
		}
		units *= length
		t = next
	}
	return units <= nativeArrayStorageLimit
}

func validNativeStructInitializer(t Type, arg Expression) bool {
	_, _, array := NativeStructArrayShape(t)
	if !array {
		return arg.Op != "native-struct-array-init" && arg.Type == t
	}
	if arg.Op == "native-struct-array-init" {
		return arg.Type == t
	}
	length, element, _ := ArrayInfo(t)
	count, item, ok := ArrayInfo(arg.Type)
	return arg.Op == "array-new" && ok && count <= length && item == element
}

func validateNativeStructArrayLiteral(e Expression, validateElement func(Expression) error) error {
	dimensions, _, ok := NativeStructArrayShape(e.Type)
	if !ok || e.Op != "native-struct-array-init" || uint64(len(e.Arguments)) > dimensions[0] ||
		e.Name != "" || e.Value != "" || e.Operator != "" || e.Target != "" ||
		e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 || e.SnapshotArguments {
		return fmt.Errorf("invalid native struct array initializer")
	}
	_, element, _ := arrayDescriptor(e.Type)
	for _, child := range e.Arguments {
		if child.Type != element {
			return fmt.Errorf("native struct array initializer requires matching element types")
		}
		if len(dimensions) > 1 {
			if err := validateNativeStructArrayLiteral(child, validateElement); err != nil {
				return err
			}
		} else if err := validateElement(child); err != nil {
			return err
		}
	}
	return nil
}

func validateNativeStructArrayAccess(e Expression) error {
	write := e.Op == "native-struct-array-write"
	if len(e.Arguments) == 0 {
		return fmt.Errorf("native array access requires a struct receiver")
	}
	member := nativeStructMember(e.Arguments[0].Type, e.Name)
	dimensions, element, ok := NativeStructArrayShape(member)
	if !ok {
		return fmt.Errorf("native array access requires an existing fixed array member")
	}
	indexCount := len(e.Arguments) - 1
	if write {
		indexCount--
	}
	if e.Op == "native-struct-array-ref" {
		if indexCount >= len(dimensions) {
			return fmt.Errorf("C array reference requires a remaining dimension")
		}
		expected := member
		for i := 0; i < indexCount; i++ {
			_, expected, _ = arrayDescriptor(expected)
		}
		if e.Type != expected {
			return fmt.Errorf("C array reference requires the exact remaining shape")
		}
	} else if e.Op == "native-struct-array-length" {
		if indexCount >= len(dimensions) || e.Type != TypeI64 {
			return fmt.Errorf("native array length requires a remaining dimension and an int64 result")
		}
	} else if indexCount != len(dimensions) {
		return fmt.Errorf("native array access requires %d indices", len(dimensions))
	} else if write {
		if _, stable := nativeStructLValue(e.Arguments[0]); !stable || e.Type != TypeVoid {
			return fmt.Errorf("native array write requires a direct binding and an exact element type")
		}
		right := e.Arguments[len(e.Arguments)-1]
		if e.Operator != "" {
			if err := validateCompoundUpdate(Function{}, element, e.Operator, right); err != nil {
				return err
			}
		} else if right.Type != element {
			return fmt.Errorf("native array write requires a direct binding and an exact element type")
		}
	} else if e.Type != element {
		return fmt.Errorf("native array read requires the member element result type")
	}
	for i, index := range nativeStructArrayIndices(e) {
		if err := validateArrayIndex(dimensions[i], index); err != nil {
			return fmt.Errorf("native array dimension %d: %w", i+1, err)
		}
	}
	return nil
}

func emitCPPNativeArrayBraces(arg Expression, member Type, emit func(Expression) (string, error)) (string, error) {
	_, element, _ := arrayDescriptor(member)
	items := make([]string, len(arg.Arguments))
	for i, item := range arg.Arguments {
		var err error
		if _, _, row := arrayDescriptor(element); row {
			items[i], err = emitCPPNativeArrayBraces(item, element, emit)
		} else {
			var code string
			code, err = emit(item)
			items[i] = cppCoerce(element, item.Type, code)
		}
		if err != nil {
			return "", err
		}
	}
	return "{" + strings.Join(items, ", ") + "}", nil
}

func cppNativeArrayIndexHelperName(length uint64) string {
	return "kir_native_array_at_" + strconv.FormatUint(length, 10)
}

func cppNativeArrayIndexHelper(name string, length uint64) string {
	// The exact extent in both the array reference and guard lets Koichiro
	// relate the guarded value to the declared C++ storage.
	return fmt.Sprintf(`template <typename T>
static inline T& %s(T (&items)[%d], std::uint64_t slot) noexcept {
  if (slot < %d) { return items[slot]; }
  else { kir_trap(); }
}
`, name, length, length)
}
