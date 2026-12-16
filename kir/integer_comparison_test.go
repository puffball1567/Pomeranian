package kir

import "testing"

func TestIntegerPredicateValidation(t *testing.T) {
	a, b := Expression{Type: TypeI8}, Expression{Type: TypeU64}
	for op := range integerComparisons {
		e := Expression{Op: "integer-compare", Type: TypeBool, Operator: op, Arguments: []Expression{a, b}}
		if err := validateIntegerComparison(Function{}, e); err != nil {
			t.Fatal(err)
		}
	}
	rangeTest := Expression{Op: "integer-in-range", Type: TypeBool, TypeArguments: []Type{TypeU64}, Arguments: []Expression{a}}
	if err := validateIntegerComparison(Function{}, rangeTest); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Expression){
		func(e *Expression) { e.Name = "extra" },
		func(e *Expression) { e.Type = TypeI64 },
		func(e *Expression) { e.TypeArguments = nil },
		func(e *Expression) { e.TypeArguments = []Type{TypeBool} },
		func(e *Expression) { e.Arguments = []Expression{{Type: TypeBool}} },
		func(e *Expression) { e.Arguments = []Expression{a, b} },
		func(e *Expression) { e.Operator = "cmpLess" },
		func(e *Expression) {
			e.Op = "integer-compare"
			e.Arguments = []Expression{a, b}
			e.Operator = "cmpEqual"
		},
		func(e *Expression) {
			e.Op = "integer-compare"
			e.TypeArguments = nil
			e.Arguments = []Expression{a, b}
			e.Operator = "other"
		},
	} {
		e := rangeTest
		change(&e)
		if validateIntegerComparison(Function{}, e) == nil {
			t.Fatalf("invalid predicate accepted: %+v", e)
		}
	}
}
