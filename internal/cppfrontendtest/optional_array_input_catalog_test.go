package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func optionalArrayInputBindings() []outBinding {
	var bindings []outBinding
	for _, path := range []string{"c", "cpp"} {
		add := func(name, symbol string, parameters []kir.Value, result kir.Type, mode string, template kir.Type, resultMode string) {
			f := outBinding{Name: path + name, Parameters: parameters, Result: result, Contract: kir.ForeignCPP{
				Header: "optional_array_input.h", Symbol: "c_option_" + symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true,
				Safety: "trusted", TrustReason: "Fixture reads only the declared array extent or count, handles null and zero length, retains no address and keeps returned input storage valid through the immediate copy.",
			}}
			if mode != "" {
				f.Contract.ParameterPassing = []string{mode}
				f.Contract.NoEscape = true
			}
			if path == "cpp" {
				f.Contract.Header = "optional_array_input.hpp"
				f.Contract.Symbol = "optional_array_input::" + symbol
				f.Contract.LanguageLinkage = "cpp"
				if template != "" {
					f.Contract.Symbol = "optional_array_input::" + strings.TrimSuffix(symbol, "_"+string(template))
					f.Contract.TemplateArguments = []kir.Type{template}
				}
				if symbol == "calls" {
					f.Contract.Symbol = "optional_array_input::callCount"
				}
				if symbol == "trace" {
					f.Contract.Symbol = "optional_array_input::markTrace"
				}
			}
			f.Contract.ResultPassing = resultMode
			if resultMode != "" {
				f.Contract.ResultLifetime = "until-copy"
			}
			bindings = append(bindings, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			value := optionalPointerType(kir.ArrayType(3, typ))
			input := []kir.Value{{Name: "input", Type: value}}
			suffix := string(typ)
			add("Sum"+suffix, "sum_"+suffix, input, kir.TypeU64, "optional-array-const-pointer", typ, "")
			add("Counted"+suffix, "counted_"+suffix, input, kir.TypeU64, "optional-array-const-buffer", typ, "")
			add("Echo"+suffix, "echo_"+suffix, input, value, "optional-array-const-pointer", typ, "optional-array-const-pointer-copy")
		}
		zero := optionalPointerType(kir.ArrayType(0, kir.TypeU8))
		large := optionalPointerType(kir.ArrayType(4095, kir.TypeU8))
		add("Empty", "empty", []kir.Value{{Name: "input", Type: zero}}, kir.TypeU64, "optional-array-const-pointer", "", "")
		add("CountedEmpty", "counted_u8", []kir.Value{{Name: "input", Type: zero}}, kir.TypeU64, "optional-array-const-buffer", kir.TypeU8, "")
		add("EchoEmpty", "echo_u8", []kir.Value{{Name: "input", Type: zero}}, zero, "optional-array-const-pointer", kir.TypeU8, "optional-array-const-pointer-copy")
		add("CountedLarge", "counted_u8", []kir.Value{{Name: "input", Type: large}}, kir.TypeU64, "optional-array-const-buffer", kir.TypeU8, "")
		add("Mark", "mark", []kir.Value{{Name: "input", Type: kir.TypeU8}}, kir.TypeU8, "", "", "")
		add("Reset", "reset", nil, kir.TypeVoid, "", "", "")
		add("Calls", "calls", nil, kir.TypeU64, "", "", "")
		add("Trace", "trace", nil, kir.TypeU64, "", "", "")
	}
	return bindings
}

func optionalArrayInputSource() string {
	var names []string
	for _, f := range optionalArrayInputBindings() {
		names = append(names, f.Name)
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Evaluate(x:int64):int64{let sum=uint64(0);`, strings.Join(names, ","))
	for _, path := range []string{"c", "cpp"} {
		for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
			fmt.Fprintf(&s, `{let input={present:true,value:[%[3]s(x),%[3]s(7),%[3]s(11)]};
const absent={present:false,value:[%[3]s(x),%[3]s(7),%[3]s(11)]};
const expected=uint64(%[3]s(x))+uint64(19);
const raw=%[1]sSum%[2]s(input);const counted=%[1]sCounted%[2]s(input);
assert(raw==expected);assert(counted==expected);sum+=raw+counted;
assert(%[1]sSum%[2]s(absent)==uint64(37));assert(%[1]sCounted%[2]s(absent)==uint64(43));sum+=uint64(80);
const copied=%[1]sEcho%[2]s(input);assert(copied.present);assert(copied.value==input.value);
input.value[0]=%[3]s(0);assert(copied.value[0]==%[3]s(x));
for(const v of copied.value){sum+=uint64(v);}sum+=uint64(1);
const missing=%[1]sEcho%[2]s(absent);assert(!missing.present);assert(missing.value==[%[3]s(0),%[3]s(0),%[3]s(0)]);}
`, path, short, typ)
		}
		fmt.Fprintf(&s, `const empty%[1]s:[0]uint8=[];
const presentEmpty%[1]s={present:true,value:empty%[1]s};const absentEmpty%[1]s={present:false,value:empty%[1]s};
assert(%[1]sEmpty(presentEmpty%[1]s)==uint64(17));assert(%[1]sEmpty(absentEmpty%[1]s)==uint64(43));
assert(%[1]sCountedEmpty(presentEmpty%[1]s)==uint64(17));assert(%[1]sCountedEmpty(absentEmpty%[1]s)==uint64(43));
const some%[1]s=%[1]sEchoEmpty(presentEmpty%[1]s);const none%[1]s=%[1]sEchoEmpty(absentEmpty%[1]s);
assert(some%[1]s.present);assert(!none%[1]s.present);assert(len(some%[1]s.value)==0);assert(len(none%[1]s.value)==0);sum+=uint64(121);
const large%[1]s:[4095]uint8=repeat(uint8(x),4095);
const presentLarge%[1]s={present:true,value:large%[1]s};const absentLarge%[1]s={present:false,value:large%[1]s};
assert(%[1]sCountedLarge(presentLarge%[1]s)==uint64(4095)*uint64(uint8(x))+uint64(1));
assert(%[1]sCountedLarge(absentLarge%[1]s)==uint64(43));
sum+=uint64(4095)*uint64(uint8(x))+uint64(44);
%[1]sReset();assert(%[1]sCountedu8({present:true,value:[%[1]sMark(uint8(1)),%[1]sMark(uint8(2)),%[1]sMark(uint8(3))]})==uint64(7));
assert(%[1]sTrace()==uint64(123));assert(%[1]sCalls()==uint64(4));
%[1]sReset();assert(%[1]sCountedu8({present:false,value:[%[1]sMark(uint8(4)),%[1]sMark(uint8(5)),%[1]sMark(uint8(6))]})==uint64(43));
assert(%[1]sTrace()==uint64(456));assert(%[1]sCalls()==uint64(4));
%[1]sReset();if(false){%[1]sCountedEmpty(presentEmpty%[1]s);}assert(%[1]sCalls()==uint64(0));
`, path)
	}
	s.WriteString(`return int64(sum);}function result():int64{return Evaluate(1);}`)
	return s.String()
}
