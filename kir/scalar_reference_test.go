package kir

import (
	"strings"
	"testing"
)

func scalarRefNew(owner Expression) Expression {
	element, _ := ownedScalarElement(owner.Type)
	return Expression{Op: "ref-new", Type: ScalarRefType(element), Arguments: []Expression{owner}}
}
func scalarRefDeclaration(name string, value Expression) Statement {
	s := ownedDeclare(name, value)
	s.ReadOnly = true
	return s
}
func scalarReferenceModule() Module {
	m := ownedBorrowModule()
	x := ownedVar("x", OwnedScalarType(TypeU32))
	r := ownedVar("r", ScalarRefType(TypeU32))
	read := Expression{Op: "ref-read", Type: scalarRefReadType(TypeU32), Arguments: []Expression{r}}
	value := Expression{Op: "record-field", Type: TypeU32, Name: "value", Arguments: []Expression{read}}
	f := &m.Functions[3]
	f.Body = []Statement{f.Body[0], scalarRefDeclaration("r", scalarRefNew(x)), ownedReturn(value)}
	return m
}

func TestScalarReferencePreludeWithoutOwner(t *testing.T) {
	empty := Expression{Op: "ref-nil", Type: ScalarRefType(TypeU32)}
	present := Expression{Op: "ref-has", Type: TypeBool, Arguments: []Expression{ownedVar("view", empty.Type)}}
	m := Module{Version: Version, Name: "nullable", Memory: MemoryHosted, Entry: "entry",
		Functions: []Function{{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeBool,
			Body: []Statement{scalarRefDeclaration("view", empty), ownedReturn(present)}}}}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(code), "class kir_scalar_ref") || strings.Contains(string(code), "class kir_owned_scalar") {
		t.Fatal("a nullable reference without a Box requires only the reference type")
	}
}

func TestScalarReferenceValidation(t *testing.T) {
	m := scalarReferenceModule()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(m, "generated"); err == nil || !strings.Contains(err.Error(), "references currently require C++") {
		t.Fatal("unexpected Go reference lowering:", err)
	}
	ref := ScalarRefType(TypeU32)
	if validArrayElementType(ref) || functionValueSlot(ref) || libraryValue(ref) || isRecord(RecordType([]RecordField{{Name: "r", Type: ref}})) {
		t.Fatal("reference escaped into untracked storage")
	}
	// Only a nested scope holds the observer, so writes and transfers after
	// that scope must be accepted, without last-use or runtime bookkeeping.
	f := &m.Functions[3]
	observe := f.Body[1]
	f.Body = []Statement{f.Body[0], {Op: "block", Body: []Statement{observe}}, ownedDiscard(ownedCall("forward", TypeVoid, ownedVar("x", OwnedScalarType(TypeU32)))), ownedReturn(ownedRead(ownedVar("x", OwnedScalarType(TypeU32))))}
	if err := Validate(m); err != nil {
		t.Fatal("lexical reference failed to end:", err)
	}
}

func TestScalarReferenceRejectsLifetimeViolations(t *testing.T) {
	owner, ref := OwnedScalarType(TypeU32), ScalarRefType(TypeU32)
	x, r := ownedVar("x", owner), ownedVar("r", ref)
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	for _, c := range []struct {
		name, want string
		edit       func(*Module)
	}{
		{"write observed owner", "live read-only reference", func(m *Module) {
			m.Functions[3].Body[2] = ownedDiscard(ownedWrite(x, one))
			m.Functions[3].Body = append(m.Functions[3].Body, ownedReturn(one))
		}},
		{"mutably call observed owner", "live read-only reference", func(m *Module) {
			m.Functions[3].Body[2] = ownedDiscard(ownedCall("forward", TypeVoid, x))
			m.Functions[3].Body = append(m.Functions[3].Body, ownedReturn(one))
		}},
		{"move observed owner", "live read-only reference", func(m *Module) {
			f := &m.Functions[3]
			f.Body = append(f.Body[:2], ownedDeclare("y", x), ownedReturn(one))
		}},
		{"replace observed owner", "live read-only reference", func(m *Module) {
			f := &m.Functions[3]
			f.Body = append(f.Body[:2], ownedAssign("x", ownedNew(one)), ownedReturn(one))
		}},
		{"return observed owner", "live read-only reference", func(m *Module) {
			f := m.Functions[3]
			f.Body = append([]Statement(nil), f.Body...)
			f.Name = "Bad"
			f.Symbol = "bad"
			f.ExportC = false
			f.Result = owner
			f.Body[2] = ownedReturn(x)
			m.Functions = append(m.Functions, f)
		}},
		{"escape reference result", "borrowed references cannot escape", func(m *Module) {
			m.Functions[0].Result = ref
			m.Functions[0].Body = []Statement{ownedReturn(scalarRefNew(ownedVar("p", owner)))}
		}},
		{"uninitialized reference", "initialized read-only", func(m *Module) { m.Functions[3].Body[1].Value = nil }},
		{"writable reference binding", "initialized read-only", func(m *Module) { m.Functions[3].Body[1].ReadOnly = false }},
		{"reference rebinding", "Ref rebinding", func(m *Module) {
			f := &m.Functions[3]
			f.Body = append(f.Body[:2], ownedAssign("r", Expression{Op: "ref-nil", Type: ref}), ownedReturn(one))
		}},
		{"temporary owner", "Box variable", func(m *Module) { m.Functions[3].Body[1] = scalarRefDeclaration("r", scalarRefNew(ownedNew(one))) }},
		{"moved origin", "used after consume", func(m *Module) {
			f := &m.Functions[3]
			f.Body = append(f.Body[:1], ownedDeclare("y", x), f.Body[1], ownedReturn(one))
		}},
		{"bad optional payload", "invalid declaration", func(m *Module) { m.Functions[3].Body[1].Type = ScalarRefType(DynamicArrayType(TypeString)) }},
		{"malformed null", "no operands", func(m *Module) {
			m.Functions[3].Body[1].Value = &Expression{Op: "ref-nil", Type: ref, Arguments: []Expression{one}}
		}},
		{"bad read result", "checked scalar result", func(m *Module) {
			m.Functions[3].Body[2] = ownedReturn(Expression{Op: "ref-read", Type: TypeU32, Arguments: []Expression{r}})
		}},
		{"width mismatch", "matching payloads", func(m *Module) {
			m.Functions[3].Body[2] = ownedReturn(Expression{Op: "ref-equal", Type: TypeU32, Arguments: []Expression{r, {Op: "ref-nil", Type: ScalarRefType(TypeU8)}}})
		}},
		{"Ref callback", "invalid declaration", func(m *Module) { m.Functions[3].Body[1].Type = FunctionType([]Type{ref}, TypeU32) }},
		{"Ref native ABI", "cannot cross native or C ABI", func(m *Module) { m.Functions[0].ExportC = true; m.Functions[0].Parameters[0].Type = ref }},
		{"Ref loop", "live read-only reference", func(m *Module) {
			f := &m.Functions[3]
			condition := Expression{Op: "ref-has", Type: TypeBool, Arguments: []Expression{r}}
			f.Body = append(f.Body[:2], Statement{Op: "while", Condition: &condition, Body: []Statement{ownedDeclare("moved", x)}}, ownedReturn(one))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := scalarReferenceModule()
			c.edit(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error=%v; want %q", err, c.want)
			}
			if out, err := EmitCPP(m); err == nil || len(out) != 0 {
				t.Fatal("emitter bypassed lifetime checking")
			}
		})
	}
}
