package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeTypeArgument(typ Type) ForeignTemplateArgument {
	return ForeignTemplateArgument{Kind: "type", Type: typ}
}

func TestNativeTemplateClassArguments(t *testing.T) {
	greater := NativeObjectTemplateType("functional", "std::greater", []ForeignTemplateArgument{nativeTypeArgument(TypeI64)})
	widget := NativeObjectType("widgets.hpp", "api::Widget")
	args := []ForeignTemplateArgument{nativeTypeArgument(greater), nativeTypeArgument(widget), nativeTypeArgument(NativeObjectTemplateType("functional", "std::less", []ForeignTemplateArgument{}))}
	m := nativeTemplateModule(args)
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"native_fixture::Counter<std::greater<std::int64_t>, api::Widget, std::less<>>", `#include "functional"`, `#include "widgets.hpp"`} {
		if !bytes.Contains(cpp, []byte(s)) {
			t.Fatalf("missing %q", s)
		}
	}
	if bytes.Contains(cpp, []byte("kir_native_owner<std::greater")) {
		t.Fatal("class argument emitted as a language owner")
	}
	// A class argument may itself nest six native class levels: eight Box levels in all.
	deep, levels := TypeI64, 0
	for levels < 10 {
		next := NativeObjectTemplateType("box.hpp", "api::Box", []ForeignTemplateArgument{nativeTypeArgument(deep)})
		if !isNativeObject(next) {
			break
		}
		deep, levels = next, levels+1
	}
	if levels != maxNativeTemplateNesting+2 {
		t.Fatal("native template nesting limit", levels)
	}
}

func TestNativeTemplateStandardDefaults(t *testing.T) {
	i64 := nativeTypeArgument(TypeI64)
	std := func(header, symbol string, args ...ForeignTemplateArgument) Type {
		return NativeObjectTemplateType(header, symbol, args)
	}
	deque := std("deque", "std::deque", i64)
	vector := std("vector", "std::vector", i64)
	less := std("functional", "std::less", i64)
	for _, c := range []struct{ short, long Type }{
		{std("stack", "std::stack", i64), std("stack", "std::stack", i64, nativeTypeArgument(deque))},
		{std("queue", "std::queue", i64), std("queue", "std::queue", i64, nativeTypeArgument(deque))},
		{std("map", "std::map", i64, i64), std("map", "std::map", i64, i64, nativeTypeArgument(less))},
		{std("set", "std::set", i64), std("set", "std::set", i64, nativeTypeArgument(less), nativeTypeArgument(std("memory", "std::allocator", i64)))},
		{vector, std("vector", "std::vector", i64, nativeTypeArgument(std("memory", "std::allocator", i64)))},
		{std("queue", "std::priority_queue", i64), std("queue", "std::priority_queue", i64, nativeTypeArgument(vector), nativeTypeArgument(less))},
		{std("unordered_map", "std::unordered_map", i64, i64), std("unordered_map", "std::unordered_map", i64, i64, nativeTypeArgument(std("functional", "std::hash", i64)), nativeTypeArgument(std("functional", "std::equal_to", i64)))},
	} {
		if c.short != c.long || c.short == "" {
			t.Fatalf("default arguments not merged: %s / %s", c.short, c.long)
		}
	}
	// Defaults only drop from the end, and only when equal.
	greater := std("functional", "std::greater", i64)
	if args, _ := NativeObjectTemplateInfo(std("map", "std::map", i64, i64, nativeTypeArgument(greater))); len(args) != 3 {
		t.Fatal("non-default comparator dropped")
	}
	if args, _ := NativeObjectTemplateInfo(std("queue", "std::priority_queue", i64, nativeTypeArgument(deque), nativeTypeArgument(less))); len(args) != 2 {
		t.Fatal("priority_queue comparator default for deque")
	}
	if args, _ := NativeObjectTemplateInfo(std("map", "std::map", i64, i64, nativeTypeArgument(std("map", "std::less", i64)))); len(args) != 3 {
		t.Fatal("default recognized under a different header identity")
	}
	long := `cpp-owned:{"header":"stack","symbol":"std::stack","templateSpecialization":[{"kind":"type","type":"i64"},{"kind":"type","type":` + string(mustJSONString(t, deque)) + `}]}`
	if isNativeObject(Type(long)) {
		t.Fatal("noncanonical defaulted descriptor accepted")
	}
	m := nativeTemplateModule(nil)
	stack := std("stack", "std::stack", i64)
	m.Functions[0].Result, m.Functions[0].ForeignCPP.Header, m.Functions[0].ForeignCPP.Symbol = stack, "stack", "std::stack"
	m.Functions = []Function{m.Functions[0], {Name: "result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("c", ownedCall("create", stack)), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"static_assert(std::is_same_v<std::stack<std::int64_t>, std::stack<std::int64_t, std::deque<std::int64_t>>>", `#include "deque"`} {
		if !strings.Contains(string(cpp), s) {
			t.Fatalf("missing %q", s)
		}
	}
}

func mustJSONString(t *testing.T, typ Type) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteByte('"')
	b.WriteString(strings.ReplaceAll(string(typ), `"`, `\"`))
	b.WriteByte('"')
	return b.Bytes()
}

func TestNativeTemplateMemberTypes(t *testing.T) {
	i64 := nativeTypeArgument(TypeI64)
	mapType := NativeObjectTemplateType("map", "std::map", []ForeignTemplateArgument{i64, i64})
	node := NativeObjectMemberType(mapType, "node_type")
	if node == "" || !isNativeObject(node) || !isNativeMemberType(node) || cppNativeObjectName(node) != "std::map<std::int64_t, std::int64_t>::node_type" {
		t.Fatal("member type identity", node)
	}
	if base, member, ok := NativeObjectMemberInfo(node); !ok || base != mapType || member != "node_type" {
		t.Fatal("member type info")
	}
	if NativeObjectMemberType(NativeObjectType("h.hpp", "api::Outer"), "Inner") != "" || NativeObjectMemberType(mapType, "node-type") != "" || NativeObjectMemberType(mapType, "") != "" {
		t.Fatal("invalid member type accepted")
	}
	if NativeObjectMemberType(node, "x") != Type(strings.Replace(string(node), `"node_type"`, `"node_type::x"`, 1)) {
		t.Fatal("chained member path")
	}
	contract := func(op, symbol string) *ForeignCPP {
		return &ForeignCPP{Header: "map", Symbol: symbol, ObjectOperation: op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Member type construction fixture."}
	}
	create := Function{Name: "Create", Symbol: "create", Result: node, ForeignCPP: contract("constructor", "std::map")}
	result := Function{Name: "result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("c", ownedCall("create", node)), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}
	m := Module{Version: Version, Name: "native", Memory: MemoryHosted, Entry: "result", Functions: []Function{create, result}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "kir_native_owner<std::map<std::int64_t, std::int64_t>::node_type>") {
		t.Fatal("member owner spelling")
	}
	for _, f := range []Function{
		{Name: "Empty", Symbol: "empty", Parameters: []Value{{Name: "self", Type: node}}, Result: TypeBool, ForeignCPP: contract("const-method", "empty")},
		{Name: "Extract", Symbol: "extract", Parameters: []Value{{Name: "self", Type: mapType, Ownership: OwnershipBorrowMut}, {Name: "k", Type: TypeI64}}, Result: node, ForeignCPP: contract("method", "extract")},
	} {
		bad := m
		bad.Functions = []Function{create, f, result}
		if err := Validate(bad); err == nil || !strings.Contains(err.Error(), "native member type") {
			t.Fatal("member type operation accepted", f.Name, err)
		}
	}
}
