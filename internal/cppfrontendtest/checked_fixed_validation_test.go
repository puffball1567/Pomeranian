package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func checkedFixedCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{checkedFixedEffects, false}}
	for _, source := range []string{
		`function F<T extends comparable>(xs:[2]T,v:T,i:int64):{ok:boolean,value:[2]T}{return arrayWrite(xs,i,v);}function result():int64{return 0;}`,
		`function result():int64{const empty:[0]int64=[];return arrayRead(empty,-1).ok?1:0;}`,
		`function result():int64{const xs:[2]int64=[20,22];const r=arrayWrite(xs,uint64(-1),7);return arrayRead(r.value,1).value;}`,
		`function result():int64{const xs:[1]{items:Array<string>}=[{items:["owned"]}];return arrayRead(xs,0).value.items.length;}`,
		`function Identity(v:int64):int64{return v;}function result():int64{const xs:[1](v:int64)=>int64=[Identity];return (arrayRead(xs,99).value??Identity)(42);}`,
		`function result():int64{const xs:[4096]int64=repeat(0,4096);return arrayRead(xs,uint64(-1)).ok?1:0;}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function F<T>(xs:[0]T):T{return arrayRead(xs,0).value;}`,
		`function F<T>(xs:[1]T,v:T):[1]T{return arrayWrite(xs,0,v).value;}`,
		`function result():int64{return arrayRead([],0).value;}`,
		`function result():int64{return arrayRead([1],true).value;}`,
		`function result():int64{return arrayRead([1],1.0).value;}`,
		`function result():int64{return arrayRead([1],"0").value;}`,
		`function result():int64{return arrayRead<int64>([1],0).value;}`,
		`function result():int64{return arrayWrite<int64>([1],0,2).value[0];}`,
		`function result():int64{arrayRead([1]);return 0;}`,
		`function result():int64{arrayRead([1],0,1);return 0;}`,
		`function result():int64{arrayWrite([1],0);return 0;}`,
		`function result():int64{arrayWrite([1],0,2,3);return 0;}`,
		`function result():int64{arrayWrite([1],0,true);return 0;}`,
		`function result():int64{arrayWrite([1],uint64(0),"bad");return 0;}`,
		`function result():int64{const r:{ok:boolean,value:string}=arrayRead([1],0);return 0;}`,
		`function result():int64{const r:{ok:boolean,value:[1]int64}=arrayWrite([1,2],0,3);return 0;}`,
		`function result():int64{const xs:[0]Map<string,Box<int64>>=[];return arrayRead(xs,0).ok?1:0;}`,
	} {
		if !strings.Contains(source, "function result") {
			source += `function result():int64{return 0;}`
		}
		cases = append(cases, compilerMemoryCase{source, true})
	}
	return cases
}
func testCheckedFixedOwnershipRejections(t *testing.T) {
	const helpers = `function Input(owner:Box<int64>):[1]int64{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let moved=owner;return boxRead(moved);}`
	for _, body := range []string{`return arrayRead(Input(owner),Drop(owner)).value+Drop(owner);`, `return arrayWrite(Input(owner),Drop(owner),Drop(owner)).value[0];`, `const n=Drop(owner);return arrayRead(Input(owner),n).value;`} {
		out, err := generateCPPImport(t, helpers+`function result():int64{let owner=box(0);`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("checked access hid owner conflict", err)
		}
	}
}
