package cppfrontendtest

import "testing"

const arrayCapturesSource = `function Plus(v:int64):int64{return v+1;}
function Evaluate(x:int64):int64{
 const base=x;const rows=[2,3];const info={offset:4};const plus=Plus;
 const callback=(v:int64,i:int64):int64=>plus(v)+base+rows[i]+info.offset;
 const source:int64[2]=[1,2];const mapped=map(source,callback);
 let total=mapped[0]+mapped[1];
 {const base=999;const rows=[8,9];const info={offset:77};total+=map(source,callback)[1];}
 const left=reduce(source,(sum:int64,v:int64,i:int64):int64=>sum*3+v+base+i,0);
 const right=reduceRight(source,(sum:int64,v:int64,i:int64):int64=>sum*3+v+base+i,0);
 total+=left+right;
 const limit=2;
 assert(every(source,(v:int64):boolean=>v<=limit));
 assert(some(source,(v:int64):boolean=>v==limit));
 assert(findIndex(source,(v:int64):boolean=>v==limit)==1);
 const repeated:int64[3]=[2,1,2];
 assert(findLastIndex(repeated,(v:int64):boolean=>v==limit)==2);
 assert(countIf(repeated,(v:int64,i:int64):boolean=>v==limit&&i!=1)==2);
 forEach(source,(v:int64,i:int64):void=>assert(v==i+limit-1));
 const suffix="!";const strings=map(["a","bb"],(s:string):string=>s+suffix);
 assert(strings==["a!","bb!"]);
 const empty:[0]int64=[];
 assert(len(map(empty,(v:int64):int64=>v+base))==0);
 assert(reduce(empty,(sum:int64,v:int64):int64=>sum+v+base,7)==7);
 forEach(empty,(v:int64):void=>assert(v==base));
 const tiny=uint8(2);const narrow=reduce([uint8(1)],(s:uint8,v:uint8):uint8=>s+v+tiny,0);assert(narrow==uint8(3));
 const nested=map(source,(v:int64):[2]int64=>{const copy=v;const row:int64[2]=[3,4];return map(row,(w:int64):int64=>w+copy+base);});
 total+=nested[1][0];
 const defaulted=(v:int64=base):int64=>v+base;
 total+=map([int64(1)],defaulted)[0];
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayCapturesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayCapturesSource, func(x int64) int64 {
		base := x
		rows := [2]int64{2, 3}
		offset := int64(4)
		callback := func(v int64, i int) int64 { return v + 1 + base + rows[i] + offset }
		source := [2]int64{1, 2}
		var mapped [2]int64
		for i, v := range source {
			mapped[i] = callback(v, i)
		}
		total := mapped[0] + mapped[1] + callback(source[1], 1)
		var left, right int64
		for i, v := range source {
			left = left*3 + v + base + int64(i)
		}
		for i := len(source) - 1; i >= 0; i-- {
			right = right*3 + source[i] + base + int64(i)
		}
		return total + left + right + (3 + 2 + base) + (1 + base)
	})
}

func TestCPPFrontendArrayCapturesRejections(t *testing.T) {
	for _, body := range []string{
		`let base=1;map([1],(v:int64):int64=>v+base);`,
		`map([1],(v:int64):int64=>v+base);const base=1;`,
		`const base=1;map([1],(v:int64):int64=>{base=2;return v;});`,
		`const values=[1];forEach([1],(v:int64):void=>{values[0]=v;});`,
		`const base=1;map([1],(v:uint8):int64=>base);`,
		`const base=1;map([1],(v:int64):int64=>v+base,2);`,
		`const base=1;reduce([1],(s:int64,v:int64):int64=>s+v+base,0,2);`,
		`const base=1;const f=(v:int64):int64=>v+base;let copy=f;map([1],copy);`,
		`const base=1;map([1],(v:int64):()=>int64=>():int64=>v+base);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid callback capture: %s", body)
		}
	}
}

func TestCPPFrontendArrayCapturesTraps(t *testing.T) {
	for _, body := range []string{
		`const values=[1];map([int64(1)],(i:int64):int64=>values[i]);`,
		`const base=1;const values:int64[2]=[1,2];forEach(values,(v:int64):void=>assert(v==base));`,
		`const base=1;const empty:[0]int64=[];reduce(empty,(s:int64,v:int64):int64=>s+v+base,int64(1)/0);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
