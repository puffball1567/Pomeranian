package kir

import (
	"bytes"
	"testing"
)

func TestForeignViewResultContract(t *testing.T) {
	makeModule := func() Module {
		m := stringViewModule()
		f := &m.Functions[1]
		f.Result = TypeString
		f.ForeignCPP.ResultPassing = "string-view-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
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
		t.Fatal("view result contract lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"#include <string_view>", "std::string_view (*)(std::string_view, std::int8_t) noexcept", "const auto kir_view = kir_target(std::string_view(p0.data(), p0.size()), p1);", "if (kir_view.empty()) return std::string{};", "return std::string(kir_view.data(), kir_view.size());"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, edit := range []func(*Function){
		func(f *Function) { f.ForeignCPP.ResultLifetime = "" },
		func(f *Function) { f.ForeignCPP.ResultLifetime = "static" },
		func(f *Function) { f.ForeignCPP.ResultPassing = "string-value" },
		func(f *Function) { f.Result = TypeU64 },
	} {
		bad := makeModule()
		edit(&bad.Functions[1])
		if Validate(bad) == nil {
			t.Fatal("invalid view result accepted")
		}
	}
}
