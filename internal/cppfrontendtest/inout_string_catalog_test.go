package cppfrontendtest

import "github.com/puffball1567/pomeranian/kir"

func inoutStringBindings() []outBinding {
	var bindings []outBinding
	add := func(name, symbol, mode string, typ kir.Type) {
		bindings = append(bindings, outBinding{
			Name: name,
			Parameters: []kir.Value{
				{Name: "input", Type: typ},
				{Name: "suffix", Type: kir.TypeString},
			},
			Result: typ,
			Contract: kir.ForeignCPP{
				Header:           "string_inout.hpp",
				Symbol:           "string_inout::" + symbol,
				LanguageLinkage:  "cpp",
				Effects:          "stateful",
				NoThrow:          true,
				Safety:           "trusted",
				TrustReason:      "Fixture mutates only its call-scoped owning string snapshot and retains no references.",
				ResultPassing:    mode,
				ParameterPassing: []string{"value", "string-const-ref"},
				NoEscape:         true,
			},
		})
	}
	add("Append", "append", "inout-ref", kir.TypeString)
	add("AppendWords", "append_words", "inout-array-ref", kir.ArrayType(3, kir.TypeString))
	add("PartialWords", "partial_words", "inout-array-ref", kir.ArrayType(3, kir.TypeString))
	add("EmptyWords", "empty_words", "inout-array-ref", kir.ArrayType(0, kir.TypeString))
	for _, item := range []struct {
		name, native string
		result       kir.Type
	}{{"Reset", "reset", kir.TypeVoid}, {"Calls", "count", kir.TypeU64}} {
		bindings = append(bindings, outBinding{Name: item.name, Result: item.result, Contract: kir.ForeignCPP{
			Header: "string_inout.hpp", Symbol: "string_inout::" + item.native,
			LanguageLinkage: "cpp", Effects: "stateful", NoThrow: true,
			Safety: "trusted", TrustReason: "Synchronous fixture call counter.",
		}})
	}
	return bindings
}

const inoutStringSource = `import cpp {Append,AppendWords,PartialWords,EmptyWords,Reset,Calls} from "output";
function Evaluate(x:int64):int64{
 const original="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(x)+"\0Z";
 const suffix="!\0?";
 const changed=Append(original,suffix);assert(original!=changed);assert(changed==original+suffix);
 const words=[original,"a\0z",""];const snapshot=words;
 const all=AppendWords(words,suffix);assert(words==snapshot);
 assert(all==[original+suffix,"a\0z"+suffix,suffix]);
 const partial=PartialWords(words,suffix);assert(words==snapshot);
 assert(partial==[original+suffix,"a\0z",""]);
 const empty:[0]string=[];assert(len(EmptyWords(empty,suffix))==0);
 let sum=uint64(len(changed));
 for(const byte of changed){sum+=uint64(byte);}
 for(const word of all){for(const byte of word){sum+=uint64(byte);}}
 for(const word of partial){for(const byte of word){sum+=uint64(byte);}}
 Reset();Append(original,suffix);EmptyWords(empty,suffix);assert(Calls()==uint64(2));
 return int64(sum);
}function result():int64{return Evaluate(1);}`
