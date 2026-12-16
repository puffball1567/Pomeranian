package kir

import (
	"strings"
	"testing"
)

func TestCPPValueScalarPaths(t *testing.T) {
	root := ownedVar("data", mixedPathType())
	names := map[string]string{"data": "obj", "i": "row"}
	path := mixedPath(ownedVar("i", TypeU32), effectConstant(1))
	read, err := emitCPPExpression(pathRead(root, path), names, nil)
	if err != nil || read != "static_cast<std::uint32_t>(((kir_array_at((obj).F0, row)).F0)[1LL])" {
		t.Fatalf("mixed scalar read: %s %v", read, err)
	}
	next := ownedCall("next", TypeU32)
	functions := map[string]Function{"next": {Symbol: "next", Result: TypeU32}}
	s := Statement{Op: "value-set", Type: root.Type, Name: "data", Path: path, Value: &next}
	write, err := emitCPPValueWrite(s, names, functions, nil)
	if err != nil || strings.Count(write, "kir_selector1 = row;") != 1 || strings.Count(write, "next()") != 1 ||
		strings.Index(write, "kir_selector1 = row;") > strings.Index(write, "next()") || strings.Contains(write, "kir_selector3") {
		t.Fatalf("selector snapshot: %s %v", write, err)
	}
	read, err = emitCPPExpression(pathRead(root, mixedPath(next, next)), names, functions)
	if err != nil || strings.Count(read, "next()") != 2 || !strings.Contains(read, "kir_selector1 = next(); auto kir_selector3 = next();") {
		t.Fatalf("effectful selectors: %s %v", read, err)
	}
}
