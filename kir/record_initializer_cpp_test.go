package kir

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCPPRecordInitializerOrder(t *testing.T) {
	record := RecordType([]RecordField{{"a", TypeU32}, {"z", TypeU32}})
	init := Expression{Op: "record-new", Type: record, Fields: []string{"a", "z"},
		Arguments: []Expression{ownedCall("first", TypeU32), ownedCall("second", TypeU32)}}
	args := []string{"first()", "second()"}
	code := emitRecordExpression(init, args, true)
	if code != cppType(record)+"{first(), second()}" {
		t.Fatalf("expected direct initialization: %s", code)
	}
	init.Fields = []string{"z", "a"}
	code = emitRecordExpression(init, args, true)
	if !strings.Contains(code, "kir_value.F1 = first(); kir_value.F0 = second();") {
		t.Fatalf("reordered source evaluations: %s", code)
	}
	if !strings.Contains(emitRecordExpression(init, args, false), "var kir_value") {
		t.Fatal("C++ optimization reached the Go emitter")
	}
}

func TestCPPRecordInitializerStorage(t *testing.T) {
	for _, tc := range []struct {
		typ    Type
		direct bool
	}{
		{TypeBool, true},
		{TypeI8, true},
		{ArrayType(3, ArrayType(2, TypeU16)), true},
		{RecordType([]RecordField{{"data", ArrayType(2, TypeI64)}}), true},
		{TypeString, false},
		{ArrayType(2, TypeString), false},
		{RecordType([]RecordField{{"name", TypeString}}), false},
		{OwnedScalarType(TypeU32), false},
	} {
		if cppPlainRecordField(tc.typ) != tc.direct {
			t.Errorf("unexpected classification: %s", tc.typ)
		}
	}
}

func TestCPPRecordInitializerSequencing(t *testing.T) {
	typ := RecordType([]RecordField{{"a", TypeU32}, {"z", TypeU32}})
	init := Expression{Op: "record-new", Type: typ, Fields: []string{"a", "z"}, Arguments: []Expression{ownedCall("first", TypeU32), ownedCall("second", TypeU32)}}
	source := "// @koichiro file\n// @spatial file\n// @initcheck file\n// @refcheck file\n" + cppPrelude +
		cppScalarConstraintPrelude + emitCPPValueComparability(false, false, false) + emitCPPRecords([]Type{typ}) + `
int main() {
  std::uint32_t count = 0;
  const auto first = [&]() noexcept { return ++count; };
  const auto second = [&]() noexcept { return ++count; };
  const auto v = ` + emitRecordExpression(init, []string{"first()", "second()"}, true) + `;
  return v.F0 == 1 && v.F1 == 2 && count == 2 ? 0 : 1;
}
`
	checkCPPScalarSource(t, source)
	for _, compiler := range []string{"clang++", "g++"} {
		binary := buildStandaloneCPP(t, []byte(source), compiler, []string{"-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all"})
		if out, err := exec.Command(binary).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", compiler, err, out)
		}
	}
}
