package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeFreeReferenceResultContracts(t *testing.T) {
	for _, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		for _, passing := range []string{"const-ref", "ref", "value", "rvalue-ref", "const-rvalue-ref"} {
			m := nativeFreeOperatorModule("native_fixture::snapshot", passing, false)
			f := &m.Functions[1]
			f.ForeignCPP.ResultPassing = mode
			f.ForeignCPP.ResultLifetime = "until-copy"
			b, _, err := Encode(m)
			if err != nil {
				t.Fatal(mode, passing, err)
			}
			round, err := Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(round)
			if err != nil || !bytes.Equal(b, again) {
				t.Fatal("free reference transport", err)
			}
			cpp, err := EmitCPP(round)
			if err != nil {
				t.Fatal(err)
			}
			result := map[string]string{"const-ref-copy": "const std::int64_t&", "ref-copy": "std::int64_t&", "rvalue-ref-copy": "std::int64_t&&", "const-rvalue-ref-copy": "const std::int64_t&&"}[mode]
			if !strings.Contains(string(cpp), "using native_function_type = "+result+" (*)(") {
				t.Fatal("native result reference lost", mode)
			}
			if round.Functions[1].Parameters[0].Ownership != nativeArgumentOwnership(round.Functions[1], 0) {
				t.Fatal("argument ownership changed")
			}
		}
	}
}

func TestNativeFreeReferenceResultGuards(t *testing.T) {
	for _, change := range []func(*Function){
		func(f *Function) { f.ForeignCPP.ResultLifetime = "" },
		func(f *Function) { f.ForeignCPP.ResultLifetime = "after-call" },
		func(f *Function) { f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.ForeignCPP.LanguageLinkage = "c" },
		func(f *Function) { f.ForeignCPP.ObjectOperation = "factory" },
		func(f *Function) {
			f.ForeignCPP.ResultPassing = "receiver-ref-discard"
			f.ForeignCPP.ResultLifetime = "until-discard"
			f.Result = TypeVoid
		},
		func(f *Function) {
			f.ForeignCPP.ResultPassing = "receiver-rvalue-ref-discard"
			f.ForeignCPP.ResultLifetime = "until-discard"
			f.Result = TypeVoid
		},
		func(f *Function) { f.Result = f.Parameters[0].Type },
		func(f *Function) { f.Result = ArrayType(4097, TypeString) },
		func(f *Function) {
			f.Parameters[0].Type = TypeI64
			f.ForeignCPP.ParameterPassing = []string{"const-ref"}
		},
	} {
		m := nativeFreeOperatorModule("native_fixture::snapshot", "const-ref", false)
		f := &m.Functions[1]
		f.ForeignCPP.ResultPassing = "const-ref-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
		change(f)
		if Validate(m) == nil {
			t.Fatal("invalid free reference contract accepted")
		}
	}
}
