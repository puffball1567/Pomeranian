package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func optionalPointerType(value kir.Type) kir.Type {
	return kir.RecordType([]kir.RecordField{{Name: "present", Type: kir.TypeBool}, {Name: "value", Type: value}})
}

func optionalPointerBindings() []outBinding {
	var functions []outBinding
	for _, path := range []string{"c", "cpp"} {
		for _, kind := range []string{"Mut", "Const"} {
			add := func(name, form string, typ kir.Type, n uint64, optional bool) {
				value := typ
				if form == "array" {
					value = kir.ArrayType(n, typ)
				}
				mode := form + "-pointer-copy"
				symbol := "c_optional_mut_" + string(typ)
				cppSymbol := "mut"
				if kind == "Const" {
					mode = form + "-const-pointer-copy"
					symbol = "c_optional_const_" + string(typ)
					cppSymbol = "read"
				}
				if optional {
					mode = "optional-" + mode
					value = optionalPointerType(value)
				}
				f := outBinding{Name: path + kind + name, Parameters: []kir.Value{{Name: "x", Type: typ}, {Name: "present", Type: kir.TypeI32}}, Result: value, Contract: kir.ForeignCPP{Header: "optional_pointer.h", Symbol: symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, ResultPassing: mode, ResultLifetime: "until-copy", Safety: "trusted", TrustReason: "When nonnull, returned storage contains the declared initialized integers and remains stable until copying ends; no ownership transfer."}}
				if path == "cpp" {
					f.Contract.Header = "optional_pointer.hpp"
					f.Contract.Symbol = "optional_pointer::" + cppSymbol
					f.Contract.LanguageLinkage = "cpp"
					f.Contract.TemplateArguments = []kir.Type{typ}
				}
				functions = append(functions, f)
			}
			for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
				add("Value"+string(typ), "value", typ, 1, false)
				add("MaybeValue"+string(typ), "value", typ, 1, true)
				add("MaybeArray"+string(typ), "array", typ, 3, true)
			}
			for _, n := range []uint64{0, 4095} {
				add(fmt.Sprintf("Size%d", n), "array", kir.TypeU8, n, true)
			}
		}
		for _, item := range []struct {
			name, c, cpp string
			typ          kir.Type
		}{{"Reset", "c_optional_reset", "reset", kir.TypeVoid}, {"Calls", "c_optional_calls", "count", kir.TypeU64}} {
			f := outBinding{Name: path + item.name, Result: item.typ, Contract: kir.ForeignCPP{Header: "optional_pointer.h", Symbol: item.c, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture counter."}}
			if path == "cpp" {
				f.Contract.Header = "optional_pointer.hpp"
				f.Contract.Symbol = "optional_pointer::" + item.cpp
				f.Contract.LanguageLinkage = "cpp"
			}
			functions = append(functions, f)
		}
	}
	functions = append(functions, outBinding{Name: "After", Result: kir.TypeU64, Contract: kir.ForeignCPP{Header: "optional_pointer.h", Symbol: "c_optional_after", LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Observable marker for trap sequencing."}})
	return functions
}

func optionalPointerSource() string {
	var names []string
	for _, f := range optionalPointerBindings() {
		names = append(names, f.Name)
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Evaluate(x:int64):int64{let sum=uint64(0);`, strings.Join(names, ","))
	for _, path := range []string{"c", "cpp"} {
		for _, kind := range []string{"Mut", "Const"} {
			prefix := path + kind
			for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
				short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
				fmt.Fprintf(&s, `{const a=%sValue%s(%s(x),int32(1));%sValue%s(%s(13),int32(1));assert(a==%s(x));sum+=uint64(a);}`, prefix, short, typ, prefix, short, typ, typ)
				fmt.Fprintf(&s, `for(let p=0;p<2;p++){
const present=p==1;const expected=present?%s(x):%s(0);
let scalar=%sMaybeValue%s(%s(x),int32(p));assert(scalar.present==present);assert(scalar.value==expected);
const kept=scalar;scalar.value=%s(0);scalar.present=false;
assert(kept.present==present);assert(kept.value==expected);sum+=uint64(kept.value);if(present){sum+=uint64(1);}
let a=%sMaybeArray%s(%s(x),int32(p));assert(a.present==present);
assert(a.value==[expected,present?%s(7):%s(0),present?%s(11):%s(0)]);
const copy=a;%sMaybeArray%s(%s(13),int32(1));a.value[0]=%s(0);assert(copy.value[0]==expected);
for(const v of copy.value){sum+=uint64(v);}if(copy.present){sum+=uint64(1);}}
`, typ, typ, prefix, short, typ, typ, prefix, short, typ, typ, typ, typ, typ, prefix, short, typ, typ)
			}
			for _, n := range []int{0, 4095} {
				fmt.Fprintf(&s, `for(let p=0;p<2;p++){const r=%sSize%d(uint8(x),int32(p));assert(r.present==(p==1));assert(len(r.value)==%d);for(let i=0;i<len(r.value);i++){const expected=p==0?uint8(0):(i==1?uint8(7):(i==2?uint8(11):uint8(x)));assert(r.value[i]==expected);sum+=uint64(r.value[i]);}if(r.present){sum+=uint64(1);}}`, prefix, n, n)
			}
			fmt.Fprintf(&s, `%sReset();%sMaybeValueu8(uint8(0),int32(0));%sMaybeArrayu8(uint8(0),int32(0));%sSize0(uint8(0),int32(1));assert(%sCalls()==uint64(3));`, path, prefix, prefix, prefix, path)
		}
	}
	s.WriteString(`return int64(sum);}function result():int64{return Evaluate(1);}`)
	return s.String()
}
