package kir

import (
	"strings"
	"testing"
)

func ownedFallbackFunction(op, symbol string, payload, index Type) Function {
	list := DynamicArrayType(OwnedScalarType(payload))
	params := []Value{{Name: "xs", Type: list}, {Name: "index", Type: index}, {Name: "fallback", Type: payload}}
	read := Expression{Op: op, Type: payload, Arguments: []Expression{
		ownedVar("xs", list), ownedVar("index", index), ownedVar("fallback", payload),
	}}
	return Function{Name: symbol, Symbol: symbol, Parameters: params, Result: payload, Body: []Statement{ownedReturn(read)}}
}

func TestOwnedArrayFallbackContracts(t *testing.T) {
	for _, op := range []string{"sequence-read-or", "sequence-at-or"} {
		for _, payload := range []Type{TypeBool, TypeU8, TypeI64, TypeF64, TypeString} {
			f := ownedFallbackFunction(op, "choose", payload, TypeI64)
			m := ownedArrayModule()
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, payload, err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(got); err != nil {
				t.Fatal(err)
			}
			if InferOwnership(got).Functions[len(m.Functions)-1].Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("fallback must preserve the owner")
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:2] },
				func(e *Expression) { e.Arguments[1].Type = TypeBool },
				func(e *Expression) { e.Arguments[2].Type = OwnedScalarType(payload) },
				func(e *Expression) { e.Type = OwnedScalarType(payload) },
				func(e *Expression) { e.Op = "sequence-at"; e.Arguments = e.Arguments[:2] },
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if validateSequenceAccess(f, e) == nil {
					t.Fatal("invalid Box fallback accepted", e)
				}
			}
		}
	}
}

func TestOwnedArrayFallbackEffects(t *testing.T) {
	f := ownedFallbackFunction("sequence-at-or", "choose", TypeI64, TypeI64)
	e := f.Body[0].Value
	e.Arguments[2] = ownedCall("fallback_call", TypeI64)
	code := emitCPPSequenceAccess(*e, []string{"items", "position", "fallback_call()"})
	if strings.Count(code, "fallback_call()") != 1 || !strings.Contains(code, "const auto kir_index = position;") ||
		strings.Index(code, "position;") > strings.Index(code, "fallback_call()") {
		t.Fatal("the index must be captured before evaluating the fallback", code)
	}
	m := ownedArrayModule()
	pop := Expression{Op: "dynamic-box-pop", Type: dynamicArrayResult(TypeI64), Arguments: []Expression{e.Arguments[0]}}
	e.Arguments[2] = projectedField(pop, "value", TypeI64)
	m.Functions = append(m.Functions, f)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "ownership alias") {
		t.Fatalf("mutation during the receiver borrow must be rejected: %v", err)
	}
}

func TestOwnedArrayFallbackNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	m.Functions = append(m.Functions,
		ownedFallbackFunction("sequence-read-or", "ordinary", TypeI64, TypeI64),
		ownedFallbackFunction("sequence-at-or", "relative", TypeI64, TypeI64),
		ownedFallbackFunction("sequence-at-or", "wide", TypeI64, TypeU64),
		ownedFallbackFunction("sequence-at-or", "text", TypeString, TypeI8),
		ownedFallbackFunction("sequence-read-or", "boolean_value", TypeBool, TypeU8))
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	code = append(code, `
#include <cstdio>
int main() {
  std::vector<kir_owned_scalar<std::int64_t>> items;
  for (std::int64_t n = 0; n <= 32; ++n) {
    for (std::int64_t i = -34; i <= 34; ++i) {
      const auto at = i < 0 ? n + i : i;
      if (ordinary(items, i, -7) != (i >= 0 && i < n ? i : -7)) return 1;
      if (relative(items, i, -8) != (at >= 0 && at < n ? at : -8)) return 2;
    }
    if (wide(items, UINT64_MAX, -9) != -9 || relative(items, INT64_MIN, -10) != -10) return 3;
    items.emplace_back(n);
  }
  std::vector<kir_owned_scalar<std::string>> words;
  words.emplace_back(std::string(120, 'x'));
  const auto identity = words.front().borrow();
  auto saved = text(words, -1, "missing");
  words.front().write("changed");
  if (saved != std::string(120, 'x') || text(words, -2, "missing") != "missing") return 4;
  if (!identity.same(words.front().borrow())) return 5;
  std::vector<kir_owned_scalar<bool>> flags;
  flags.emplace_back(false);
  if (boolean_value(flags, 0, true) || !boolean_value(flags, 1, true)) return 6;
  std::puts("ok");
}
// @koichiro file
// @spatial
// @initcheck
`...)
	runForeignNativeMatrix(t, code, "", []byte("ok\n"))
}
