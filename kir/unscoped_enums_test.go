package kir

import (
	"strings"
	"testing"
)

func TestUnscopedEnumTransport(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
		scoped := NativeEnumType("api.hpp", "api::State", base)
		plain := NativeUnscopedEnumType("api.hpp", "api::State", base)
		if scoped == plain || IsUnscopedNativeEnum(scoped) || !IsUnscopedNativeEnum(plain) {
			t.Fatalf("lost enum scope for %s", base)
		}
		if _, _, _, valid := NativeEnumInfo(Type(strings.TrimSuffix(string(scoped), "}") + `,"unscoped":false}`)); valid {
			t.Fatal("noncanonical scoped descriptor accepted")
		}
		member := Expression{Op: "enum-member", Type: plain, Name: "Ready"}
		read := Expression{Op: "enum-value", Type: base, Arguments: []Expression{member}}
		m := Module{Version: Version, Name: "state", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
			{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{ownedDiscard(read), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
		}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"::api::State::Ready", "std::is_convertible_v<api::State, " + cppType(base) + "> == true", "requires { api::State{0}; }"} {
			if !strings.Contains(string(cpp), want) {
				t.Errorf("%s missing %s", base, want)
			}
		}
	}
}
