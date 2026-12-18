package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func outMixedType(typ kir.Type, n uint64) kir.Type {
	return kir.RecordType([]kir.RecordField{{Name: "data", Type: kir.ArrayType(n, typ)}, {Name: "tail", Type: kir.ArrayType(2, kir.TypeU16)}, {Name: "written", Type: kir.TypeU32}})
}

func outMixedBindings() []outBinding {
	var functions []outBinding
	for _, path := range []string{"c", "cpp", "ref"} {
		add := func(name string, typ kir.Type, n uint64, status bool) {
			mode, symbol, result := "out-fields", "plain", outMixedType(typ, n)
			if status {
				mode, symbol, result = "out-fields-status", "status", outStatusType(kir.TypeI32, result)
			}
			f := outBinding{Name: path + name, Parameters: []kir.Value{{Name: "input", Type: typ}, {Name: "mode", Type: kir.TypeI32}}, Result: result, Contract: kir.ForeignCPP{Header: "out_mixed.h", Symbol: "c_mixed_" + symbol + "_" + string(typ), LanguageLinkage: "c", Effects: "stateful", NoThrow: true, NoEscape: true, ResultPassing: mode, OutputFields: []string{"tail", "written", "data"}, OutputPassing: []string{"buffer", "pointer", "buffer"}, Safety: "trusted", TrustReason: "Synchronous bounded writes to separate scalar and buffer outputs, without retention, release or nonlocal exits."}}
			if path != "c" {
				f.Contract.Header = "out_mixed.hpp"
				f.Contract.LanguageLinkage = "cpp"
				f.Contract.TemplateArguments = []kir.Type{typ}
				if path == "ref" {
					symbol = "ref_" + symbol
					f.Contract.OutputPassing[1] = "reference"
				}
				f.Contract.Symbol = "out_mixed::" + symbol
			}
			functions = append(functions, f)
		}
		for _, typ := range []kir.Type{kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
			add("Plain"+string(typ), typ, 3, false)
			add("Status"+string(typ), typ, 3, true)
		}
		for _, n := range []uint64{0, 4092} {
			add(fmt.Sprintf("Size%d", n), kir.TypeU8, n, true)
		}
	}
	return functions
}

func outMixedSource() string {
	var names []string
	for _, f := range outMixedBindings() {
		names = append(names, f.Name)
	}
	var source strings.Builder
	fmt.Fprintf(&source, `import cpp {%s} from "output";
type Batch={data:[3]int8;tail:[2]uint16;written:uint32};
function Keep(v:Batch):Batch{return v;}
function Evaluate(x:int64):int64{
  let sum=uint64(0);
  for(let m=0;m<3;m++){
    const mode=int32(m);
    const status=mode==int32(1)?int32(-17):(mode==int32(2)?int32(29):int32(0));
    const count=mode==int32(0)?uint32(3):(mode==int32(2)?uint32(1):uint32(0));
    const tailFirst=mode==int32(0)?uint16(11):uint16(0);
    const tailLast=mode==int32(0)?uint16(11):(mode==int32(2)?uint16(13):uint16(0));
`, strings.Join(names, ","))
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(typ, "uint", "u"), "int", "i")
		for _, path := range []string{"c", "cpp", "ref"} {
			fmt.Fprintf(&source, `{const input=%s(x);const first=mode==int32(0)?input:%s(0);const last=mode==int32(1)?%s(0):input;
const plain=%sPlain%s(input,mode);assert(plain.data==[first,first,last]);assert(plain.tail==[tailFirst,tailLast]);assert(plain.written==count);
let tagged=%sStatus%s(input,mode);assert(tagged.status==status);assert(tagged.value==plain);const copy=tagged;
tagged.value.data[0]=%s(0);tagged.value.tail[1]=uint16(0);assert(copy.value==plain);
sum+=uint64(copy.status)+uint64(plain.written)+uint64(copy.value.written);
for(const v of plain.data){sum+=uint64(v);}for(const v of copy.value.data){sum+=uint64(v);}
for(const v of plain.tail){sum+=uint64(v);}for(const v of copy.value.tail){sum+=uint64(v);}}
`, typ, typ, typ, path, short, path, short, typ)
		}
	}
	for _, path := range []string{"c", "cpp", "ref"} {
		for _, n := range []int{0, 4092} {
			fmt.Fprintf(&source, `{const r=%sSize%d(uint8(x),mode);assert(r.status==status);assert(r.value.tail==[tailFirst,tailLast]);
assert(r.value.written==(mode==int32(0)?uint32(%d):(mode==int32(2)&&%d>0?uint32(1):uint32(0))));
for(let i=0;i<len(r.value.data);i++){const expected=mode==int32(0)||(mode==int32(2)&&i==%d)?uint8(x):uint8(0);assert(r.value.data[i]==expected);sum+=uint64(r.value.data[i]);}
sum+=uint64(r.status)+uint64(r.value.written)+uint64(r.value.tail[0])+uint64(r.value.tail[1]);}
`, path, n, n, n, n-1)
		}
	}
	source.WriteString(`const kept=Keep(cPlaini8(int8(x),mode));sum+=uint64(kept.written);
}return int64(sum);}function result():int64{return Evaluate(1);}`)
	return source.String()
}
