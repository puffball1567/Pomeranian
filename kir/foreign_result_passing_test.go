package kir

import (
	"bytes"
	"testing"
)

func TestForeignStringResultContract(t *testing.T) {
	makeModule := func() Module {
		m := stringViewModule()
		m.Functions[1].Result = TypeString
		m.Functions[1].ForeignCPP.ResultPassing = "string-value"
		return m
	}
	m := makeModule()
	data, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || summary != other {
		t.Fatal("result contract lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("using kir_target_type = std::string (*)(std::string_view, std::int8_t) noexcept;")) {
		t.Fatalf("missing exact owning result signature: %v", err)
	}
	for _, edit := range []func(*Function){
		func(f *Function) { f.ForeignCPP.ResultPassing = "" },
		func(f *Function) { f.ForeignCPP.ResultPassing = "string-view" },
		func(f *Function) { f.ForeignCPP.ResultPassing = "const-ref" },
		func(f *Function) { f.Result = TypeU64 },
		func(f *Function) { f.Result = TypeVoid },
		func(f *Function) { f.Result = ArrayType(2, TypeString) },
		func(f *Function) { f.ForeignCPP.ParameterPassing[0] = "value" },
	} {
		bad := makeModule()
		edit(&bad.Functions[1])
		if err := Validate(bad); err == nil {
			t.Fatal("invalid native result contract accepted")
		}
	}
}
