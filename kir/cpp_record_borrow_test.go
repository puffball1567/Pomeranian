package kir

import (
	"strings"
	"testing"
)

func TestCPPRecordBorrowBoundaries(t *testing.T) {
	typ := RecordType([]RecordField{{"cells", DynamicArrayType(TypeU32)}})
	v := Expression{Op: "variable", Name: "grid", Type: typ}
	plain := Function{Symbol: "at", Parameters: []Value{{Name: "grid", Type: typ, Ownership: OwnershipValue}}, Body: []Statement{{Op: "return", Value: &v}}}
	for _, tc := range []struct {
		name   string
		change func(*Module)
		want   OwnershipMode
	}{
		{"read", func(m *Module) {}, OwnershipBorrow},
		{"returned field", func(m *Module) {
			result := RecordType([]RecordField{{"grid", typ}})
			m.Functions[0].Result = result
			m.Functions[0].Body = []Statement{{Op: "return", Value: &Expression{
				Op: "record-new", Type: result, Arguments: []Expression{v},
			}}}
		}, OwnershipValue},
		{"published", func(m *Module) { m.Exports = []Export{{Symbol: "at"}} }, OwnershipValue},
		{"address", func(m *Module) {
			m.Functions = append(m.Functions, Function{Body: []Statement{{Value: &Expression{Op: "function-ref", Target: "at"}}}})
		}, OwnershipValue},
		{"field write", func(m *Module) {
			m.Functions[0].Body = []Statement{{Op: "if", Then: []Statement{{Op: "value-set", Name: "grid"}}}}
		}, OwnershipValue},
		{"unknown call", func(m *Module) { m.Functions[0].Body = []Statement{{Value: &Expression{Op: "call", Target: "other"}}} }, OwnershipValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := Module{Functions: []Function{plain}}
			tc.change(&m)
			if got := cppBorrowReadOnlyRecords(m).Functions[0].Parameters[0].Ownership; got != tc.want || plain.Parameters[0].Ownership != OwnershipValue {
				t.Fatal(got)
			}
		})
	}
	x := Expression{Op: "variable", Type: typ, Name: "local"}
	merge := Expression{Op: "record-merge", Type: typ, Arguments: []Expression{x}}
	if cppReturnSpread(merge, plain).Op != "variable" {
		t.Fatal("identity spread")
	}
	if cppReturnSpread(merge, Function{Body: []Statement{{Op: "defer"}}}).Op != "record-merge" {
		t.Fatal("deferred observer")
	}
	merge.Arguments = append(merge.Arguments, v)
	if cppReturnSpread(merge, plain).Op != "record-merge" {
		t.Fatal("multiple spread")
	}
}

func TestCPPArrayEditDestination(t *testing.T) {
	vector := DynamicArrayType(TypeU32)
	grid := RecordType([]RecordField{{"a", vector}, {"b", vector}})
	root := Expression{Op: "variable", Name: "x", Type: grid}
	first := Expression{Op: "record-field", Name: "a", Type: vector, Arguments: []Expression{root}}
	call := Expression{Op: "call", Type: TypeU32, Target: "compute"}
	edit := Expression{Op: "dynamic-append", Type: vector, Arguments: []Expression{first, call}}
	s := Statement{Op: "value-set", Name: "x", Type: grid, Path: []ValueStep{{Field: "a"}}, Value: &edit}
	bindings := map[string]string{"x": "l0"}
	fn := Function{Symbol: "compute", Result: TypeU32}
	for _, tc := range []struct {
		name       string
		field      string
		f          Function
		effect, ok bool
	}{
		{"direct", "a", fn, false, true}, {"other field", "b", fn, false, false},
		{"stateful", "a", fn, true, false}, {"throwing", "a", Function{Throws: true, Result: TypeU32}, false, false},
		{"foreign", "a", Function{ForeignCPP: &ForeignCPP{}, Result: TypeU32}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.Path[0].Field = tc.field
			out, err := emitCPPStagedAppend(s, Function{}, bindings, bindings, map[string]Function{"compute": tc.f}, map[string]bool{"compute": tc.effect}, "")
			if err != nil || strings.Contains(out, "l0.F0.push_back") != tc.ok {
				t.Fatal(out, err)
			}
		})
	}
}

func TestCPPArrayEditOperands(t *testing.T) {
	n := Expression{Op: "variable", Type: TypeI64, Name: "i"}
	flag := Expression{Op: "variable", Type: TypeBool, Name: "forward"}
	call := Expression{Op: "call", Type: TypeI64, Target: "unknown"}
	index := Expression{Op: "select", Type: TypeI64, Arguments: []Expression{flag, n, n}}
	values := Expression{Op: "variable", Name: "values", Type: DynamicArrayType(TypeI64)}
	read := Expression{Op: "dynamic-read", Type: dynamicArrayResult(TypeI64), Arguments: []Expression{values, index}}
	if !cppScalarBorrow(read) {
		t.Fatal("readonly conditional index copied its array")
	}
	for i := range index.Arguments {
		old := index.Arguments[i]
		index.Arguments[i] = call
		index.Arguments[i].Type = old.Type
		if cppScalarBorrow(read) {
			t.Fatalf("borrow across unknown call in conditional operand %d", i)
		}
		index.Arguments[i] = old
	}
	edit := RecordType([]RecordField{{"x", TypeI64}, {"y", TypeI64}})
	literal := Expression{Op: "record-new", Type: edit, Fields: []string{"x", "y"}, Arguments: []Expression{n, n}}
	if !cppStableEditArgument(literal, nil, nil) {
		t.Fatal("independent scalar fields")
	}
	literal.Arguments[1] = call
	if cppStableEditArgument(literal, nil, nil) {
		t.Fatal("unknown call inside literal")
	}
}
