package kir

import (
	"strings"
	"testing"
)

func cArrayAliasModule(mode string) Module {
	m := fixedArrayAliasModule(mode)
	frame := Type(`native-struct:Frame:[{"name":"data","type":"array:3:array:2:u32"}]`)
	row := Expression{Op: "native-struct-array-ref", Name: "data", Type: ArrayType(2, TypeU32),
		Arguments: []Expression{ownedVar("frame", frame), effectConstant(1)}}
	m.Functions[0].Body = []Statement{
		ownedDeclare("frame", Expression{Op: "native-struct-new", Type: frame}),
		ownedReturn(ownedCall("read_slot", TypeU32, row)),
	}
	return m
}

func TestCPPCArrayAliasTransport(t *testing.T) {
	for mode, suffix := range map[string]string{
		"c-array-ref": "&", "const-c-array-ref": "&",
		"c-array-pointer": "* const", "const-c-array-pointer": "* const",
		"c-array-rvalue": "&&", "const-c-array-rvalue": "&&",
	} {
		t.Run(mode, func(t *testing.T) {
			m := cArrayAliasModule(mode)
			typ := "std::type_identity_t<std::uint32_t[2]>"
			if strings.HasPrefix(mode, "const-") {
				typ = "const " + typ
				m.Functions[0].Body[0].ReadOnly = true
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
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{typ + suffix + " p0", "(l0).data[1]", "kir_array_at(T (&items)[2]", "@refcheck file"} {
				if !strings.Contains(string(cpp), want) {
					t.Fatalf("missing %q in emitted C++", want)
				}
			}
		})
	}
}

func TestCPPCArrayAliasRejections(t *testing.T) {
	for name, mutate := range map[string]func(*Module){
		"implicit std array": func(m *Module) { m.Functions[1].Parameters[0].CPPAlias = "lvalue" },
		"value argument":     func(m *Module) { m.Functions[1].Parameters[0].CPPAlias = "" },
		"std array source":   func(m *Module) { *m = fixedArrayAliasModule("c-array-pointer") },
		"scalar":             func(m *Module) { *m = aliasParameterModule("c-array-ref") },
		"readonly":           func(m *Module) { m.Functions[0].Body[0].ReadOnly = true },
		"wrong rank":         func(m *Module) { arg := &m.Functions[0].Body[1].Value.Arguments[0]; arg.Arguments = arg.Arguments[:1] },
		"out of bounds":      func(m *Module) { m.Functions[0].Body[1].Value.Arguments[0].Arguments[1] = effectConstant(3) },
		"fully indexed": func(m *Module) {
			arg := &m.Functions[0].Body[1].Value.Arguments[0]
			arg.Arguments = append(arg.Arguments, effectConstant(0))
		},
		"copy in branch": func(m *Module) {
			f := &m.Functions[1]
			copy := ownedDeclare("copy", ownedVar("slot", f.Parameters[0].Type))
			f.Body = append([]Statement{{Op: "block", Body: []Statement{copy}}}, f.Body...)
		},
		"overwrite": func(m *Module) {
			f := &m.Functions[1]
			value := Expression{Op: "array-new", Type: f.Parameters[0].Type, Arguments: []Expression{effectConstant(1), effectConstant(2)}}
			f.Body = append([]Statement{{Op: "assign", Name: "slot", Type: value.Type, Value: &value}}, f.Body...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := cArrayAliasModule("c-array-ref")
			mutate(&m)
			if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
				t.Fatal("invalid array storage reached C++")
			}
		})
	}
}

func TestCPPCArrayAliasContracts(t *testing.T) {
	m := cArrayAliasModule("c-array-ref")
	leaf := m.Functions[1]
	caller := leaf
	caller.Symbol = "caller"
	caller.Body = []Statement{ownedReturn(ownedCall(leaf.Symbol, TypeU32, ownedVar("slot", leaf.Parameters[0].Type)))}
	functions := map[string]Function{leaf.Symbol: leaf, caller.Symbol: caller}
	if !cppFixedStorageAnalysis(functions)(caller.Symbol) {
		t.Fatal("missing transitive fixed storage contract")
	}
	leaf.Body = []Statement{ownedReturn(ownedCall(caller.Symbol, TypeU32, ownedVar("slot", leaf.Parameters[0].Type)))}
	functions[leaf.Symbol] = leaf
	if cppFixedStorageAnalysis(functions)(caller.Symbol) {
		t.Fatal("recursive call justified its own storage contract")
	}
}

func TestCPPCArrayAliasLocalStorage(t *testing.T) {
	for _, tc := range []struct {
		mode            string
		readOnly, valid bool
	}{
		{"c-array-ref", false, true},
		{"c-array-pointer", false, true},
		{"c-array-ref", true, false},
		{"c-array-pointer", true, false},
		{"lvalue", false, false},
		{"pointer", false, false},
		{"", false, false},
	} {
		m := cArrayAliasModule("c-array-ref")
		entry := &m.Functions[0]
		call := entry.Body[1]
		source := call.Value.Arguments[0]
		local := ownedDeclare("selected", source)
		local.CPPAlias, local.ReadOnly = tc.mode, tc.readOnly
		call.Value.Arguments[0] = ownedVar(local.Name, source.Type)
		entry.Body = []Statement{entry.Body[0], local, call}
		cpp, err := EmitCPP(m)
		if (err == nil) != tc.valid || (len(cpp) > 0) != tc.valid {
			t.Errorf("local %q readOnly=%t, want accepted=%t, got %v", tc.mode, tc.readOnly, tc.valid, err)
		}
	}
}

func TestCPPCArrayAliasReturn(t *testing.T) {
	m := cArrayAliasModule("const-c-array-ref")
	f := &m.Functions[1]
	f.Result = f.Parameters[0].Type
	f.Body = []Statement{ownedReturn(ownedVar("slot", f.Result))}
	entry := &m.Functions[0]
	call := *entry.Body[1].Value
	call.Type = f.Result
	entry.Body[1] = ownedReturn(Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{call, effectConstant(0)}})
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "C array storage") {
		t.Fatalf("want C array value escape rejection, got %v", err)
	}
}
