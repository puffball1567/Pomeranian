package kir

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNativeStructArrayLengthContract(t *testing.T) {
	frame := Type(`native-struct:Frame:[{"name":"grid","type":"array:2:array:3:u16"}]`)
	receiver := Expression{Op: "variable", Type: frame, Name: "frame"}
	index := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	for _, test := range []struct {
		name    string
		typ     Type
		indices []Expression
		want    string
	}{
		{"outer extent", TypeI64, nil, ""},
		{"row extent", TypeI64, []Expression{index}, ""},
		{"fully indexed", TypeI64, []Expression{index, index}, "requires a remaining dimension"},
		{"wrong result type", TypeU64, nil, "requires a remaining dimension"},
		{"out-of-bounds row", TypeI64, []Expression{{Op: "constant", Type: TypeI64, Value: "2"}}, "out of bounds"},
	} {
		t.Run(test.name, func(t *testing.T) {
			expr := Expression{Op: "native-struct-array-length", Type: test.typ, Name: "grid",
				Arguments: append([]Expression{receiver}, test.indices...)}
			err := validateNativeStructExpression(expr)
			if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("wanted %q, got %v", test.want, err)
			}
		})
	}
}

func TestNativeStructArrayElementDefinitionsAndLimits(t *testing.T) {
	structWithMember := func(name string, member Type) Type {
		t.Helper()
		fields, err := json.Marshal([]RecordField{{Name: "items", Type: member}})
		if err != nil {
			t.Fatal(err)
		}
		return Type("native-struct:" + name + ":" + string(fields))
	}
	cell := structWithMember("Cell", ArrayType(128, TypeF32))
	matrix := ArrayType(2, ArrayType(16, cell))
	frame := structWithMember("Frame", matrix)
	if !isNativeStruct(frame) || !isArray(matrix) || !isArray(ArrayType(0, cell)) {
		t.Fatal("expected native members and standalone fixed array values")
	}
	excessRank := cell
	for range 9 {
		excessRank = ArrayType(1, excessRank)
	}
	for _, value := range []Type{ArrayType(33, cell), ArrayType(2, ArrayType(17, cell)), excessRank} {
		if isArray(value) {
			t.Fatalf("standalone native array exceeds the rank or storage limit: %s", value)
		}
	}
	for _, member := range []Type{ArrayType(33, cell), ArrayType(0, cell), ArrayType(2, TypeString)} {
		if isNativeStruct(structWithMember("Invalid", member)) {
			t.Fatalf("invalid member %s was accepted", member)
		}
	}
	size := Expression{Op: "layout-size", Type: TypeI64, TypeArguments: []Type{frame}}
	m := Module{Version: Version, Name: "layout", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{{Op: "return", Value: &size}},
	}}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	code := string(cpp)
	child := "struct " + cppNativeStructName(cell) + " {"
	parent := "struct " + cppNativeStructName(frame) + " {"
	if strings.Count(code, child) != 1 || strings.Index(code, child) >= strings.Index(code, parent) ||
		!strings.Contains(code, cppNativeStructName(cell)+" items[2][16];") ||
		!strings.Contains(code, "KIR requires IEEE binary32/binary64") {
		t.Fatal("expected the element definition and float guard before the native array is declared")
	}
}

func TestNativeStructArrayLowering(t *testing.T) {
	frame := Type(`native-struct:Frame:[{"name":"items","type":"array:3:u64"}]`)
	value := Expression{Op: "constant", Type: TypeU64, Value: "7"}
	init := Expression{Op: "native-struct-new", Type: frame, Fields: []string{"items"}, Arguments: []Expression{{
		Op: "array-new", Type: ArrayType(1, TypeU64), Arguments: []Expression{value},
	}}}
	receiver := Expression{Op: "variable", Name: "frame", Type: frame}
	index := Expression{Op: "variable", Name: "index", Type: TypeI64}
	read := Expression{Op: "native-struct-array-read", Type: TypeU64, Name: "items", Arguments: []Expression{receiver, index}}
	write := Expression{Op: "native-struct-array-write", Type: TypeVoid, Name: "items", Arguments: []Expression{receiver, index, value}}
	module := Module{Version: Version, Name: "arrays", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeU64, ExportC: true,
		Body: []Statement{
			{Op: "declare", Name: "frame", Type: frame, Value: &init},
			{Op: "declare", Name: "index", Type: TypeI64, Value: &Expression{Op: "constant", Type: TypeI64, Value: "2"}},
			{Op: "discard", Value: &write},
			{Op: "return", Value: &read},
		},
	}}}
	cpp, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"std::uint64_t items[3];", ".items = {", "if (slot < 3)", "kir_native_field_at_3_items((l0), static_cast<std::uint64_t>(l1))"} {
		if !strings.Contains(string(cpp), fragment) {
			t.Fatalf("missing C++ output %q", fragment)
		}
	}
	if strings.Contains(string(cpp), ".items = std::array") {
		t.Fatal("native array initialization became a managed array value")
	}

	original := module.Functions[0].Body
	for _, tc := range []struct {
		name    string
		change  func([]Statement)
		message string
	}{
		{"const receiver", func(body []Statement) { body[0].ReadOnly = true }, "mutable local"},
		{"constant out of bounds", func(body []Statement) {
			outside := Expression{Op: "constant", Type: TypeI64, Value: "3"}
			forged := write
			forged.Arguments = []Expression{receiver, outside, value}
			body[2].Value = &forged
		}, "out of bounds"},
		{"raw array value", func(body []Statement) {
			escape := Expression{Op: "native-struct-read", Type: ArrayType(3, TypeU64), Name: "items", Arguments: []Expression{receiver}}
			body[2].Value = &escape
		}, "named member"},
		{"comparison as compound operator", func(body []Statement) {
			forged := write
			forged.Operator = "=="
			body[2].Value = &forged
		}, "compound update requires"},
		{"negative compound shift", func(body []Statement) {
			forged := write
			forged.Operator = "<<"
			forged.Arguments = []Expression{receiver, index, {Op: "constant", Type: TypeI64, Value: "-1"}}
			body[2].Value = &forged
		}, "constant shift count must not be negative"},
		{"operator on array read", func(body []Statement) {
			forged := read
			forged.Operator = "+"
			body[3].Value = &forged
		}, "invalid native struct operation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := append([]Statement(nil), original...)
			tc.change(body)
			module.Functions[0].Body = body
			if err := Validate(module); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("expected %q, got %v", tc.message, err)
			}
		})
	}
}
