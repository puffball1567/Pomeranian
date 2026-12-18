package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func pointerResultBindings() []outBinding {
	var functions []outBinding
	for _, path := range []string{"c", "cpp"} {
		add := func(name, cSymbol, cppSymbol, mode string, typ kir.Type, n uint64, params []kir.Value, passing []string, template bool) {
			f := outBinding{Name: path + name, Parameters: params, Result: kir.ArrayType(n, typ), Contract: kir.ForeignCPP{Header: "pointer_result.h", Symbol: cSymbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, ResultPassing: mode, ResultLifetime: "until-copy", ParameterPassing: passing, NoEscape: len(passing) != 0, Safety: "trusted", TrustReason: "Native storage contains the declared number of initialized integers and remains readable without concurrent mutation until copying finishes; no ownership transfer."}}
			if path == "cpp" {
				f.Contract.Header = "pointer_result.hpp"
				f.Contract.Symbol = "pointer_result::" + cppSymbol
				f.Contract.LanguageLinkage = "cpp"
				if template {
					f.Contract.TemplateArguments = []kir.Type{typ}
				}
			}
			if len(passing) != 0 {
				f.Contract.NativeArgumentOrder = []int{1, 0}
			}
			functions = append(functions, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			params := []kir.Value{{Name: "x", Type: typ}}
			add("Mut"+string(typ), "c_pointer_mut_"+string(typ), "mut", "array-pointer-copy", typ, 3, params, nil, true)
			add("Const"+string(typ), "c_pointer_const_"+string(typ), "read", "array-const-pointer-copy", typ, 3, params, nil, true)
			add("Borrow"+string(typ), "c_pointer_borrow_"+string(typ), "borrow", "array-const-pointer-copy", typ, 3, []kir.Value{{Name: "input", Type: kir.ArrayType(5, typ)}}, []string{"const-buffer"}, true)
		}
		for _, kind := range []string{"Mut", "Const"} {
			mode, cSymbol, cppSymbol := "array-pointer-copy", "c_pointer_mut_u8", "mut"
			nullC, nullCPP := "c_pointer_null", "null_mut"
			if kind == "Const" {
				mode = "array-const-pointer-copy"
				cSymbol = "c_pointer_const_u8"
				cppSymbol = "read"
				nullC = "c_pointer_const_null"
				nullCPP = "null_const"
			}
			for _, n := range []uint64{0, 4096} {
				add(fmt.Sprintf("%sSize%d", kind, n), cSymbol, cppSymbol, mode, kir.TypeU8, n, []kir.Value{{Name: "x", Type: kir.TypeU8}}, nil, true)
			}
			add(kind+"Empty", nullC, nullCPP, mode, kir.TypeU8, 0, nil, nil, false)
			add(kind+"Null", nullC, nullCPP, mode, kir.TypeU8, 3, nil, nil, false)
			// Null checking must remain observable even for a pure native call.
			functions[len(functions)-1].Contract.Effects = "pure"
		}
		for _, item := range []struct {
			name, c, cpp string
			typ          kir.Type
		}{{"Reset", "c_pointer_reset", "reset", kir.TypeVoid}, {"Calls", "c_pointer_calls", "count", kir.TypeU64}} {
			f := outBinding{Name: path + item.name, Result: item.typ, Contract: kir.ForeignCPP{Header: "pointer_result.h", Symbol: item.c, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture counter."}}
			if path == "cpp" {
				f.Contract.Header = "pointer_result.hpp"
				f.Contract.Symbol = "pointer_result::" + item.cpp
				f.Contract.LanguageLinkage = "cpp"
			}
			functions = append(functions, f)
		}
	}
	functions = append(functions, outBinding{Name: "After", Result: kir.TypeU64, Contract: kir.ForeignCPP{Header: "pointer_result.h", Symbol: "c_pointer_after", LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Observable marker for trap sequencing tests."}})
	return functions
}

func pointerResultSource() string {
	var names []string
	for _, f := range pointerResultBindings() {
		names = append(names, f.Name)
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Evaluate(x:int64):int64{let sum=uint64(0);`, strings.Join(names, ","))
	for _, path := range []string{"c", "cpp"} {
		for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
			for _, kind := range []string{"Mut", "Const"} {
				fmt.Fprintf(&s, `{let a=%s%s%s(%s(x));const old=a;const next=%s%s%s(%s(13));assert(a==[%s(x),%s(7),%s(11)]);assert(next==[%s(13),%s(7),%s(11)]);a[0]=%s(0);assert(old[0]==%s(x));for(const v of old){sum+=uint64(v);}}`, path, kind, short, typ, path, kind, short, typ, typ, typ, typ, typ, typ, typ, typ, typ)
			}
			fmt.Fprintf(&s, `{const input=[%s(2),%s(4),%s(x),%s(7),%s(11)];const a=%sBorrow%s(input);assert(a==[%s(x),%s(7),%s(11)]);const temporary=%sBorrow%s([%s(0),%s(0),%s(x),%s(7),%s(11)]);assert(a==temporary);for(const v of a){sum+=uint64(v);}}`, typ, typ, typ, typ, typ, path, short, typ, typ, typ, path, short, typ, typ, typ, typ, typ)
		}
		for _, kind := range []string{"Mut", "Const"} {
			fmt.Fprintf(&s, `{const a=%s%sSize4096(uint8(x));assert(len(a)==4096);for(let i=0;i<4096;i++){assert(a[i]==(i==1?uint8(7):(i==2?uint8(11):uint8(x))));sum+=uint64(a[i]);}}`, path, kind)
			fmt.Fprintf(&s, `%sReset();assert(len(%s%sSize0(uint8(x)))==0);%s%sSize0(uint8(13));assert(%sCalls()==uint64(2));assert(len(%s%sEmpty())==0);`, path, path, kind, path, kind, path, path, kind)
		}
	}
	s.WriteString(`return int64(sum);}function result():int64{return Evaluate(1);}`)
	return s.String()
}
