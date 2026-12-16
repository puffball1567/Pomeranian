package kir

import (
	"strings"
	"testing"
)

func scalarValueCases() map[Type]bool {
	return map[Type]bool{
		TypeU8: true, TypeU32: true, TypeI64: true, TypeBool: true, TypeF32: true, TypeF64: true,
		ArrayType(2, TypeU8):                   true,
		integerSafeResultType(TypeU32):         true,
		mixedPathType():                        true,
		TypeString:                             false,
		OwnedScalarType(TypeU32):               false,
		ArrayType(2, ArrayType(3, TypeString)): false,
		RecordType([]RecordField{{"data", ArrayType(2, TypeString)}}): false,
		RecordType([]RecordField{{"data", OwnedScalarType(TypeU32)}}): false,
	}
}

func TestCPPScalarMixedWrite(t *testing.T) {
	module := func() Module {
		typ := mixedPathType()
		path := mixedPath(effectConstant(1), effectConstant(0))
		write := Statement{Op: "value-update", Operator: "+", Name: "page", Type: typ,
			Path: path, Value: ptrExpression(ownedVar("alias", TypeU32))}
		row := pathRead(ownedVar("page", typ), path[:3])
		read := pathRead(ownedVar("copy", row.Type), path[3:])
		return scalarPair(Statement{Op: "declare", Name: "page", Type: typ}, write,
			ownedDeclare("copy", row), scalarDelete("alias"), scalarDelete("other"), ownedReturn(read))
	}
	raw, _, err := Encode(module())
	if err != nil {
		t.Fatal(err)
	}
	m, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	code := string(out)
	copyAt := strings.Index(code, "l4 = static_cast<std::array<")
	releaseAt := strings.LastIndex(code, "delete l1;")
	if copyAt < 0 || releaseAt <= copyAt || !strings.Contains(code[releaseAt:], "(l4)[") {
		t.Fatal("expected a row copy, delete, then a read from the copy")
	}
	for name, edit := range map[string]func([]Statement){
		"missing field":     func(b []Statement) { b[4].Path[2].Field = "missing" },
		"past end":          func(b []Statement) { b[4].Path[3] = pathIndex(effectConstant(2)) },
		"local alias":       func(b []Statement) { b[5].CPPAlias = "lvalue" },
		"read after delete": func(b []Statement) { b[4], b[6] = b[6], b[4] },
		"missing delete":    func(b []Statement) { b[6] = b[4] },
	} {
		t.Run(name, func(t *testing.T) {
			bad := module()
			edit(bad.Functions[0].Body)
			if out, err := EmitCPP(bad); err == nil || len(out) != 0 {
				t.Fatal("invalid mixed write produced C++")
			}
		})
	}
}

func TestCPPScalarWriteInputs(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	unsafeRoot := RecordType([]RecordField{{"page", mixedPathType()}, {"other", TypeString}})
	for _, op := range []string{"record-set", "value-set", "value-update", "array-set", "array-update"} {
		root := unsafeRoot
		if op == "array-set" || op == "array-update" {
			root = ArrayType(2, unsafeRoot)
		}
		if flow.check(Statement{Op: op, Type: root}, nil) == nil {
			t.Errorf("%s accepted a non-scalar sibling", op)
		}
	}

	call := ownedCall("read", TypeU32)
	safe := effectConstant(0)
	for _, tc := range []struct {
		name string
		path []ValueStep
		rhs  Expression
	}{
		{"outer index", mixedPath(call, safe), safe},
		{"inner index", mixedPath(safe, call), safe},
		{"right-hand side", mixedPath(safe, safe), call},
	} {
		for _, op := range []string{"value-set", "value-update"} {
			write := Statement{Op: op, Type: mixedPathType(), Path: tc.path, Value: &tc.rhs}
			for _, callee := range []Function{{}, {Throws: true}, {ForeignCPP: &ForeignCPP{}}} {
				err := flow.check(write, map[string]Function{"read": callee})
				if (err != nil) != (callee.Throws || callee.ForeignCPP != nil) {
					t.Errorf("%s call in %s (throws=%t, foreign=%t): %v", op, tc.name, callee.Throws, callee.ForeignCPP != nil, err)
				}
			}
		}
	}
}

func TestCPPScalarRowRead(t *testing.T) {
	row := ArrayType(2, TypeU32)
	grid := ownedVar("grid", ArrayType(2, row))
	for _, index := range []Expression{effectConstant(1), ownedVar("index", TypeU32), ownedCall("next", TypeU32)} {
		read := pathRead(grid, []ValueStep{pathIndex(index)})
		code := emitCPPArray(read, []string{"grid", "selector"})
		if strings.Count(code, "selector") != 1 || strings.Contains(code, "auto&&") != (index.Op == "call") {
			t.Errorf("unexpected index evaluation for %s: %s", index.Op, code)
		}
		if strings.Contains(code, "kir_array_at") != (index.Op != "constant") {
			t.Errorf("unexpected bounds check for %s: %s", index.Op, code)
		}
	}
}

func TestCPPScalarNestedCopies(t *testing.T) {
	row := ArrayType(2, TypeU32)
	grid := ownedVar("grid", ArrayType(2, ArrayType(2, row)))
	index := ownedVar("index", TypeU32)
	names := map[string]string{"grid": "grid", "index": "idx", "page": "page"}
	for _, read := range []Expression{
		nestedArrayRead(grid, index, effectConstant(1)),
		pathRead(ownedVar("page", mixedPathType()), mixedPath(index, effectConstant(0))[:3]),
	} {
		code, err := emitCPPExpression(read, names, nil)
		if err != nil || !strings.HasPrefix(code, "static_cast<"+cppType(row)+">(") ||
			strings.Count(code, "kir_array_at(") != 1 || strings.Count(code, "idx") != 1 {
			t.Fatalf("expected a checked row copy: %v %s", err, code)
		}
	}
	text := ArrayType(2, TypeString)
	stringsGrid := ownedVar("grid", ArrayType(2, text))
	read := nestedArrayRead(stringsGrid, effectConstant(0))
	code, err := emitCPPExpression(read, names, nil)
	if err != nil || !strings.Contains(code, "auto&& kir_array") {
		t.Fatalf("non-scalar row lost its evaluation scope: %v %s", err, code)
	}
}
