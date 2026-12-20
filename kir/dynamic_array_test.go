package kir

import (
	"strings"
	"testing"
)

func TestDynamicArrayValidationAndEmission(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		typ := DynamicArrayType(element)
		if e, ok := DynamicArrayInfo(typ); !ok || e != element {
			t.Fatal("dynamic type", typ)
		}
		empty := Expression{Op: "dynamic-new", Type: typ}
		length := Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{empty}}
		m := Module{Version: Version, Name: "dynamic", Entry: "result", Memory: MemoryHosted, Functions: []Function{{Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{{Op: "return", Value: &length}}}}}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		code, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(code), "std::vector<") || !strings.Contains(string(code), "const auto& kir_dynamic_arg0") {
			t.Fatal("dynamic emission", err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("retained Go must reject dynamic KIR")
		}
		m.Memory = ""
		if err := Validate(m); err == nil {
			t.Fatal("missing hosted policy accepted")
		}
		for _, indexType := range []Type{TypeI8, TypeI64, TypeU8, TypeU64} {
			index := Expression{Op: "constant", Type: indexType, Value: "0"}
			e := Expression{Op: "dynamic-read", Type: dynamicArrayResult(element), Arguments: []Expression{empty, index}}
			if err := validateDynamicArray(e); err != nil {
				t.Fatal(err)
			}
			for _, invalid := range []Expression{
				{Op: "dynamic-read", Type: element, Arguments: e.Arguments},
				{Op: "dynamic-read", Type: e.Type, Arguments: []Expression{empty}},
				{Op: "dynamic-read", Type: e.Type, Arguments: []Expression{empty, {Type: TypeBool}}},
				{Op: "dynamic-read", Name: "bad", Type: e.Type, Arguments: e.Arguments},
				{Op: "dynamic-write", Type: dynamicArrayResult(typ), Arguments: []Expression{empty, index, {Type: TypeVoid}}},
				{Op: "dynamic-append", Type: typ, Arguments: []Expression{empty}},
			} {
				if err := validateDynamicArray(invalid); err == nil {
					t.Fatal("accepted invalid dynamic operation", invalid)
				}
			}
		}
	}
	for _, typ := range []Type{"dynamic:", "dynamic:const-int", "dynamic:void", "dynamic:dynamic:owned:i64", "dynamic:array:2:dynamic:owned:i64"} {
		if isDynamicArray(typ) || validFunctionType(typ, nil) {
			t.Fatal("invalid dynamic type accepted", typ)
		}
	}
}

func TestDynamicArraySignatureProfiles(t *testing.T) {
	for _, typ := range []Type{DynamicArrayType(TypeI64), ArrayType(0, DynamicArrayType(TypeI64)), RecordType([]RecordField{{"a", DynamicArrayType(TypeString)}}), FunctionType([]Type{DynamicArrayType(TypeF64)}, TypeVoid)} {
		zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
		m := Module{Version: Version, Name: "unused", Entry: "result", Memory: MemoryHosted, Functions: []Function{{Name: "Unused", Symbol: "unused", Result: TypeVoid, Parameters: []Value{{Name: "value", Type: typ}}}, {Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{{Op: "return", Value: &zero}}}}}
		if !moduleUsesDynamicArrays(m) || !typeUsesDynamicArrays(typ) {
			t.Fatal("signature traversal", typ)
		}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		m.Memory = ""
		if err := Validate(m); err == nil {
			t.Fatal("dead signature silently acquires a heap", typ)
		}
	}
	if !typeUsesStrings(DynamicArrayType(TypeString)) || !typeUsesFloating(DynamicArrayType(TypeF64)) {
		t.Fatal("recursive element profile missing")
	}
}

