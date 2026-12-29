package cppfrontendtest

import "testing"

func TestCPPFrontendArraySortCompareRejections(t *testing.T) {
	for _, body := range []string{
		`toSorted([1],(a:int64,b:int64):boolean=>a<b);`,
		`toSorted([1],(a:int64,b:int64):uint64=>0);`,
		`toSorted([1],(a:int64,b:int64):void=>{});`,
		`toSorted([1],(a:int64):int64=>a);`,
		`toSorted([1],(a:int64,b:int64,i:int64):int64=>i);`,
		`toSorted([1],(a:uint8,b:uint8):int64=>0);`,
		`toSorted([1],(a:int64,b:int64):int64=>0,1);`,
		`toSorted(1,(a:int64,b:int64):int64=>0);`,
		`toSorted([],(a:int64,b:int64):int64=>0);`,
		`const a:[2]int64=toSorted([1],(a:int64,b:int64):int64=>0);`,
		`let direction=1;toSorted([1],(a:int64,b:int64):int64=>direction);`,
		`const a:[2]uint8=toSorted([0,256],(a:uint8,b:uint8):int64=>0);`,
	} {
		out, d, err := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid comparator accepted: %s", body)
		}
	}
}

func TestCPPFrontendArraySortCompareTraps(t *testing.T) {
	for _, body := range []string{
		`const absent:(a:int64,b:int64)=>int64=null;const values:int64[2]=[1,2];toSorted(values,absent);`,
		`const values:int64[2]=[1,2];toSorted(values,(a:int64,b:int64):int64=>1/0);`,
		`toSorted([int64(1)/0],(a:int64,b:int64):int64=>0);`,
		`const empty:[0]int64=[];const callbacks:[0](a:int64,b:int64)=>int64=[];let i=0;toSorted(empty,callbacks[i]);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArraySortCompareShadowing(t *testing.T) {
	checkScalarLoopDifferential(t, `function toSorted(a:int64,b:int64):int64{return a+b;}
function Evaluate(x:int64):int64{const moduleValue=toSorted(x,3);{const toSorted=(a:int64,b:int64):int64=>a-b;return moduleValue+toSorted(x,1);}}
function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x*2 + 2 })
}

func TestCPPFrontendArraySortCompareCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{arraySortCompareSource, false},
		{`function result():int64{const values:int64[2]=[1,2];toSorted(values,(a:int64,b:int64):boolean=>a<b);return 0;}`, true},
		{`function result():int64{let n=1;const values:int64[2]=[1,2];toSorted(values,(a:int64,b:int64):int64=>n);return 0;}`, true},
	})
}
