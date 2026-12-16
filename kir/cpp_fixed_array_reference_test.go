package kir

import (
	"strings"
	"testing"
)

func fixedArrayAliasModule(mode string) Module {
	m := aliasParameterModule(mode)
	row := ArrayType(2, TypeU32)
	literal := Expression{Op: "array-new", Type: row, Arguments: []Expression{effectConstant(7), effectConstant(8)}}
	grid := Expression{Op: "array-new", Type: ArrayType(1, row), Arguments: []Expression{literal}}
	selected := Expression{Op: "array-index", Type: row, Arguments: []Expression{ownedVar("grid", grid.Type), effectConstant(0)}}
	m.Functions[0].Body = []Statement{
		ownedDeclare("grid", grid),
		ownedReturn(ownedCall("read_slot", TypeU32, selected)),
	}
	m.Functions[1].Parameters[0].Type = row
	m.Functions[1].Body = []Statement{ownedReturn(Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("slot", row), effectConstant(1)}})}
	return m
}

func TestCPPFixedArrayAliasTransport(t *testing.T) {
	for mode, suffix := range map[string]string{
		"lvalue": "&", "const-lvalue": "&", "pointer": "* const", "const-pointer": "* const",
		"rvalue": "&&", "const-rvalue": "&&",
	} {
		t.Run(mode, func(t *testing.T) {
			m := fixedArrayAliasModule(mode)
			typ := cppType(m.Functions[1].Parameters[0].Type)
			if strings.HasPrefix(mode, "const-") {
				m.Functions[0].Body[0].ReadOnly = true
				typ = "const " + typ
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			cpp, err := EmitCPP(got)
			if err != nil || !strings.Contains(string(cpp), typ+suffix+" p0") || !strings.Contains(string(cpp), "(l0)[0]") || !got.NeedsSourceKoichiro() {
				t.Fatalf("missing direct row binding or gate: %v\n%s", err, cpp)
			}
		})
	}
}

func TestCPPFixedArrayAliasValidation(t *testing.T) {
	for _, mode := range []string{"lvalue", "pointer", "rvalue"} {
		m := fixedArrayAliasModule(mode)
		m.Functions[0].Body[0].ReadOnly = true
		if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
			t.Fatalf("read-only row accepted for %s", mode)
		}
	}
	m := fixedArrayAliasModule("const-lvalue")
	array := m.Functions[1].Parameters[0].Type
	write := Statement{Op: "array-set", Name: "slot", Type: array}
	index, value := effectConstant(0), effectConstant(9)
	write.Index, write.Value = &index, &value
	m.Functions[1].Body = append([]Statement{write}, m.Functions[1].Body...)
	if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
		t.Fatal("const write accepted")
	}
	m.Functions[1].Parameters[0].CPPAlias = "lvalue"
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	if cppAliasType(ArrayType(3, TypeString)) {
		t.Fatal("owning array admitted")
	}
	raw := Expression{Op: "native-struct-read", Name: "items", Type: array, Arguments: []Expression{ownedVar("cell", Type(`native-struct:Cell:[{"name":"items","type":"array:2:u32"}]`))}}
	if _, ok := cppAliasRoot(raw); ok {
		t.Fatal("inline C array accepted as std::array")
	}
}

func TestCPPFixedArrayAliasContract(t *testing.T) {
	m := fixedArrayAliasModule("lvalue")
	reader := m.Functions[1]
	unknown := func(string) bool { return false }
	if !cppPreservesFixedStorage(reader, unknown) {
		t.Fatal("missing fixed-storage proof")
	}
	for name, op := range map[string]Expression{
		"call":            ownedCall("other", TypeU32),
		"indirect":        {Op: "indirect-call", Type: TypeU32},
		"managed storage": ownedVar("text", TypeString),
	} {
		f := reader
		f.Body = []Statement{ownedReturn(op)}
		if cppPreservesFixedStorage(f, unknown) {
			t.Fatalf("unexpected storage proof for %s", name)
		}
	}
	cpp, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(cpp), "// @invalidates()\n[[maybe_unused]] static std::uint32_t read_slot(") {
		t.Fatalf("missing definition contract: %v", err)
	}
}
