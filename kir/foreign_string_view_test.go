package kir

import (
	"bytes"
	"testing"
)

func stringViewModule() Module {
	m := foreignModule()
	f := &m.Functions[1]
	f.Parameters[0].Type = TypeString
	f.ForeignCPP.ParameterPassing = []string{"string-view", "value"}
	f.ForeignCPP.NoEscape = true
	return m
}
func TestForeignStringViewContract(t *testing.T) {
	m := stringViewModule()
	data, summary, e := Encode(m)
	if e != nil {
		t.Fatal(e)
	}
	decoded, e := Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	again, other, e := Encode(decoded)
	if e != nil || !bytes.Equal(data, again) || summary != other {
		t.Fatal("string-view contract lost")
	}
	cpp, e := EmitCPP(decoded)
	if e != nil {
		t.Fatal(e)
	}
	for _, part := range []string{"#include <string_view>", "// @borrows(p0)", "(*)(std::string_view, std::int8_t) noexcept", "std::string_view(p0.data(), p0.size())"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	plain, e := EmitCPP(foreignModule())
	if e != nil || bytes.Contains(plain, []byte("#include <string_view>")) || bytes.Contains(plain, []byte("@borrows(p0)")) {
		t.Fatal("view header leaked to value calls")
	}
	for _, edit := range []func(*Function){
		func(f *Function) { f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.ForeignCPP.ParameterPassing[0] = "value" },
		func(f *Function) { f.ForeignCPP.ParameterPassing[0] = "const-ref" },
		func(f *Function) { f.ForeignCPP.ParameterPassing[0] = "const-span" },
		func(f *Function) { f.ForeignCPP.ParameterPassing = nil; f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.Parameters[0].Type = TypeI64 },
		func(f *Function) { f.Parameters[0].Type = ArrayType(2, TypeString) },
		func(f *Function) { f.Result = TypeString },
	} {
		m := stringViewModule()
		edit(&m.Functions[1])
		if e := Validate(m); e == nil {
			t.Fatal("invalid string-view boundary accepted")
		}
	}
}
