package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeEnumBitAlgorithms(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		for _, op := range []string{"popcount", "countLeadingZeros", "countTrailingZeros", "countLeadingOnes", "countTrailingOnes", "bitWidth", "bitFloor", "hasSingleBit", "rotateLeft", "rotateRight", "reverseBits", "reverseBytes", "tryBitCeil"} {
			m := nativeEnumModule(base)
			f := &m.Functions[0]
			typ := f.Parameters[0].Type
			e := Expression{Op: "bit-count", Operator: op, Type: TypeI64, Arguments: []Expression{ownedVar("mode", typ)}}
			switch op {
			case "bitWidth", "bitFloor", "hasSingleBit":
				e.Op = "bit-shape"
				if op == "bitFloor" {
					e.Type = typ
				}
				if op == "hasSingleBit" {
					e.Type = TypeBool
				}
			case "rotateLeft", "rotateRight", "reverseBits", "reverseBytes":
				e.Op = "bit-transform"
				e.Type = typ
				if op == "rotateLeft" || op == "rotateRight" {
					f.Parameters = append(f.Parameters, Value{Name: "count", Type: TypeI64})
					e.Arguments = append(e.Arguments, ownedVar("count", TypeI64))
				}
			case "tryBitCeil":
				e.Op = "integer-bit-ceil-checked"
				e.Operator = ""
				e.Type = integerSafeResultType(typ)
			}
			f.Result = e.Type
			f.Body = []Statement{ownedReturn(e)}
			m.Functions[1].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(base, op, err)
			}
			n, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(n)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("enum bit transport", err)
			}
			code, err := EmitCPP(n)
			if err != nil || !strings.Contains(string(code), `#include "enums.hpp"`) {
				t.Fatal("enum bit native metadata", op, err)
			}
			validate := func(e Expression) error {
				switch e.Op {
				case "bit-count":
					return validateBitCount(e)
				case "bit-shape":
					return validateBitShape(e)
				case "bit-transform":
					return validateBitTransform(e)
				default:
					return validateIntegerAlignment(Function{}, e)
				}
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeString }, func(e *Expression) { e.Target = "metadata" }, func(e *Expression) { e.Name = "metadata" }, func(e *Expression) { e.Value = "metadata" }, func(e *Expression) { e.Intrinsic = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{typ} }, func(e *Expression) { e.Fields = []string{"bad"} },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&bad)
				if validate(bad) == nil {
					t.Fatal("invalid enum bit operation", base, op)
				}
			}
			if e.Type == typ || op == "tryBitCeil" {
				bad := e
				other := NativeEnumType("enums.hpp", "api::Other", base)
				bad.Type = other
				if op == "tryBitCeil" {
					bad.Type = integerSafeResultType(other)
				}
				if validate(bad) == nil {
					t.Fatal("enum result identity erased", op)
				}
			}
			if _, err := EmitGo(n, "generated"); err == nil {
				t.Fatal("native enum algorithm entered retained Go")
			}
		}
	}
}

func TestNativeEnumBitAlgorithmsKeepUnsafeProfilesClosed(t *testing.T) {
	typ := NativeEnumType("enums.hpp", "api::Mode", TypeU8)
	v := ownedVar("mode", typ)
	if validateBitShape(Expression{Op: "bit-shape", Operator: "bitCeil", Type: typ, Arguments: []Expression{v}}) == nil {
		t.Fatal("unchecked enum ceiling admitted")
	}
	for _, op := range []string{"integer-align-up", "integer-align-down", "integer-is-aligned"} {
		e := Expression{Op: op, Type: integerSafeResultType(typ), Arguments: []Expression{v, v}}
		if op == "integer-is-aligned" {
			e.Type = TypeBool
		}
		if validateIntegerAlignment(Function{}, e) == nil {
			t.Fatal("enum became an alignment integer")
		}
	}
	for _, count := range []Type{TypeBool, TypeF64, typ, OwnedScalarType(TypeI64)} {
		if validateBitTransform(Expression{Op: "bit-transform", Operator: "rotateLeft", Type: typ, Arguments: []Expression{v, ownedVar("n", count)}}) == nil {
			t.Fatal("noninteger enum rotation count", count)
		}
	}
}
