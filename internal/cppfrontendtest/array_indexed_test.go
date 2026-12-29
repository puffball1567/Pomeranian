package cppfrontendtest

import "testing"

const arrayIndexedSource = `function Evaluate(x:int64):int64{
 const a=[x,x+1,x+2];
 const mapped=map(a,(v:int64,i:int64):int64=>v+i*10);
 const left=reduce(a,(s:int64,v:int64,i:int64):int64=>s*3+v+i,x);
 const right=reduceRight(a,(s:int64,v:int64,i:int64):int64=>s*3+v+i,x);
 const ordinary=reduceRight(a,(s:int64,v:int64):int64=>s*3+v,x);
 const first=findIndex(a,(v:int64,i:int64):boolean=>i==1);
 const last=findLastIndex(a,(v:int64,i:int64):boolean=>i<2);
 const count=countIf(a,(v:int64,i:int64):boolean=>i!=1);
 const all=every(a,(v:int64,i:int64):boolean=>i<3);
 const any=some(a,(v:int64,i:int64):boolean=>i==2);
 const empty:[0]int64=[];const nilfold:(s:int64,v:int64,i:int64)=>int64=null;
 const seed=reduceRight(empty,nilfold,x);
 const small=reduceRight([uint8(1),uint8(2)],(s:uint8,v:uint8,i:int64):uint8=>s+v,0);
 const state=reduceRight(a,(s:{sum:int64},v:int64,i:int64):{sum:int64}=>({sum:s.sum*3+v+i}),{sum:x});
 return mapped[2]+left+right+ordinary+first+last+count+(all?1:0)+(any?1:0)+seed+int64(small)+state.sum;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayIndexedDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayIndexedSource, func(x int64) int64 {
		a := [3]int64{x, x + 1, x + 2}
		left, right, ordinary := x, x, x
		for i, v := range a {
			left = left*3 + v + int64(i)
		}
		for i := len(a) - 1; i >= 0; i-- {
			right = right*3 + a[i] + int64(i)
			ordinary = ordinary*3 + a[i]
		}
		return a[2] + 20 + left + right + ordinary + 1 + 1 + 2 + 1 + 1 + x + 3 + right
	})
}

func TestCPPFrontendArrayIndexedOrder(t *testing.T) {
	source := `function Predicate(v:int64,i:int64):boolean{if(i==2){return true;}return 1/0==0;}
	 function Evaluate(x:int64):int64{const values:int64[3]=[7,8,9];const pair:int64[2]=[7,8];return x+findLastIndex(values,Predicate)
  +(every(pair,(v:int64,i:int64):boolean=>i==0?false:1/0==0)?10:0)
  +(some(pair,(v:int64,i:int64):boolean=>i==0?true:1/0==0)?1:10);}
 function result():int64{return Evaluate(0);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 { return x + 3 })
}

func TestCPPFrontendArrayIndexedRejections(t *testing.T) {
	for _, body := range []string{
		`map([1],(v:int64,i:uint64):int64=>v);`,
		`countIf([1],(v:int64,i:boolean):boolean=>true);`,
		`reduceRight([1],(s:int64,v:int64,i:uint8):int64=>s,0);`,
		`reduceRight([1],(s:int64,v:int64):int64=>s);`,
		`reduceRight([1],(s:int64,v:int64):boolean=>true,0);`,
		`reduceRight([1],(s:uint8,v:int64,i:int64):uint8=>s,256);`,
		`reduceRight([1],(s:int64):int64=>s,0);`,
		`reduce([1],(s:int64,v:int64,i:int64,j:int64):int64=>s,0);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid indexed callback: %s", body)
		}
	}
}

func TestCPPFrontendArrayIndexedTraps(t *testing.T) {
	for _, body := range []string{
		`const cb:(s:int64,v:int64,i:int64)=>int64=null;reduceRight([int64(1)],cb,0);`,
		`const a:[0]int64=[];reduceRight(a,(s:int64,v:int64):int64=>s,int64(1)/0);`,
		`reduceRight([int64(1)/0],(s:int64,v:int64):int64=>s,0);`,
		`reduceRight([int64(1)],(s:int64,v:int64,i:int64):int64=>1/0,0);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
