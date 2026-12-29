package kir

import (
	"bytes"
	"strings"
	"testing"
)

func pointerResultModule(linkage, mode string, n uint64, typ Type) Module {
	m := foreignModule()
	f := &m.Functions[1]
	f.ForeignCPP.Header = "pointer_result.h"
	f.ForeignCPP.Symbol = "get_pointer"
	f.ForeignCPP.LanguageLinkage = linkage
	f.ForeignCPP.ResultPassing = mode
	f.ForeignCPP.ResultLifetime = "until-copy"
	f.Result = ArrayType(n, typ)
	return m
}

func TestForeignPointerResultContract(t *testing.T) {
	count := 0
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"array-pointer-copy", "array-const-pointer-copy"} {
			for _, n := range []uint64{0, 3, 4096} {
				for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
					m := pointerResultModule(linkage, mode, n, typ)
					data, summary, err := Encode(m)
					if err != nil {
						t.Fatal(err)
					}
					d, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, other, err := Encode(d)
					if err != nil || summary != other || !bytes.Equal(data, again) {
						t.Fatal("pointer contract lost", err)
					}
					cpp, err := EmitCPP(d)
					if err != nil {
						t.Fatal(err)
					}
					native := cppType(typ) + "*"
					if mode == "array-const-pointer-copy" {
						native = "const " + native
					}
					if !strings.Contains(string(cpp), "using kir_target_type = "+native+" (*)(std::int8_t, std::int8_t)") {
						t.Fatal("pointer type changed")
					}
					if strings.Contains(string(cpp), "if (kir_pointer == nullptr) kir_trap();") != (n != 0) || strings.Contains(string(cpp), "kir_copy[i] = kir_pointer[i];") != (n != 0) {
						t.Fatal("incorrect empty/null handling")
					}
					if foreignStatefulFunctions(functionMap(m))[m.Functions[1].Symbol] != (n != 0) {
						t.Fatal("null trap effect lost")
					}
					count++
				}
			}
		}
	}
	if count != 96 {
		t.Fatal(count)
	}
	t.Log("96 C/C++ mutable/const pointer contracts roundtrip and emit with extent-sensitive null checks")
}

func TestForeignPointerResultRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"array-pointer-copy", "array-const-pointer-copy"} {
			for name, edit := range map[string]func(*Function){
				"missing lifetime": func(f *Function) { f.ForeignCPP.ResultLifetime = "" },
				"unknown lifetime": func(f *Function) { f.ForeignCPP.ResultLifetime = "forever" },
				"scalar":           func(f *Function) { f.Result = TypeU8 },
				"string":           func(f *Function) { f.Result = TypeString },
				"bool elements":    func(f *Function) { f.Result = ArrayType(3, TypeBool) },
				"string elements":  func(f *Function) { f.Result = ArrayType(3, TypeString) },
				"nested":           func(f *Function) { f.Result = ArrayType(3, ArrayType(2, TypeU8)) },
				"oversized":        func(f *Function) { f.Result = ArrayType(4097, TypeU8) },
				"output fields":    func(f *Function) { f.ForeignCPP.OutputFields = []string{"data"} },
				"output passing":   func(f *Function) { f.ForeignCPP.OutputPassing = []string{"buffer"} },
				"unverified":       func(f *Function) { f.ForeignCPP.Safety = "verified" },
				"throwing":         func(f *Function) { f.ForeignCPP.NoThrow = false },
			} {
				t.Run(linkage+"/"+mode+"/"+name, func(t *testing.T) {
					m := pointerResultModule(linkage, mode, 3, TypeU8)
					edit(&m.Functions[1])
					if name == "throwing" && linkage != "c" {
						// A C++ declaration without noexcept is a valid potentially
						// throwing contract; only C linkage requires nonthrowing.
						if _, err := EmitCPP(m); err != nil {
							t.Fatal(err)
						}
						return
					}
					if _, err := EmitCPP(m); err == nil {
						t.Fatal("invalid pointer contract accepted")
					}
				})
			}
		}
	}
}

func TestForeignPointerResultBorrowAndOrder(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		m := pointerResultModule(linkage, "array-const-pointer-copy", 3, TypeU16)
		f := &m.Functions[1]
		f.Parameters = []Value{{Name: "input", Type: ArrayType(5, TypeU16)}}
		f.ForeignCPP.ParameterPassing = []string{"const-buffer"}
		f.ForeignCPP.NoEscape = true
		f.ForeignCPP.NativeArgumentOrder = []int{1, 0}
		cpp, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "kir_target(p0.size(), p0.data())") {
			t.Fatal("borrowed pointer copy", err)
		}
		f.ForeignCPP.NoEscape = false
		if Validate(m) == nil {
			t.Fatal("escaping input accepted")
		}
	}
}
