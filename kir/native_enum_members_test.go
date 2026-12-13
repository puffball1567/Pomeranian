package kir

import (
	"strings"
	"testing"
)

func TestNativeEnumMemberValueTransport(t *testing.T) {
	module := nativeEnumModule(TypeU8)
	typ := module.Functions[0].Parameters[0].Type
	member := Expression{Op: "enum-member", Name: "Ready", Type: typ}
	module.Functions[1].Body[0].Value = &member
	data, _, err := Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.NeedsSourceKoichiro() {
		t.Fatal("member values require checked source emission")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"::native::Mode::Ready", "#if defined(Mode)", "#if defined(Ready)"} {
		if !strings.Contains(string(cpp), expected) {
			t.Fatalf("missing %q", expected)
		}
	}
	for _, invalid := range []Expression{
		{Op: member.Op, Type: member.Type, Name: "Other::Ready"},
		{Op: member.Op, Type: TypeU8, Name: member.Name},
		{Op: member.Op, Type: member.Type, Name: member.Name, Value: "42"},
		{Op: member.Op, Type: member.Type, Name: member.Name, Arguments: []Expression{member}},
	} {
		module.Functions[1].Body[0].Value = &invalid
		if err := Validate(module); err == nil || !strings.Contains(err.Error(), "enum member value requires") {
			t.Fatalf("unvalidated enum member expression: %v", err)
		}
	}
}
