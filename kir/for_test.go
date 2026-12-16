package kir

import (
	"bytes"
	"strings"
	"testing"
)

func countedForModule() Module {
	m := scalarWhileModule()
	loop := &m.Functions[0].Body[1]
	loop.Op = "for"
	loop.Post = loop.Body
	loop.Body = []Statement{{Op: "continue"}}
	return m
}

func TestForPostTransport(t *testing.T) {
	encoded, summary, err := Encode(countedForModule())
	if err != nil {
		t.Fatal(err)
	}
	if summary.StatementCount != 5 {
		t.Fatalf("lost update in statement count: %d", summary.StatementCount)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("for roundtrip changed", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cpp, []byte("for (; ")) || bytes.Contains(cpp, []byte("while (true)")) {
		t.Fatalf("expected native for loop:\n%s", cpp)
	}
	runGeneratedCPP(t, cpp, "3")
}

func TestForPostValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Statement)
		want string
	}{
		{"while post", func(s *Statement) { s.Op = "while" }, "post requires"},
		{"invalid marker", func(s *Statement) { s.LoopBodyStart = 2 }, "loopBodyStart"},
		{"jump", func(s *Statement) { s.Post = []Statement{{Op: "break"}} }, "invalid for update"},
		{"declaration", func(s *Statement) { s.Post = []Statement{ownedDeclare("y", ownedVar("x", TypeU32))} }, "invalid for update"},
		{"nested return", func(s *Statement) {
			s.Post = []Statement{{Op: "block", Body: []Statement{ownedReturn(ownedVar("x", TypeU32))}}}
		}, "invalid for update"},
		{"body local", func(s *Statement) {
			s.Body = []Statement{ownedDeclare("y", ownedVar("x", TypeU32))}
			s.Post = []Statement{ownedAssign("x", ownedVar("y", TypeU32))}
		}, "for update"},
		{"wrong type", func(s *Statement) { s.Post = []Statement{ownedAssign("x", effectBool(false))} }, "for update"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := countedForModule()
			tc.edit(&m.Functions[0].Body[1])
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

func TestForPostOwnership(t *testing.T) {
	p := ownedVar("p", OwnedScalarType(TypeI64))
	take := ownedDeclare("taken", p)
	reset := ownedAssign("p", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "9"}))
	for _, tc := range []struct {
		name string
		body []Statement
		want string
	}{
		{"fallthrough restores", []Statement{take}, ""},
		{"continue restores", []Statement{take, {Op: "continue"}}, ""},
		{"break skips restore", []Statement{take, {Op: "break"}}, "used after consume"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loop := Statement{Op: "for", Condition: ptrExpression(effectBool(true)), Body: tc.body, Post: []Statement{reset}}
			err := Validate(stateJoinModule(loop))
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
