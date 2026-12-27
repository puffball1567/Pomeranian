package kir

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestNestedRecordTable(t *testing.T) {
	typ := RecordType([]RecordField{{"x", TypeI32}})
	for range 7 {
		typ = RecordType([]RecordField{{"a", typ}, {"b", typ}})
	}
	if len(typ) > 16384 {
		t.Fatal("record growth", len(typ))
	}
	m := testRecordModule()
	m.Functions[0].Body = append([]Statement{{Op: "declare", Name: "tree", Type: typ}}, m.Functions[0].Body...)
	raw, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"record:#0"`)) || m.Functions[0].Body[0].Type != typ {
		t.Fatal("expected an interned copy")
	}
	got, err := Decode(raw)
	if err != nil || got.Functions[0].Body[0].Type != typ {
		t.Fatal("round trip", err)
	}
	for _, bad := range []string{"record:#1", "record:#00", "record:#-1"} {
		if _, err := Decode(bytes.Replace(raw, []byte("record:#0"), []byte(bad), 1)); err == nil {
			t.Fatal("accepted invalid reference", bad)
		}
	}
	for _, bad := range []Type{"record:!", "record:!name:99:i32", "record:!a:-1:x", "record:!x:3:i32", "record:!x:0:"} {
		if _, ok := RecordInfo(bad); ok {
			t.Fatal("malformed", bad)
		}
	}
	legacy, _ := json.Marshal([]RecordField{{"field", typ}})
	legacyType := Type("record:" + string(legacy))
	if _, ok := RecordInfo(legacyType); !ok {
		t.Fatal("legacy inline layout")
	}
	if err := validateRecordMerge(Expression{Type: legacyType, Arguments: []Expression{{Type: legacyType}}}); err != nil {
		t.Fatal("legacy inline spread", err)
	}
}

func TestLargeArrayWireTypes(t *testing.T) {
	typ := RecordType([]RecordField{{"x", TypeI32}})
	for range 6 {
		typ = RecordType([]RecordField{{"a", typ}, {"b", typ}})
	}
	array := ArrayType(2, typ)
	m := testRecordModule()
	m.Functions = append(m.Functions, Function{
		Name: "same", Symbol: "same", Parameters: []Value{{Name: "value", Type: array}}, Result: array,
		Body: []Statement{{Op: "return", Value: &Expression{Op: "variable", Name: "value", Type: array}}},
	}, Function{
		Name: "size", Symbol: "size", Result: TypeI64,
		Body: []Statement{{Op: "return", Value: &Expression{Op: "layout-size", Type: TypeI64, TypeArguments: []Type{array}}}},
	})
	raw, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(raw, []byte(`"type:#0"`)) != 4 || bytes.Count(raw, []byte(`"array:2:record:!`)) != 1 {
		t.Fatalf("array not interned across signature, body and type arguments")
	}
	got, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []Type{m.Functions[1].Parameters[0].Type, got.Functions[1].Result,
		got.Functions[1].Body[0].Value.Type, got.Functions[2].Body[0].Value.TypeArguments[0]} {
		if check != array {
			t.Fatal("array type changed across transport")
		}
	}
	again, _, err := Encode(got)
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatal("unstable type transport", err)
	}
	for _, bad := range []string{"type:#1", "type:#00", "type:#-1", "record:#0"} {
		if _, err := Decode(bytes.Replace(raw, []byte(`"type:#0"`), []byte(`"`+bad+`"`), 1)); err == nil {
			t.Fatalf("accepted invalid %q", bad)
		}
	}
	for _, invalid := range []string{
		`{"types":["type:#0"]}`,
		`{"types":["record:#0"]}`,
	} {
		if err := json.Unmarshal([]byte(invalid), new(Module)); err == nil {
			t.Fatalf("accepted chained definition %s", invalid)
		}
	}
}
