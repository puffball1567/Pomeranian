package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const resultConstantsComposition = `type Count=uint16;type Parsed={ok:boolean;value:Count};
const PARSED:Parsed=parseInteger<Count>(TEXT,16);const TEXT:string="+03";
const SIZE:Count=PARSED.ok?checkedAdd(PARSED.value,uint16(1)).value:0;
type Row=[SIZE]int64;const DEFAULT:Row=repeat(7,SIZE);
const LIMIT:{overflow:boolean;value:int8}=checkedMul(int8(-128),int8(-1));
const READY:boolean=PARSED.ok&&LIMIT.overflow;
function Evaluate(x:int64):int64{
 staticAssert(READY);let values=DEFAULT;values[1]+=x;
 const copies=repeat(x,parseInteger<uint8>("2").value);
 const cut=slice(values,checkedSub(uint8(2),uint8(1)).value,PARSED.value);
 const flatValues=flat([[[x]]],checkedAdd(uint8(1),uint8(1)).value);
 const saved=LIMIT;let changed=saved;changed.value=1;
 return cut[0]+cut[1]+copies[1]+flatValues[0]+int64(saved.value)+int64(SIZE);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendResultConstantsFreestanding(t *testing.T) {
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 8, FreestandingMaxRecordFields: 2}, strings.NewReader(resultConstantsComposition))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		values := [4]int64{7, 7, 7, 7}
		values[1] += x
		return values[1] + values[2] + x + x - 128 + 4
	})
}

func TestCPPFrontendResultConstantsRejections(t *testing.T) {
	for _, source := range []string{
		`const R:{overflow:boolean;value:int64}=checkedAdd(1,true);`,
		`const R:{overflow:boolean;value:int64}=checkedSub(int8(1),int16(1));`,
		`const R:int64=checkedMul(1,2);`, `const R:{overflow:boolean;value:int64}=checkedMul(1);`,
		`const R:{overflow:boolean;value:int64}=checkedMul(0,1/0);`,
		`const R:{overflow:boolean;value:int64}=checkedAdd(1,F());function F():int64{return 1;}`,
		`const R:{overflow:boolean;value:int64}=checkedAdd(1,2);function checkedAdd(a:int64,b:int64):{overflow:boolean;value:int64}{return {overflow:false,value:a};}`,
		`const R:{overflow:boolean;value:int64}=checkedAdd(R.value,1);`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>("1",1);`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>("",37);`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>("1",-1);`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>("1",true);`,
		`const R:{ok:boolean;value:int64}=parseInteger<boolean>("1");`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>(1);`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>(F());function F():string{return "1";}`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>("1",R.value);`,
		`function F():int64{return 1;}function Bad():void{repeat(1,checkedAdd(1,true?1:F()).value);}`,
		`function F():string{return "1";}function Bad():void{repeat(1,parseInteger<int64>(true?"1":F()).value);}`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid result constant accepted: %s", source)
		}
	}
	for _, source := range []string{
		`const R:{ok:boolean;value:int64}=false?parseInteger<int64>("1",1):{ok:true,value:2};`,
		`const R:{overflow:boolean;value:int64}=false?checkedMul(int64(1),int64(1)/0):{overflow:false,value:2};`,
		`const R:{ok:boolean;value:int64}=parseInteger<int64>("no");`,
	} {
		if _, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return R.value;}`); err != nil {
			t.Fatalf("valid result rejected: %v %s", err, d)
		}
	}
}

func TestCPPFrontendResultConstantsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{resultConstantsComposition, false},
		{`const R:{ok:boolean;value:int64}=parseInteger<int64>("1",1);function result():int64{return 0;}`, true},
		{`const R:{overflow:boolean;value:int64}=checkedMul(0,1/0);function result():int64{return 0;}`, true},
		{`const R:{ok:boolean;value:int64}=parseInteger<int64>("1",R.value);function result():int64{return 0;}`, true},
	})
}
