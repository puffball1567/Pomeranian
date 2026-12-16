package kir

import (
	"strings"
	"testing"
)

func TestOwnedArrayLiteralMoveRange(t *testing.T) {
	box := OwnedScalarType(TypeU32)
	list := Expression{Op: "dynamic-new", Type: DynamicArrayType(box)}
	if text := emitCPPOwnedArrayLiteral(list, nil); text != cppType(list.Type)+"{}" {
		t.Fatal(text)
	}
	list.Arguments = []Expression{ownedVar("a", box), ownedNew(effectConstant(7))}
	text := emitCPPOwnedArrayLiteral(list, []string{"a", "Box(7)"})
	if !strings.Contains(text, "{std::move(a), Box(7)}") || strings.Count(text, "std::make_move_iterator") != 2 ||
		strings.Contains(text, "push_back") || strings.Contains(text, "reserve") {
		t.Fatal(text)
	}
	list.Arguments = []Expression{ownedCall("first", box), ownedNew(ownedCall("second", TypeU32))}
	text = emitCPPOwnedArrayLiteral(list, []string{"first()", "Box(second())"})
	if strings.Count(text, "first()") != 1 || strings.Count(text, "second()") != 1 ||
		!strings.Contains(text, "first();\n  auto kir_box_arg1 = Box(second());") {
		t.Fatal(text)
	}
}
