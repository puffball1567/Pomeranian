package kir

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestCPPRecordSignatureAliasesReuseNestedRecords(t *testing.T) {
	child := RecordType([]RecordField{{Name: "value", Type: TypeI64}})
	for range 7 {
		child = RecordType([]RecordField{{Name: "left", Type: child}, {Name: "right", Type: child}})
	}
	parent := RecordType([]RecordField{{Name: "left", Type: child}, {Name: "right", Type: child}})
	aliases, declarations := cppRecordSignatureAliases([]Function{{Result: parent}})
	name := strings.TrimPrefix(aliases[parent], "kir_records::")
	childName := aliases[child]
	want := "using " + name + " = " + cppRecordBaseName(parent) + "<" + childName + ", " + childName + ">;"
	if name == "" || childName == "" || !strings.Contains(declarations, want) {
		t.Fatalf("shared child expansion missing: %s", declarations)
	}
	if strings.Index(declarations, "using "+strings.TrimPrefix(childName, "kir_records::")+" =") >= strings.Index(declarations, want) {
		t.Fatal("child alias must precede its use")
	}
}

func TestGenericRecordSignaturesAndTransport(t *testing.T) {
	p := ParameterType("T")
	record := RecordType([]RecordField{{"value", p}})
	nested := RecordType([]RecordField{{"nested", record}, {"rows", ArrayType(2, record)}})
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "Copy", Symbol: "copy_record", Result: nested, TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "input", Type: nested}}, Body: []Statement{ownedReturn(ownedVar("input", nested))}}
		m := testRecordModule()
		m.Functions = append(m.Functions, f)
		data, _, err := Encode(m)
		if (err == nil) != (constraint != "any") {
			t.Fatal(constraint, err)
		}
		if constraint == "any" {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable generic record transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		eq := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{ownedVar("a", nested), ownedVar("b", nested)}}
		if !validBinaryForFunction(f, eq) {
			t.Fatal("proved recursive equality rejected", constraint)
		}
		f.TypeParameters[0].Constraint = "any"
		if validBinaryForFunction(f, eq) {
			t.Fatal("unproved recursive equality accepted")
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, leaf := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64)} {
		f.Result = RecordType([]RecordField{{"value", p}, {"other", leaf}})
		if genericCopyValueType(f, f.Result) {
			t.Fatal("ownership or unsupported leaf hidden in generic record", leaf)
		}
	}
}

func TestCPPStructuralRecordFamilies(t *testing.T) {
	p := ParameterType("T")
	generic := RecordType([]RecordField{{"a", p}, {"b", ArrayType(2, p)}})
	concrete := substituteType(generic, map[string]Type{"T": TypeI64})
	other := RecordType([]RecordField{{"a", TypeBool}, {"b", TypeString}})
	distinct := RecordType([]RecordField{{"a", TypeI64}, {"c", ArrayType(2, TypeI64)}})
	if cppRecordBaseName(generic) != cppRecordBaseName(concrete) || cppRecordBaseName(concrete) != cppRecordBaseName(other) || cppRecordBaseName(distinct) == cppRecordBaseName(concrete) {
		t.Fatal("record families must depend on exact canonical field names")
	}
	if cppRecordName(generic) == cppRecordName(concrete) || !strings.Contains(cppRecordName(generic), "<T, std::array<T, 2>>") {
		t.Fatal("record field types must remain template arguments")
	}
	m := testRecordModule()
	for i, typ := range []Type{generic, concrete, other, distinct} {
		f := Function{Name: "Copy" + string(rune('A'+i)), Symbol: "copy" + string(rune('a'+i)), Result: typ, Parameters: []Value{{Name: "a", Type: typ}}, Body: []Statement{ownedReturn(ownedVar("a", typ))}}
		if i == 0 {
			f.TypeParameters = []TypeParameter{{Name: "T", Constraint: "comparable"}}
		}
		m.Functions = append(m.Functions, f)
	}
	text := emitCPPRecords(moduleRecordTypes(m))
	base := strings.TrimPrefix(cppRecordBaseName(generic), "kir_records::")
	if strings.Count(text, "struct "+base+" {") != 1 {
		t.Fatal("a structural family must be emitted once")
	}
	if cppLibraryRecordName(concrete) == cppLibraryRecordName(other) || strings.Contains(cppLibraryType(concrete, "sample"), "<") {
		t.Fatal("public record ABI names changed to private template families")
	}
}

func TestCPPWideRecordDeclarationIncludesFieldNames(t *testing.T) {
	fields := make([]RecordField, 64)
	for i := range fields {
		fields[i] = RecordField{Name: fmt.Sprintf("item%02d", i), Type: TypeI64}
	}
	typ := RecordType(fields)
	m := testRecordModule()
	body := m.Functions[0].Body
	body[0].Type = typ
	body[1].Type, body[1].Fields = typ, []string{"item63"}
	body[2].Value = &Expression{Op: "call", Type: TypeI64, Target: "read_last", Arguments: []Expression{ownedVar("props", typ)}}
	m.Functions = append(m.Functions, Function{Name: "readLast", Symbol: "read_last", Result: TypeI64,
		Parameters: []Value{{Name: "values", Type: typ}},
		Body: []Statement{ownedReturn(Expression{Op: "record-field", Type: TypeI64, Name: "item63",
			Arguments: []Expression{ownedVar("values", typ)}})}})
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"template <\n  class kir_field0,\n", "kir_field0 F0{}; // item00", "kir_field63 F63{}; // item63",
		"using signature_record_0 = kir_records::", "kir_records::signature_record_0 p0"} {
		if !bytes.Contains(code, []byte(want)) {
			t.Fatalf("missing %q in record declaration", want)
		}
	}
	reference := []byte(`#include <array>
#include <cstdio>
int main() {
  std::array<long long, 64> values{};
  values[63] = 42;
  std::printf("%lld\n", values[63]);
}`)
	got, want := runExecutableSource(t, BackendCPP, code), runExecutableSource(t, BackendCPP, reference)
	if got != want || want != "42\n" {
		t.Fatalf("generated C++ returned %q, reference returned %q", got, want)
	}
}
