package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func nestedMapCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{nestedMapEffects, false}}
	for _, source := range []string{
		`function result():int64{const inner=mapSet(new Map<string,int64>(),"leaf",42);const outer=mapSet(new Map<string,Map<string,int64>>(),"inside",inner);return mapGet(mapGet(outer,"inside").value,"leaf").value;}`,
		`function Copy<T extends comparable>(p:{lookup:Map<string,T>,value:T}):{lookup:Map<string,T>,value:T}{return p;}function result():int64{return 0;}`,
		`function result():int64{const xs:[0]Map<string,int64>=[];return arrayRead(xs,0).ok?1:0;}`,
		`function F<T extends comparable>(xs:Array<{items:Array<Map<string,T>>}>):int64{return len(xs);}function result():int64{return 0;}`,
		`function Ghost<P>():int64{return 42;}function Factory<T extends comparable>():()=>int64{return Ghost<{v:T,lookup:Map<string,int64>}>;}function result():int64{return Factory<int64>()();}`,
		`function result():int64{const xs:Array<()=>Map<string,int64>>=[():Map<string,int64>=>new Map<string,int64>(),null];return len((arrayRead(xs,1).value??(():Map<string,int64>=>new Map<string,int64>()))());}`,
		`type Row={words:Array<[2]string>,run:()=>Map<boolean,Array<float64>>};function Unused(rows:Array<Map<string,Row>>):void{}function result():int64{return 42;}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function F<T>(p:{lookup:Map<string,T>}):int64{return len(p.lookup);}`,
		`function F<T>(xs:Array<Map<string,T>>):int64{return len(xs);}`,
		`function F<T>(xs:Array<()=>Map<string,T>>):int64{return len(xs);}`,
		`function result():int64{const xs:Array<Map<string,Box<int64>>>=[];return len(xs);}`,
		`function result():int64{const m=new Map<string,Array<{owner:Box<int64>}>>();return len(m);}`,
		`function result():int64{const m=new Map<string,Map<string,Channel<int64>>>();return len(m);}`,
		`function result():int64{const xs:Array<()=>Map<string,Box<int64>>>=[];return len(xs);}`,
		`function F<T extends comparable>(xs:Array<Map<string,T>>,m:Map<string,T>):boolean{return includes(xs,m);}`,
		`function F<T extends comparable>(m:Map<string,T>):boolean{return m==m;}`,
		`function F<T extends comparable>(p:{lookup:Map<string,T>}):boolean{return p==p;}`,
		`function F<T extends comparable,U extends comparable=Map<string,T>>(v:T):T{return v;}`,
		`function F<T extends comparable>(xs:Array<Map<string,T>>):Array<Map<string,T>>{return toSorted(xs);}`,
		`function result():int64{const m=new Map<float64,Map<string,int64>>();return len(m);}`,
	} {
		if !strings.Contains(source, "function result") {
			source += `function result():int64{return 0;}`
		}
		cases = append(cases, compilerMemoryCase{source, true})
	}
	deep := strings.Repeat("Map<string,", 36) + "int64" + strings.Repeat(">", 36)
	cases = append(cases, compilerMemoryCase{`function F(value:` + deep + `):void{}function result():int64{return 0;}`, true})
	return cases
}
func testNestedMapRejections(t *testing.T) {
	for _, c := range nestedMapCompilerInputs() {
		if !c.reject {
			continue
		}
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid nested Map emitted native code", err)
		}
	}
	for _, typ := range []string{"Array<Map<string,int64>>", "[0]Map<string,int64>", "{lookup:Map<string,int64>}", "Map<string,Map<string,int64>>"} {
		out, err := generateCPPImport(t, `function F(value:`+typ+`):void{}function result():int64{return 0;}`, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 8, FreestandingMaxRecordFields: 8})
		if err == nil || len(out) != 0 {
			t.Fatal("nested Map bypassed hosted policy", typ, err)
		}
	}
}
