package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestBridgeGenericAliasMetadata(t *testing.T) {
	decl := &ast.TypeDecl{Alias: true, TypeParameters: []ast.TypeParameter{{Name: "T"}}}
	a := adapter{aliases: map[identity]*ast.TypeDecl{{}: decl}}
	leaf := ast.TypeRef{Name: "int64"}
	ref := ast.TypeRef{NativeNamed: true, GenericArguments: []ast.TypeRef{leaf}, LoweredType: &leaf}
	if typ, err := a.valueType(ref); err != nil || typ != kir.TypeI64 {
		t.Fatalf("checked alias: %s %v", typ, err)
	}
	for _, kind := range []string{"missing expansion", "arity", "identity", "shape", "depth"} {
		bad := ref
		switch kind {
		case "missing expansion":
			bad.LoweredType = nil
		case "arity":
			bad.GenericArguments = nil
		case "identity":
			bad.ResolvedDeclaration.Path = "missing"
		case "shape":
			bad.Pointee = &leaf
		case "depth":
			bad.LoweredType = &bad
		}
		if _, err := a.valueType(bad); err == nil {
			t.Fatal("accepted invalid metadata", kind)
		}
		if a.aliasDepth != 0 {
			t.Fatal("expansion depth leaked after error")
		}
	}
	for _, count := range []int{maxAliasExpansionDepth, maxAliasExpansionDepth + 1} {
		chain := leaf
		for i := 0; i < count; i++ {
			inner := chain
			chain = ref
			chain.LoweredType = &inner
		}
		_, err := a.valueType(chain)
		if (err == nil) != (count == maxAliasExpansionDepth) {
			t.Fatalf("depth %d: %v", count, err)
		}
	}
}

func TestBridgeMinMaxArrayEvaluation(t *testing.T) {
	// Nonconstant min/max is a call for fixed-array len/cap/range rules,
	// even when its operands contain arithmetic but no ordinary calls.
	value := kir.Expression{Op: "minmax", Type: kir.TypeI64, Operator: "min", Arguments: []kir.Expression{{Op: "variable", Name: "x", Type: kir.TypeI64}}}
	array := kir.Expression{Op: "array-new", Type: kir.ArrayType(1, kir.TypeI64), Arguments: []kir.Expression{value}}
	if !arrayContainsCall(array) {
		t.Fatal("runtime min/max incorrectly removed by array constantness")
	}
	array.Arguments[0] = kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	if arrayContainsCall(array) {
		t.Fatal("folded constant unnecessarily evaluates array")
	}
}
