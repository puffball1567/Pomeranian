package kir

import (
	"bytes"
	"testing"
)

func scalarArrayUpdateModule() Module {
	m := scalarArrayModule()
	s := &m.Functions[0].Body[1]
	s.Op, s.Operator = "array-update", "+"
	return m
}

func TestArrayUpdateRoundtripAndTargets(t *testing.T) {
	m := scalarArrayUpdateModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) || summary != other {
		t.Fatal("array update roundtrip changed")
	}
	goCode, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedGo(t, goCode, "42")
	runGeneratedCPP(t, cpp, "42")
}

func TestArrayUpdatePromotedDivision(t *testing.T) {
	m := scalarArrayModule()
	body := m.Functions[0].Body
	update := body[1]
	divisor := Expression{Op: "constant", Type: TypeI64, Value: "4294967299"}
	update.Op, update.Operator, update.Value = "array-update", "/", &divisor
	m.Functions[0].Body = []Statement{body[0], body[1], update, body[2]}
	goCode, err := EmitGo(m, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedGo(t, goCode, "0")
	runGeneratedCPP(t, cpp, "0")
}

func TestArrayUpdateValidationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Module)
	}{
		{"missing operator", func(m *Module) { m.Functions[0].Body[1].Operator = "" }},
		{"comparison", func(m *Module) { m.Functions[0].Body[1].Operator = "==" }},
		{"logical", func(m *Module) { m.Functions[0].Body[1].Operator = "&&" }},
		{"assignment spelling", func(m *Module) { m.Functions[0].Body[1].Operator = "+=" }},
		{"unrelated operator", func(m *Module) { m.Functions[0].Body[0].Operator = "+" }},
		{"missing index", func(m *Module) { m.Functions[0].Body[1].Index = nil }},
		{"missing RHS", func(m *Module) { m.Functions[0].Body[1].Value = nil }},
		{"boolean RHS", func(m *Module) { e := effectBool(true); m.Functions[0].Body[1].Value = &e }},
		{"overflow RHS", func(m *Module) {
			e := Expression{Op: "constant", Type: TypeConstInt, Value: "4294967296"}
			m.Functions[0].Body[1].Value = &e
		}},
		{"negative constant shift", func(m *Module) {
			e := Expression{Op: "constant", Type: TypeConstInt, Value: "-1"}
			m.Functions[0].Body[1].Value = &e
			m.Functions[0].Body[1].Operator = "<<"
		}},
		{"out of bounds", func(m *Module) { e := effectConstant(2); m.Functions[0].Body[1].Index = &e }},
		{"unknown base", func(m *Module) { m.Functions[0].Body[1].Name = "missing" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarArrayUpdateModule()
			tc.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid array update accepted")
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid array update encoded")
			}
			if _, err := EmitGo(m, "main"); err == nil {
				t.Fatal("invalid array update emitted to Go")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("invalid array update emitted to C++")
			}
		})
	}
}
