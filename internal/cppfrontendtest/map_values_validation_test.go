package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func mapValueCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{mapValueEffects, false}, {mapValueKeysSource(), false}}
	for _, s := range []string{
		`function result():int64{const m=new Map<string,Array<string>>([{key:"a",value:["owned"]}]);return mapGet(m,"a").value.length;}`,
		`function result():int64{const m=new Map<int64,[2]string>([]);return len(mapGet(m,0).value);}`,
		`function F<T extends comparable>(m:Map<string,T>,v:T):Map<string,T>{return mapSet(m,"v",v);}function result():int64{return 0;}`,
		`function F<T extends comparable>(m:Map<string,{items:Array<T>}>):Array<{items:Array<T>}>{return mapValues(m);}function result():int64{return 0;}`,
		`type Deep={words:Array<[2]string>,callback:(x:float32)=>[2]float64};function Unused(table:Map<string,Deep>):void{}function result():int64{return 42;}`,
	} {
		cases = append(cases, compilerMemoryCase{s, false})
	}
	for _, s := range []string{
		`function F<T>(m:Map<string,T>):int64{return len(m);}`,
		`function F<T>(m:Map<string,[0]T>):int64{return len(m);}`,
		`function F<K extends comparable>(m:Map<K,int64>):int64{return len(m);}`,
		`function result():int64{const m=new Map<string,Box<int64>>();return len(m);}`,
		`function result():int64{const m=new Map<string,{owner:Box<int64>}>();return len(m);}`,
		`function result():int64{const m=new Map<string,Array<Box<int64>>>();return len(m);}`,
		`function result():int64{const m=new Map<string,Map<string,Box<int64>>>();return len(m);}`,
		`function result():int64{const m=new Map<string,(v:Channel<int64>)=>int64>();return len(m);}`,
		`function result():int64{const m=new Map<float64,Array<int64>>();return len(m);}`,
		`function result():int64{const m=new Map<string,[2]int64>();return mapSet(m,"x",[1]).size;}`,
		`function result():int64{const m=new Map<string,Array<int64>>();mapSet(m,"x",["incompatible"]);return 0;}`,
		`function result():int64{const m=new Map<string,{items:Array<int64>}>();mapSet(m,"x",{items:[1],extra:2});return 0;}`,
		`function result():int64{const m=new Map<string,[0]int64>();const other=new Map<string,[1]int64>();mapMerge(m,other);return 0;}`,
		`function result():int64{const entries:Array<{key:string,value:[1]int64}>=[];const m=new Map<string,[2]int64>(entries);return len(m);}`,
	} {
		if s[:10] == "function F" {
			s += `function result():int64{return 0;}`
		}
		cases = append(cases, compilerMemoryCase{s, true})
	}
	return cases
}
func testMapValueRejections(t *testing.T) {
	for _, c := range mapValueCompilerInputs() {
		if !c.reject {
			continue
		}
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid Map value emitted native code", err)
		}
	}
	for _, typ := range []string{"[0]int64", "Array<int64>", "{items:Array<string>}", "(v:int64)=>int64"} {
		out, err := generateCPPImport(t, `function F(m:Map<string,`+typ+`>):void{}function result():int64{return 0;}`, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 8, FreestandingMaxRecordFields: 8})
		if err == nil || len(out) != 0 {
			t.Fatal("Map escaped hosted profile", typ, err)
		}
	}
	const source = `function Input(owner:Box<int64>):Map<int64,{value:int64}>{return mapSet(new Map<int64,{value:int64}>(),0,{value:boxRead(owner)});}function Drop(owner:Box<int64>):int64{let moved=owner;return boxRead(moved);}function result():int64{let owner:Box<int64>=box(1);return mapGet(Input(owner),0).value.value+Drop(owner);}`
	out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
	if err == nil || len(out) != 0 {
		t.Fatal("aggregate Map hid conflicting owner use", err)
	}
}
