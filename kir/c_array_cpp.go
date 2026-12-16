package kir

import (
	"fmt"
	"strings"
)

func cArrayMode(mode string) bool {
	switch mode {
	case "c-array-ref", "c-array-pointer", "c-array-rvalue", "const-c-array-ref", "const-c-array-pointer", "const-c-array-rvalue":
		return true
	}
	return false
}

// A type alias keeps all extents inside the object type, so & and * apply
// to the entire array, including when its first element is itself an array.
func cppAliasObjectType(t Type, mode string) string {
	if !cArrayMode(mode) {
		return cppType(t)
	}
	dimensions, leaf, _ := NativeStructArrayShape(t)
	var b strings.Builder
	b.WriteString("std::type_identity_t<" + cppType(leaf))
	for _, n := range dimensions {
		fmt.Fprintf(&b, "[%d]", n)
	}
	b.WriteByte('>')
	return b.String()
}
