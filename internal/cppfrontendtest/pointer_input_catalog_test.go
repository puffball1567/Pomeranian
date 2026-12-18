package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func pointerInputBindings() []outBinding {
	var bindings []outBinding
	for _, path := range []string{"c", "cpp"} {
		add := func(name, symbol string, typ, result kir.Type, mode string, template kir.Type, resultMode string) {
			f := outBinding{Name: path + name, Result: result, Contract: kir.ForeignCPP{
				Header: "pointer_input.h", Symbol: "c_input_" + symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true,
				Safety: "trusted", TrustReason: "Fixture only reads the declared input extent, retains no pointer after wrapper completion and keeps returned input storage valid through the immediate copy; outputs write one initialized integer.",
			}}
			if mode != "" {
				f.Parameters = []kir.Value{{Name: "input", Type: typ}}
				f.Contract.ParameterPassing = []string{mode}
				f.Contract.NoEscape = true
			}
			if path == "cpp" {
				f.Contract.Header = "pointer_input.hpp"
				f.Contract.Symbol = "pointer_input::" + symbol
				f.Contract.LanguageLinkage = "cpp"
				if template != "" {
					f.Contract.Symbol = "pointer_input::" + strings.TrimSuffix(symbol, "_"+string(template))
					f.Contract.TemplateArguments = []kir.Type{template}
				}
			}
			f.Contract.ResultPassing = resultMode
			if strings.HasSuffix(resultMode, "pointer-copy") {
				f.Contract.ResultLifetime = "until-copy"
			}
			if resultMode == "out-value" {
				f.Contract.NativeArgumentOrder = []int{1, 0}
			}
			bindings = append(bindings, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			suffix := string(typ)
			add("Read"+suffix, "read_"+suffix, typ, typ, "value-const-pointer", typ, "")
			add("Maybe"+suffix, "read_"+suffix, optionalPointerType(typ), typ, "optional-value-const-pointer", typ, "")
			add("Echo"+suffix, "echo_"+suffix, typ, typ, "value-const-pointer", typ, "value-const-pointer-copy")
			add("MaybeEcho"+suffix, "echo_"+suffix, optionalPointerType(typ), optionalPointerType(typ), "optional-value-const-pointer", typ, "optional-value-const-pointer-copy")
			add("Array"+suffix, "echo_"+suffix, kir.ArrayType(3, typ), kir.ArrayType(3, typ), "array-const-pointer", typ, "array-const-pointer-copy")
			add("Sum"+suffix, "sum_"+suffix, kir.ArrayType(3, typ), kir.TypeU64, "array-const-pointer", typ, "")
			add("Out"+suffix, "out_"+suffix, optionalPointerType(typ), typ, "optional-value-const-pointer", typ, "out-value")
		}
		add("Large", "large", kir.ArrayType(4096, kir.TypeU8), kir.TypeU64, "array-const-pointer", "", "")
		add("Empty", "empty", kir.ArrayType(0, kir.TypeU8), kir.TypeU64, "array-const-pointer", "", "")
		add("EmptyEcho", "echo_u8", kir.ArrayType(0, kir.TypeU8), kir.ArrayType(0, kir.TypeU8), "array-const-pointer", kir.TypeU8, "array-const-pointer-copy")
		add("Reset", "reset", "", kir.TypeVoid, "", "", "")
		add("Calls", "count", "", kir.TypeU64, "", "", "")
	}
	return bindings
}

func pointerInputSource() string {
	var names []string
	for _, f := range pointerInputBindings() {
		names = append(names, f.Name)
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Evaluate(x:int64):int64{let sum=uint64(0);`, strings.Join(names, ","))
	for _, path := range []string{"c", "cpp"} {
		for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
			fmt.Fprintf(&s, `{let input=%s(x);const a=%sRead%s(input);assert(a==input);sum+=uint64(a);
let option={present:true,value:input};const kept=option;
const b=%sMaybe%s(option);assert(b==input);sum+=uint64(b);option.present=false;
const absent=%sMaybe%s(option);assert(absent==%s(7));sum+=uint64(absent);assert(option.value==input);
const e=%sEcho%s(input);input=%s(0);assert(e==%s(x));sum+=uint64(e);
const copied=%sMaybeEcho%s(kept);assert(copied.present);assert(copied.value==%s(x));sum+=uint64(copied.value);
const missing=%sMaybeEcho%s(option);assert(!missing.present);assert(missing.value==%s(0));
let values=[%s(x),%s(7),%s(11)];const array=%sArray%s(values);values[0]=%s(0);assert(array[0]==%s(x));
for(const v of array){sum+=uint64(v);}sum+=%sSum%s(array);
const out=%sOut%s(kept);assert(out==kept.value);sum+=uint64(out);
const fallback=%sOut%s(option);assert(fallback==%s(7));sum+=uint64(fallback);}
`, typ, path, short, path, short, path, short, typ, path, short, typ, typ,
				path, short, typ, path, short, typ, typ, typ, typ, path, short, typ, typ,
				path, short, path, short, path, short, typ)
		}
		fmt.Fprintf(&s, `const large%s:[4096]uint8=repeat(uint8(x),4096);sum+=%sLarge(large%s);
const empty%s:[0]uint8=[];assert(%sEmpty(empty%s)==uint64(0));assert(len(%sEmptyEcho(empty%s))==0);
%sReset();assert(%sSumu8([%sReadu8(uint8(1)),%sReadu8(uint8(2)),%sReadu8(uint8(3))])==uint64(6));assert(%sCalls()==uint64(4));
%sReset();assert(%sMaybeu8({present:false,value:%sReadu8(uint8(19))})==uint8(7));assert(%sCalls()==uint64(2));
%sReset();%sEmpty(empty%s);%sMaybeu8({present:false,value:uint8(0)});assert(%sCalls()==uint64(2));
`, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path, path)
	}
	s.WriteString(`return int64(sum);}function result():int64{return Evaluate(1);}`)
	return s.String()
}
