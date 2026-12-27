package kir

import (
	"bytes"
	"testing"
)

func TestCABIHeaderIdentity(t *testing.T) {
	m := targetModule(TargetCommon)
	one, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	m.Name = "relocated"
	m.Functions[0].Body[0].Value.Value = "99"
	same, err := EmitCABIHeader(m)
	if err != nil || !bytes.Equal(one, same) {
		t.Fatal("implementation changed public header", err)
	}
	m.Functions[0].ExportSymbol = "another_api"
	other, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(bytes.SplitN(one, []byte("\n"), 2)[0], bytes.SplitN(other, []byte("\n"), 2)[0]) {
		t.Fatal("different public APIs share include guard")
	}
	f := m.Functions[0]
	f.Symbol, f.Name, f.ExportSymbol = "helper", "helper", "helper_api"
	m.Functions = append(m.Functions, f)
	first, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	m.Functions[0], m.Functions[1] = m.Functions[1], m.Functions[0]
	second, err := EmitCABIHeader(m)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("declaration order changed public header", err)
	}
}

func TestCABIRecordFieldNames(t *testing.T) {
	for _, name := range []string{"enabled", "counter", "Flags"} {
		if !cABIStruct(NativeStructType("Sample", []RecordField{{Name: name, Type: TypeU8}})) {
			t.Fatalf("rejected C ABI field %q", name)
		}
	}
	for _, name := range []string{"restrict", "uint8_t", "UINT8_MAX", "INT_LEAST16_MIN", "SIZE_MAX"} {
		inner := NativeStructType("Inner", []RecordField{{Name: name, Type: TypeU8}})
		if cABIStruct(NativeStructType("Outer", []RecordField{{Name: "fields", Type: inner}})) {
			t.Fatalf("accepted C ABI field %q that conflicts with the header", name)
		}
		if cABIStruct(NativeStructType(name, []RecordField{{Name: "value", Type: TypeU8}})) {
			t.Fatalf("accepted C ABI struct name %q that conflicts with the header", name)
		}
	}
}
