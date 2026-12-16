package kir

import (
	"strings"
	"testing"
)

func ownedBufferModule() Module {
	m := ownedArrayModule()
	list := DynamicArrayType(OwnedScalarType(TypeI64))
	a, b := ownedVar("a", list), ownedVar("b", list)
	swap := Expression{Op: "dynamic-box-swap-storage", Type: TypeVoid, Arguments: []Expression{a, b}}
	empty := Expression{Op: "dynamic-box-empty", Type: TypeBool, Arguments: []Expression{a}}
	m.Functions = append(m.Functions,
		Function{Name: "Buffers", Symbol: "swap_buffers", Result: TypeVoid,
			Parameters: []Value{{Name: "a", Type: list}, {Name: "b", Type: list}},
			Body:       []Statement{ownedDiscard(swap)}},
		Function{Name: "Empty", Symbol: "is_empty", Result: TypeBool,
			Parameters: []Value{{Name: "a", Type: list}}, Body: []Statement{ownedReturn(empty)}})
	return m
}

func TestOwnedArrayBufferContracts(t *testing.T) {
	data, _, err := Encode(ownedBufferModule())
	if err != nil {
		t.Fatal(err)
	}
	m, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	fs := InferOwnership(m).Functions
	swap, empty := fs[len(fs)-2], fs[len(fs)-1]
	for _, p := range swap.Parameters {
		if p.Ownership != OwnershipBorrowMut {
			t.Fatalf("swap must mutably borrow %s", p.Name)
		}
	}
	if empty.Parameters[0].Ownership != OwnershipBorrow {
		t.Fatal("empty must borrow read-only")
	}
	for _, f := range []Function{swap, empty} {
		e := *f.Body[0].Value
		for _, edit := range []func(*Expression){
			func(v *Expression) { v.Type = TypeI64 },
			func(v *Expression) { v.Arguments = nil },
			func(v *Expression) { v.Arguments[0].Type = DynamicArrayType(TypeI64) },
			func(v *Expression) { v.Arguments = append(v.Arguments, e.Arguments[0]) },
		} {
			v := e
			v.Arguments = append([]Expression(nil), e.Arguments...)
			edit(&v)
			if err := validateOwnedArrayAccess(v); err == nil {
				t.Fatalf("malformed %s accepted", e.Op)
			}
		}
	}
	code, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "(p0).swap(p1)") || !strings.Contains(string(code), "(p0).empty()") {
		t.Fatalf("missing direct vector operations: %v", err)
	}
}

func TestOwnedArrayBufferNativeSafety(t *testing.T) {
	code, err := EmitCPP(ownedBufferModule())
	if err != nil {
		t.Fatal(err)
	}
	code = append(code, `
#include <cstdio>
int main() {
  using List = std::vector<kir_owned_scalar<std::int64_t>>;
  List a, b;
  a.reserve(5);
  b.reserve(11);
  a.emplace_back(17);
  const auto owner = a.front().borrow();
  const auto ca = a.capacity(), cb = b.capacity();
  if (is_empty(a) || !is_empty(b)) return 1;
  swap_buffers(a, b);
  if (!is_empty(a) || b.size() != 1 || a.capacity() != cb || b.capacity() != ca) return 2;
  if (!owner.same(b.front().borrow())) return 3;
  a.emplace_back(42);
  const auto other = a.front().borrow();
  swap_buffers(a, b);
  if (!owner.same(a.front().borrow()) || !other.same(b.front().borrow())) return 4;
  if (a.front().read() != 17 || b.front().read() != 42) return 5;
  std::puts("ok");
}
// @koichiro file
// @spatial
// @initcheck
`...)
	runForeignNativeMatrix(t, code, "", []byte("ok\n"))
}

func TestCPPScalarArrayRangeOperands(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	a := ownedVar("a", DynamicArrayType(OwnedScalarType(TypeI64)))
	b := ownedVar("b", a.Type)
	word := ownedVar("word", TypeI64)
	calls := map[string]Function{"position": {Throws: true}}
	index := ownedCall("position", TypeI64)
	for _, e := range []Expression{
		{Op: "dynamic-box-empty", Type: TypeBool, Arguments: []Expression{a}},
		{Op: "dynamic-box-swap-storage", Type: TypeVoid, Arguments: []Expression{a, b}},
		{Op: "dynamic-box-transfer-range", Type: TypeBool, Arguments: []Expression{a, b, word, word}},
		{Op: "dynamic-box-copy-within", Type: TypeI64, Arguments: []Expression{a, word, word}},
	} {
		if err := flow.check(ownedDiscard(e), calls); err != nil {
			t.Errorf("%s rejected: %v", e.Op, err)
		}
	}
	for _, e := range []Expression{
		{Op: "dynamic-box-empty", Type: TypeBool, Arguments: []Expression{ownedCall("make", a.Type)}},
		{Op: "dynamic-box-swap-storage", Type: TypeVoid, Arguments: []Expression{a, ownedCall("make", a.Type)}},
		{Op: "dynamic-box-transfer-all", Type: TypeBool, Arguments: []Expression{ownedCall("make", a.Type), b}},
		{Op: "dynamic-box-transfer-range", Type: TypeBool, Arguments: []Expression{a, b, word, index}},
		{Op: "dynamic-box-exchange", Type: TypeBool, Arguments: []Expression{a, b, index, word}},
		{Op: "dynamic-box-copy-within", Type: TypeI64, Arguments: []Expression{a, word, index}},
		{Op: "dynamic-box-fill", Type: TypeI64, Arguments: []Expression{a, index}},
		{Op: "dynamic-box-extract-range", Type: a.Type, Arguments: []Expression{a, word}},
	} {
		if flow.check(ownedDiscard(e), calls) == nil {
			t.Errorf("unverified operand accepted for %s", e.Op)
		}
	}
}
