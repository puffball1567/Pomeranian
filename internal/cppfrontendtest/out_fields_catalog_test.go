package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func outFieldsType(typ kir.Type) kir.Type {
	return kir.RecordType([]kir.RecordField{{Name: "zeta", Type: typ}, {Name: "alpha", Type: kir.TypeU64}})
}

func outFieldsBindings() []outBinding {
	var functions []outBinding
	for _, linkage := range []string{"c", "cpp"} {
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			for _, status := range []bool{false, true} {
				name, symbol, mode, result := "Field", "c_fields_"+string(typ), "out-fields", outFieldsType(typ)
				if status {
					name, symbol, mode, result = "Status", "c_fields_status_"+string(typ), "out-fields-status", outStatusType(kir.TypeI32, result)
				}
				f := outBinding{Name: linkage + name + string(typ), Parameters: []kir.Value{{Name: "input", Type: typ}, {Name: "mode", Type: kir.TypeI32}}, Result: result, Contract: kir.ForeignCPP{Header: "out_fields.h", Symbol: symbol, LanguageLinkage: linkage, Effects: "stateful", NoThrow: true, NoEscape: true, ResultPassing: mode, OutputFields: []string{"zeta", "alpha"}, Safety: "trusted", TrustReason: "Synchronous fixture writes only separate output scalars, without retention, release or nonlocal exits."}}
				if linkage == "cpp" {
					f.Contract.Header = "out_fields.hpp"
					f.Contract.Symbol = "out_fields::fields"
					if status {
						f.Contract.Symbol = "out_fields::status"
					}
					f.Contract.TemplateArguments = []kir.Type{typ}
				}
				functions = append(functions, f)
				if typ == kir.TypeU64 && status {
					f.Name = linkage + "Reverse"
					f.Contract.OutputFields = []string{"alpha", "zeta"}
					functions = append(functions, f)
				}
			}
		}
	}
	for _, item := range []struct {
		name, symbol, mode string
		result             kir.Type
		order              []string
	}{
		{"Reset", "c_fields_reset", "", kir.TypeVoid, nil},
		{"Calls", "c_fields_calls", "", kir.TypeI32, nil},
		{"Next", "c_fields_next", "out-fields", outFieldsType(kir.TypeI32), []string{"zeta", "alpha"}},
		{"One", "c_fields_one", "out-fields", kir.RecordType([]kir.RecordField{{Name: "single", Type: kir.TypeU32}}), []string{"single"}},
	} {
		functions = append(functions, outBinding{Name: item.name, Result: item.result, Contract: kir.ForeignCPP{Header: "out_fields.h", Symbol: item.symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, NoEscape: item.mode != "", ResultPassing: item.mode, OutputFields: item.order, Safety: "trusted", TrustReason: "Synchronous fixture counter or nonretained scalar output."}})
	}
	return functions
}

func outFieldsSource() string {
	var names []string
	for _, f := range outFieldsBindings() {
		names = append(names, f.Name)
	}
	var source strings.Builder
	fmt.Fprintf(&source, `import cpp {%s} from "output";type Pair={zeta:int8;alpha:uint64};function Keep(p:Pair):Pair{return p;}function Evaluate(x:int64):int64{Reset();const order=[Next(),Next()];assert(order[0].zeta==int32(1));assert(order[0].alpha==uint64(2));assert(order[1].zeta==int32(2));assert(order[1].alpha==uint64(4));Next();assert(Calls()==int32(3));assert(One().single==uint32(7));let sum=uint64(0);for(let m=0;m<3;m++){const mode=int32(m);const status=mode==int32(1)?int32(-17):(mode==int32(2)?int32(29):int32(0));const second=mode==int32(0)?uint64(7):(mode==int32(2)?uint64(9):uint64(0));`, strings.Join(names, ","))
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
		for _, linkage := range []string{"c", "cpp"} {
			fmt.Fprintf(&source, `{const input=%s(x);const expected=mode==int32(0)?input:%s(0);const plain=%sField%s(input,mode);assert(plain.zeta==expected);assert(plain.alpha==second);let tagged=%sStatus%s(input,mode);assert(tagged.status==status);assert(tagged.value==plain);const copy=tagged;tagged.value.alpha=uint64(123);assert(copy.value.alpha==second);sum+=uint64(plain.zeta)+plain.alpha+uint64(copy.value.zeta)+copy.value.alpha+uint64(copy.status);}`, typ, typ, linkage, short, linkage, short)
		}
	}
	for _, linkage := range []string{"c", "cpp"} {
		fmt.Fprintf(&source, `{const reverse=%sReverse(uint64(x),mode);assert(reverse.status==status);assert(reverse.value.alpha==(mode==int32(0)?uint64(x):uint64(0)));assert(reverse.value.zeta==second);sum+=uint64(reverse.status)+reverse.value.alpha+reverse.value.zeta;}`, linkage)
	}
	source.WriteString(`const kept=Keep(cFieldi8(int8(x),mode));sum+=kept.alpha+uint64(kept.zeta);}return int64(sum);}function result():int64{return Evaluate(1);}`)
	return source.String()
}
