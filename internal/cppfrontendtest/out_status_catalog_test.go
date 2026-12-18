package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func outStatusType(status, value kir.Type) kir.Type {
	return kir.RecordType([]kir.RecordField{{Name: "value", Type: value}, {Name: "status", Type: status}})
}

func outStatusBindings() []outBinding {
	var functions []outBinding
	for _, linkage := range []string{"c", "cpp"} {
		add := func(name, symbol, mode string, status, value kir.Type, params []kir.Value, template kir.Type) {
			f := outBinding{Name: linkage + name, Parameters: params, Result: outStatusType(status, value), Contract: kir.ForeignCPP{Header: "out_status.h", Symbol: symbol, LanguageLinkage: linkage, Effects: "stateful", NoThrow: true, NoEscape: true, ResultPassing: mode, Safety: "trusted", TrustReason: "Synchronous fixture preserves raw status and writes within output capacity without pointer retention or release."}}
			if linkage == "cpp" {
				f.Contract.Header = "out_status.hpp"
				f.Contract.Symbol = "out_status::" + symbol
				f.Contract.TemplateArguments = []kir.Type{template}
			}
			functions = append(functions, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			value, buffer, code := "c_status_value_"+string(typ), "c_status_buffer_"+string(typ), "c_status_code_"+string(typ)
			if linkage == "cpp" {
				value, buffer, code = "value", "buffer", "code"
			}
			params := []kir.Value{{Name: "input", Type: typ}, {Name: "mode", Type: kir.TypeI32}}
			add("Value"+string(typ), value, "out-value-status", kir.TypeI32, typ, params, typ)
			add("Buffer"+string(typ), buffer, "out-buffer-status", kir.TypeI32, kir.ArrayType(3, typ), params, typ)
			add("Code"+string(typ), code, "out-value-status", typ, kir.TypeU64, []kir.Value{{Name: "code", Type: typ}}, typ)
		}
		buffer := "c_status_buffer_u8"
		if linkage == "cpp" {
			buffer = "buffer"
		}
		for _, n := range []uint64{0, 4095} {
			add(fmt.Sprintf("Size%d", n), buffer, "out-buffer-status", kir.TypeI32, kir.ArrayType(n, kir.TypeU8), []kir.Value{{Name: "input", Type: kir.TypeU8}, {Name: "mode", Type: kir.TypeI32}}, kir.TypeU8)
		}
	}
	functions = append(functions, outBinding{Name: "Reset", Result: kir.TypeVoid, Contract: kir.ForeignCPP{Header: "out_status.h", Symbol: "c_status_reset", LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous fixture counter reset."}})
	functions = append(functions, outBinding{Name: "Next", Result: outStatusType(kir.TypeI32, kir.TypeU64), Contract: kir.ForeignCPP{Header: "out_status.h", Symbol: "c_status_next", LanguageLinkage: "c", Effects: "stateful", NoThrow: true, NoEscape: true, ResultPassing: "out-value-status", Safety: "trusted", TrustReason: "Synchronous counter with nonretained initialized output."}})
	return functions
}

func outStatusSource() string {
	var names []string
	for _, f := range outStatusBindings() {
		names = append(names, f.Name)
	}
	var source strings.Builder
	fmt.Fprintf(&source, `import cpp {%s} from "output";type Report={value:uint8;status:int32};function Keep(v:Report):Report{return v;}function Evaluate(x:int64):int64{Reset();const order=[Next(),Next()];assert(order[0].status==int32(1));assert(order[0].value==uint64(2));assert(order[1].status==int32(2));assert(order[1].value==uint64(4));let sum=uint64(0);for(let m=0;m<3;m++){const mode=int32(m);const status=mode==int32(1)?int32(-17):(mode==int32(2)?int32(29):int32(0));`, strings.Join(names, ","))
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
		for _, linkage := range []string{"c", "cpp"} {
			fmt.Fprintf(&source, `{const input=%s(x);const expected=mode==int32(1)?%s(0):input;const r=%sValue%s(input,mode);assert(r.status==status);assert(r.value==expected);let a=%sBuffer%s(input,mode);assert(a.status==status);const first=mode==int32(0)?input:%s(0);assert(a.value==[first,first,expected]);const copy=a;a.value[0]=%s(0);assert(copy.value[0]==first);const s=%sCode%s(input);assert(s.status==input);assert(s.value==uint64(7));sum+=uint64(r.status)+uint64(r.value)+uint64(copy.status)+uint64(s.status)+s.value;for(const v of copy.value){sum+=uint64(v);}}`, typ, typ, linkage, short, linkage, short, typ, typ, linkage, short)
		}
	}
	for _, linkage := range []string{"c", "cpp"} {
		fmt.Fprintf(&source, `{const empty=%sSize0(uint8(x),mode);assert(empty.status==status);assert(len(empty.value)==0);const large=%sSize4095(uint8(x),mode);assert(large.status==status);for(let i=0;i<len(large.value);i++){const expected=mode==int32(0)||(mode==int32(2)&&i==4094)?uint8(x):uint8(0);assert(large.value[i]==expected);sum+=uint64(large.value[i]);}sum+=uint64(empty.status)+uint64(large.status);}`, linkage, linkage)
	}
	source.WriteString(`const kept=Keep(cValueu8(uint8(x),mode));assert(kept.status==status);sum+=uint64(kept.value); }return int64(sum);}function result():int64{return Evaluate(1);}`)
	return source.String()
}
