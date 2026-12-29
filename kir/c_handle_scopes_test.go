package kir

import (
	"strings"
	"testing"
)

func TestCHandleScopes(t *testing.T) {
	owner := NativeObjectType("items.hpp", "items::Owner")
	functions := map[string]Function{
		"child": {Parameters: []Value{{Type: owner, Ownership: OwnershipBorrow}}, Result: owner,
			ForeignCPP: &ForeignCPP{CParentParameter: 1}},
		"close": {Parameters: []Value{{Type: owner, Ownership: OwnershipConsume}}, Result: TypeVoid,
			ForeignCPP: &ForeignCPP{CHandleRelease: true}},
		"transfer": {Parameters: []Value{{Type: owner, Ownership: OwnershipConsume}}, Result: TypeVoid},
	}
	call := func(target, arg string) *Expression {
		return &Expression{Op: "call", Target: target, Type: functions[target].Result,
			Arguments: []Expression{{Op: "variable", Name: arg, Type: owner}}}
	}
	child := Statement{Op: "declare", Name: "view", Value: call("child", "parent")}
	nested := Statement{Op: "declare", Name: "leaf", Value: call("child", "view")}
	closeChild := Statement{Op: "discard", Value: call("close", "view")}
	closeParent := Statement{Op: "discard", Value: call("close", "parent")}
	for _, tc := range []struct {
		name string
		body []Statement
		want string
	}{
		{"direct close", []Statement{child, closeChild, closeParent}, ""},
		{"scoped close", []Statement{{Op: "if", Then: []Statement{child}}, closeParent}, ""},
		{"conditional close", []Statement{child, {Op: "if", Then: []Statement{closeChild}}, closeParent}, "while dependent handle"},
		{"grandchild", []Statement{child, nested, closeChild}, "while dependent handle"},
		{"consume parent", []Statement{child, {Op: "discard", Value: call("transfer", "parent")}}, "while dependent handle"},
		{"consume child", []Statement{child, {Op: "discard", Value: call("transfer", "view")}}, "cannot escape"},
		{"return child", []Statement{{Op: "return", Value: call("child", "parent")}}, "direct local declaration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkCHandleScopes(tc.body, functions, nil)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