func TestDynamicArrayStaging(t *testing.T) {
	a := Expression{Op: "variable", Type: DynamicArrayType(TypeU32), Name: "a"}
	i := Expression{Op: "call", Type: TypeI64, Target: "index"}
	e := Expression{Op: "dynamic-read", Type: dynamicArrayResult(TypeU32), Arguments: []Expression{a, i}}
	code := emitCPPDynamicArray(e, []string{"input()", "index()"})
	if needsCPPSequencing(e, map[string]bool{"index": true}) || strings.Contains(code, "const auto& kir_dynamic_arg0") || strings.Index(code, "input()") >= strings.Index(code, "index()") || strings.Count(code, "input()") != 1 || strings.Count(code, "index()") != 1 {
		t.Fatal("snapshot/order", code)
	}
	e.Arguments[1] = Expression{Op: "constant", Type: TypeI64, Value: "0"}
	code = emitCPPDynamicArray(e, []string{"a", "0"})
	if !strings.HasPrefix(code, "kir_sequence_access<") || !strings.HasSuffix(code, "(a, 0, false)") ||
		!strings.Contains(cppSequenceAccessPrelude, "kir_sequence_access(const Range& input,") {
		t.Fatal("pure read should borrow the array through the checked accessor", code)
	}
	e.Arguments[0] = ownedCall("input", a.Type)
	code = emitCPPDynamicArray(e, []string{"input()", "0"})
	if !strings.Contains(code, "const auto& kir_dynamic_arg0 = input();") || strings.Count(code, "input()") != 1 {
		t.Fatal("temporary input must stay live through the read", code)
	}
}

func TestDynamicArrayCheckedSnapshotAccess(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeU32, TypeString} {
		array := DynamicArrayType(element)
		for _, op := range []string{"dynamic-read", "dynamic-write"} {
			e := Expression{Op: op, Type: dynamicArrayResult(element),
				Arguments: []Expression{ownedCall("input", array), ownedCall("index", TypeI64)}}
			args := []string{"input()", "index()"}
			if op == "dynamic-write" {
				e.Type = dynamicArrayResult(array)
				e.Arguments = append(e.Arguments, ownedCall("replacement", element))
				args = append(args, "replacement()")
			}
			code := emitCPPDynamicArray(e, args)
			guard := strings.Index(code, "kir_dynamic_in_range(kir_dynamic_arg0, kir_dynamic_arg1)")
			access := strings.Index(code, "kir_dynamic_arg0.at(static_cast<std::size_t>(kir_dynamic_arg1))")
			if guard < 0 || access <= guard || strings.Count(code, "index()") != 1 {
				t.Fatalf("%s of %s lost checked access: %s", op, element, code)
			}
		}
	}
}

func TestDynamicArrayConcatValidation(t *testing.T) {
	typ := DynamicArrayType(TypeI64)
	a := Expression{Op: "variable", Type: typ, Name: "a"}
	b := Expression{Op: "variable", Type: typ, Name: "b"}
	concat := Expression{Op: "dynamic-concat", Type: typ, Arguments: []Expression{a, b}}
	if err := validateDynamicArray(concat); err != nil {
		t.Fatalf("valid dynamic concat rejected: %v", err)
	}
	if emitted := emitCPPDynamicArray(concat, []string{"left", "right"}); !strings.Contains(emitted, "const auto& kir_concat_part0 = left; const auto& kir_concat_part1 = right;") || !strings.Contains(emitted, ".insert(kir_concat_result.end()") {
		t.Fatalf("dynamic concat staging/emission is incorrect: %s", emitted)
	}
	for _, invalid := range []Expression{
		{Op: "dynamic-concat", Type: typ, Arguments: []Expression{a}},
		{Op: "dynamic-concat", Type: typ, Arguments: []Expression{a, {Op: "variable", Type: DynamicArrayType(TypeBool), Name: "flags"}}},
		{Op: "dynamic-concat", Type: typ, Arguments: append([]Expression{a}, make([]Expression, 64)...)},
	} {
		if err := validateDynamicArray(invalid); err == nil {
			t.Fatalf("invalid dynamic concat accepted: %+v", invalid)
		}
	}
}
