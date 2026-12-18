package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func argumentOrderBindings() []outBinding {
	var functions []outBinding
	for _, path := range []string{"c", "cpp", "ref"} {
		add := func(name string, typ kir.Type, ni, nd uint64) {
			f := outBinding{Name: path + name, Parameters: []kir.Value{{Name: "input", Type: kir.ArrayType(ni, typ)}, {Name: "bias", Type: typ}}, Result: outStatusType(kir.TypeI32, outMixedType(typ, nd)), Contract: kir.ForeignCPP{
				Header: "argument_order.h", Symbol: "c_order_" + string(typ), LanguageLinkage: "c", Effects: "stateful", NoThrow: true, NoEscape: true,
				ParameterPassing: []string{"const-buffer", "value"}, ResultPassing: "out-fields-status", OutputFields: []string{"tail", "written", "data"}, OutputPassing: []string{"buffer", "pointer", "buffer"},
				NativeArgumentOrder: []int{5, 1, 0, 4, 3, 2, 7, 6}, Safety: "trusted", TrustReason: "Synchronous bounded reads and writes without pointer retention, release or nonlocal exits.",
			}}
			if path != "c" {
				f.Contract.Header = "argument_order.hpp"
				f.Contract.LanguageLinkage = "cpp"
				f.Contract.Symbol = "argument_order::reorder"
				f.Contract.TemplateArguments = []kir.Type{typ}
				if path == "ref" {
					f.Contract.Symbol = "argument_order::ref"
					f.Contract.OutputPassing[1] = "reference"
				}
			}
			functions = append(functions, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			add(string(typ), typ, 3, 3)
		}
		add("Truncated", kir.TypeU8, 5, 3)
		add("Empty", kir.TypeU8, 0, 0)
		add("NoCapacity", kir.TypeU8, 3, 0)
	}
	for _, item := range []struct {
		name, symbol string
		result       kir.Type
	}{{"Reset", "reset", kir.TypeVoid}, {"Next", "next", kir.TypeU64}, {"Calls", "calls", kir.TypeU64}} {
		functions = append(functions, outBinding{Name: item.name, Result: item.result, Contract: kir.ForeignCPP{Header: "argument_order.h", Symbol: "c_order_" + item.symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture counter."}})
	}
	for _, path := range []string{"c", "cpp"} {
		for _, name := range []string{"Join", "Bytes"} {
			f := outBinding{Name: path + name, Result: kir.TypeU64, Contract: kir.ForeignCPP{Header: "argument_order.h", Symbol: "c_order_" + strings.ToLower(name), LanguageLinkage: "c", Effects: "stateful", NoThrow: true, NoEscape: true, NativeArgumentOrder: []int{1, 0}, Safety: "trusted", TrustReason: "Synchronous bounded byte reads or scalar arithmetic without retention or release."}}
			if name == "Join" {
				f.Contract.NoEscape = false
				f.Parameters = []kir.Value{{Name: "low", Type: kir.TypeU64}, {Name: "high", Type: kir.TypeU64}}
			} else {
				f.Parameters = []kir.Value{{Name: "text", Type: kir.TypeString}}
				f.Contract.ParameterPassing = []string{"string-buffer"}
			}
			if path == "cpp" {
				f.Contract.Header = "argument_order.hpp"
				f.Contract.Symbol = "argument_order::" + strings.ToLower(name)
				f.Contract.LanguageLinkage = "cpp"
			}
			functions = append(functions, f)
		}
	}
	return functions
}

func argumentOrderSource() string {
	var names []string
	for _, f := range argumentOrderBindings() {
		names = append(names, f.Name)
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Evaluate(x:int64):int64{let sum=uint64(0);`, strings.Join(names, ","))
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
		for _, path := range []string{"c", "cpp", "ref"} {
			fmt.Fprintf(&s, `{const input=[%s(x),%s(7),%s(11)];let r=%s%s(input,%s(13));assert(r.status==int32(0));assert(r.value.data==[%s(13),%s(7),%s(x)]);assert(r.value.tail==[uint16(0),uint16(17)]);assert(r.value.written==uint32(3));const copy=r;r.value.data[0]=%s(0);assert(copy.value.data[0]==%s(13));assert(input==[%s(x),%s(7),%s(11)]);for(const v of copy.value.data){sum+=uint64(v);}sum+=uint64(copy.value.tail[1])+uint64(copy.value.written);}`, typ, typ, typ, path, short, typ, typ, typ, typ, typ, typ, typ, typ, typ)
		}
	}
	for _, path := range []string{"c", "cpp", "ref"} {
		fmt.Fprintf(&s, `{const r=%sTruncated([uint8(x),uint8(1),uint8(2),uint8(3),uint8(4)],uint8(13));assert(r.status==int32(29));assert(r.value.data==[uint8(13),uint8(1),uint8(x)]);assert(r.value.tail==[uint16(0),uint16(17)]);assert(r.value.written==uint32(3));for(const v of r.value.data){sum+=uint64(v);}sum+=uint64(r.status)+uint64(r.value.tail[1])+uint64(r.value.written);}`, path)
		fmt.Fprintf(&s, `{const empty:[0]uint8=[];const r=%sEmpty(empty,uint8(13));assert(r.status==int32(0));assert(len(r.value.data)==0);assert(r.value.tail==[uint16(0),uint16(17)]);assert(r.value.written==uint32(0));sum+=uint64(r.value.tail[1]);}`, path)
		fmt.Fprintf(&s, `{const r=%sNoCapacity([uint8(x),uint8(7),uint8(11)],uint8(13));assert(r.status==int32(29));assert(len(r.value.data)==0);assert(r.value.tail==[uint16(0),uint16(17)]);assert(r.value.written==uint32(0));sum+=uint64(r.status)+uint64(r.value.tail[1]);}`, path)
	}
	for _, path := range []string{"c", "cpp"} {
		fmt.Fprintf(&s, `Reset();assert(%sJoin(Next(),Next())==uint64(21));assert(Calls()==uint64(2));assert(%sBytes("A\0B")==uint64(131));assert(%sBytes("")==uint64(0));`, path, path, path)
	}
	s.WriteString(`return int64(sum);}function result():int64{return Evaluate(1);}`)
	return s.String()
}
