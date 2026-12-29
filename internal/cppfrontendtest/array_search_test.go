package cppfrontendtest

import "testing"

const arraySearchSource = `function Evaluate(x:int64):int64{
 const a=[x,int64(0),x,int64(-1)];
 const negative=(v:int64):boolean=>v<0;
 const empty:[0]int64=[];const nilpred:(v:int64)=>boolean=null;
 const records=[{n:x},{n:int64(0)}];
 return findIndex(a,negative)*100+findLastIndex(a,negative)*10+countIf(a,negative)
   +findIndex(empty,nilpred)+findLastIndex(empty,nilpred)+countIf(empty,nilpred)
   +countIf(records,({n}:{n:int64}):boolean=>n==0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraySearchDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraySearchSource, func(x int64) int64 {
		a := [4]int64{x, 0, x, -1}
		first, last, count := int64(-1), int64(-1), int64(0)
		for i, v := range a {
			if v < 0 {
				if first < 0 {
					first = int64(i)
				}
				last = int64(i)
				count++
			}
		}
		zeros := int64(1)
		if x == 0 {
			zeros++
		}
		return first*100 + last*10 + count - 2 + zeros
	})
}

func TestCPPFrontendArraySearchOrder(t *testing.T) {
	source := `function Match(v:int64):boolean{if(v==1){return true;}return 1/0==0;}
 function Evaluate(x:int64):int64{
  const first:int64[2]=[1,0];const last:int64[2]=[0,1];const missing:int64[2]=[2,3];
  return x+findIndex(first,Match)+findLastIndex(last,Match)
   +findIndex(missing,(v:int64):boolean=>false)+findLastIndex(missing,(v:int64):boolean=>false);
 }function result():int64{return Evaluate(0);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 { return x - 1 })
}

func TestCPPFrontendArraySearchRejections(t *testing.T) {
	for _, name := range []string{"findIndex", "findLastIndex", "countIf"} {
		for _, args := range []string{`1,(v:int64):boolean=>true`, `[1],(v:int64):int64=>v`, `[1],(v:uint8):boolean=>true`, `[1]`, `[1],null`, `[1],(v:int64):boolean=>true,0`} {
			out, d, e := invoke(t, buildFrontend(t), `function result():int64{return `+name+`(`+args+`);}`)
			if e == nil || len(out) != 0 || d == "" {
				t.Fatalf("accepted invalid %s(%s)", name, args)
			}
		}
	}
}

func TestCPPFrontendArraySearchTraps(t *testing.T) {
	for _, name := range []string{"findIndex", "findLastIndex", "countIf"} {
		for _, body := range []string{
			`const cb:(v:int64)=>boolean=null;` + name + `([int64(1)],cb);`,
			name + `([int64(1)/0],(v:int64):boolean=>true);`,
			name + `([int64(0)],(v:int64):boolean=>1/0==0);`,
		} {
			t.Run(name+body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
		}
	}
	checkCPPFrontendTrap(t, `function Match(v:int64):boolean{if(v==1){return true;}return 1/0==0;}function result():int64{const values:int64[2]=[1,0];return countIf(values,Match);}`)
}
