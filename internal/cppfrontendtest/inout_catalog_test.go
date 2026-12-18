package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func inoutBindings() []outBinding {
	var bindings []outBinding
	for _, path := range []string{"c", "cpp"} {
		add := func(name, native string, typ kir.Type, mode string, template kir.Type, reversed bool) {
			f := outBinding{Name: path + name, Parameters: []kir.Value{{Name: "input", Type: typ}, {Name: "bias", Type: template}}, Result: typ,
				Contract: kir.ForeignCPP{Header: "inout.h", Symbol: "c_inout_" + native, LanguageLinkage: "c", Effects: "stateful", NoThrow: true,
					Safety: "trusted", TrustReason: "Fixture mutates only its call-scoped wrapper snapshot within the declared extent, retains no pointer and does not release storage.",
					ResultPassing: mode, ParameterPassing: []string{"value", "value"}, NoEscape: true}}
			if path == "cpp" {
				f.Contract.Header = "inout.hpp"
				f.Contract.Symbol = "inout_test::" + strings.TrimSuffix(native, "_"+string(template))
				f.Contract.LanguageLinkage = "cpp"
				f.Contract.TemplateArguments = []kir.Type{template}
			}
			if reversed {
				f.Contract.NativeArgumentOrder = []int{1, 0}
			}
			bindings = append(bindings, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			suffix := string(typ)
			add("Value"+suffix, "value_"+suffix, typ, "inout-value", typ, false)
			add("Reversed"+suffix, "reversed_"+suffix, typ, "inout-value", typ, true)
			add("Buffer"+suffix, "buffer_"+suffix, kir.ArrayType(3, typ), "inout-buffer", typ, false)
			add("Partial"+suffix, "partial_"+suffix, kir.ArrayType(3, typ), "inout-buffer", typ, false)
			add("Uncounted"+suffix, "uncounted_"+suffix, kir.ArrayType(3, typ), "inout-buffer-uncounted", typ, false)
			if path == "cpp" {
				add("Reference"+suffix, "reference_"+suffix, typ, "inout-ref", typ, false)
				add("ArrayReference"+suffix, "array_reference_"+suffix, kir.ArrayType(3, typ), "inout-array-ref", typ, false)
			}
		}
		for _, n := range []uint64{0, 4096} {
			add(fmt.Sprintf("Size%d", n), "buffer_u8", kir.ArrayType(n, kir.TypeU8), "inout-buffer", kir.TypeU8, false)
		}
		add("UncountedSize0", "uncounted_u8", kir.ArrayType(0, kir.TypeU8), "inout-buffer-uncounted", kir.TypeU8, false)
		if path == "cpp" {
			for _, n := range []uint64{0, 4096} {
				add(fmt.Sprintf("ArrayRefSize%d", n), "array_reference_u8", kir.ArrayType(n, kir.TypeU8), "inout-array-ref", kir.TypeU8, false)
			}
		}
		for _, item := range []struct {
			name, c, cpp string
			result       kir.Type
		}{{"Reset", "c_inout_reset", "reset", kir.TypeVoid}, {"Calls", "c_inout_calls", "count", kir.TypeU64}} {
			f := outBinding{Name: path + item.name, Result: item.result, Contract: kir.ForeignCPP{Header: "inout.h", Symbol: item.c, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture counter."}}
			if path == "cpp" {
				f.Contract.Header = "inout.hpp"
				f.Contract.Symbol = "inout_test::" + item.cpp
				f.Contract.LanguageLinkage = "cpp"
			}
			bindings = append(bindings, f)
		}
	}
	return bindings
}

func inoutSource() string {
	var names []string
	for _, f := range inoutBindings() {
		names = append(names, f.Name)
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Evaluate(x:int64):int64{let sum=uint64(0);`, strings.Join(names, ","))
	for _, path := range []string{"c", "cpp"} {
		for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
			fmt.Fprintf(&s, `{const original=%[3]s(x);const updated=%[3]s(original/%[3]s(2)+%[3]s(8));
const scalar=%[1]sValue%[2]s(original,%[3]s(17));const reversed=%[1]sReversed%[2]s(original,%[3]s(17));
assert(original==%[3]s(x));assert(scalar==updated);assert(reversed==updated);
sum+=uint64(scalar)+uint64(reversed);
let input=[original,%[3]s(7),%[3]s(11)];const snapshot=input;
const changed=%[1]sBuffer%[2]s(input,%[3]s(17));assert(input==snapshot);
assert(changed==[updated,%[3]s(11),%[3]s(13)]);
const partial=%[1]sPartial%[2]s(input,%[3]s(17));assert(input==snapshot);
assert(partial==[updated,%[3]s(7),%[3]s(11)]);
const uncounted=%[1]sUncounted%[2]s(input,%[3]s(17));assert(input==snapshot);
assert(uncounted==[updated,%[3]s(7),%[3]s(11)]);
for(const v of changed){sum+=uint64(v);}for(const v of partial){sum+=uint64(v);}for(const v of uncounted){sum+=uint64(v);}}
`, path, short, typ)
			if path == "cpp" {
				fmt.Fprintf(&s, `{const original=%[2]s(x);const updated=%[2]s(original/%[2]s(2)+%[2]s(8));
const reference=cppReference%[1]s(original,%[2]s(17));assert(original==%[2]s(x));assert(reference==updated);
const input=[original,%[2]s(7),%[2]s(11)];const arrayRef=cppArrayReference%[1]s(input,%[2]s(17));
assert(input==[original,%[2]s(7),%[2]s(11)]);assert(arrayRef==[updated,%[2]s(11),%[2]s(13)]);
sum+=uint64(reference);for(const v of arrayRef){sum+=uint64(v);}}
`, short, typ)
			}
		}
		fmt.Fprintf(&s, `const empty%[1]s:[0]uint8=[];
assert(len(%[1]sSize0(empty%[1]s,uint8(17)))==0);
const large%[1]s:[4096]uint8=repeat(uint8(x),4096);
const updated%[1]s=%[1]sSize4096(large%[1]s,uint8(17));assert(large%[1]s[0]==uint8(x));
for(const v of updated%[1]s){assert(v==uint8(uint8(x)/uint8(2)+uint8(8)));sum+=uint64(v);}
assert(len(%[1]sUncountedSize0(empty%[1]s,uint8(17)))==0);
%[1]sReset();%[1]sValueu8(uint8(1),uint8(17));%[1]sSize0(empty%[1]s,uint8(17));%[1]sUncountedSize0(empty%[1]s,uint8(17));assert(%[1]sCalls()==uint64(3));
`, path)
		if path == "cpp" {
			s.WriteString(`assert(len(cppArrayRefSize0(emptycpp,uint8(17)))==0);
const refLarge=cppArrayRefSize4096(largecpp,uint8(17));assert(largecpp[0]==uint8(x));
for(const v of refLarge){assert(v==uint8(uint8(x)/uint8(2)+uint8(8)));sum+=uint64(v);}
`)
		}
	}
	s.WriteString(`return int64(sum);}function result():int64{return Evaluate(1);}`)
	return s.String()
}
