package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const recordValuesSource = `type Point={x:int64;y:int64};
function Make(x:int64,y:int64=2):{y:int64,x:int64}{return {x,y};}
function Same(p:{x:int64;y:int64},q:Point):boolean{return p===q;}
function Evaluate(x:int64):int64{
 const p:Point=Make(x);let copy:{y:int64;x:int64;}=p;copy.x+=1;
 const y:int64=2;const inferred={y,x};
 const nested:{point:Point;values:[2]{flag:boolean};empty:{}}={point:p,values:[{flag:x<0},{flag:x>0}],empty:{}};
 let changed=nested;changed.values[0].flag=!changed.values[0].flag;
 const rows:[2]{y:int64,x:int64}=[p,copy];let rowsCopy=rows;rowsCopy[1]=p;
 const compare:(a:{x:int64,y:int64},b:Point)=>boolean=(a:Point,b:Point):boolean=>a==b;
 const flag=x<0;const small:uint8=7;const narrow:{flag:boolean;small:uint8}={small,flag};
 const closure=():boolean=>nested==nested;
 let score=0;
 if(Same(p,inferred)){score+=1;}if(p!==copy){score+=2;}if(compare(p,p)){score+=4;}
 if(nested!=changed){score+=8;}if(rows==rows){score+=16;}if(rows!=rowsCopy){score+=32;}
 if(closure()){score+=64;}if({}=={}){score+=128;}
 if(narrow=={flag:x<0,small:7}){score+=256;}
 const choose=(v:int64):{x:int64,y:int64}=>{return Make(v);};
 return score+choose(x).x;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordValuesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordValuesSource, func(x int64) int64 {
		type point struct{ x, y int64 }
		makePoint := func(x, y int64) point { return point{x, y} }
		p := makePoint(x, 2)
		copy := p
		copy.x++
		inferred := point{y: 2, x: x}
		type inner struct{ flag bool }
		type composite struct {
			point  point
			values [2]inner
			empty  struct{}
		}
		nested := composite{p, [2]inner{{x < 0}, {x > 0}}, struct{}{}}
		changed := nested
		changed.values[0].flag = !changed.values[0].flag
		rows := [2]point{p, copy}
		rowsCopy := rows
		rowsCopy[1] = p
		compare := func(a, b point) bool { return a == b }
		closure := func() bool { return nested == nested }
		var score int64
		if p == inferred {
			score += 1
		}
		if p != copy {
			score += 2
		}
		if compare(p, p) {
			score += 4
		}
		if nested != changed {
			score += 8
		}
		if rows == rows {
			score += 16
		}
		if rows != rowsCopy {
			score += 32
		}
		if closure() {
			score += 64
		}
		if (struct{}{}) == (struct{}{}) {
			score += 128
		}
		type narrow struct {
			flag  bool
			small uint8
		}
		if (narrow{x < 0, 7}) == (narrow{flag: x < 0, small: 7}) {
			score += 256
		}
		return score + makePoint(x, 2).x
	})
}

func TestCPPFrontendRecordValueRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let p:{x:int64,x:boolean}={x:1};return 0;`,
		`let p:{x:void}={x:1};return 0;`,
		`let p:{x:int64}={x:1,y:2};return 0;`,
		`let p:{x:uint8}={x:256};return 0;`,
		`let p={missing};return 0;`,
		`let p={x};let x=1;return 0;`,
		`let x=1;let p={x,x};return 0;`,
		`let p={x:1};return p=={y:1}?1:0;`,
		`let p={x:1};return p=={x:"bad"}?1:0;`,
		`let p={x:1};return p+{x:2};`,
		`let p={x:1};return p<{x:2}?1:0;`,
		`let p={f:Fn};return p==p?1:0;`,
		`let p:{f:()=>int64}={f:null};return p!=p?1:0;`,
		`let p={nested:{f:Fn}};return p==p?1:0;`,
		`let p:[0]{f:()=>int64}=[];return p==p?1:0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function Fn():int64{return 1;}function result():int64{`+body+`}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid record value accepted: %s", body)
		}
	}
}

func TestCPPFrontendInlineRecordLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, n := range []int{64, 65} {
		var fields []string
		for i := 0; i < n; i++ {
			fields = append(fields, fmt.Sprintf("f%d:int64", i))
		}
		source := `function Accept(p:{` + strings.Join(fields, ";") + `}):void{}function result():int64{return 0;}`
		out, diagnostic, err := invoke(t, frontend, source)
		if n == 64 && err != nil || n == 65 && (err == nil || len(out) != 0 || diagnostic == "") {
			t.Fatalf("inline field limit %d: %v %s", n, err, diagnostic)
		}
	}
}

func TestCPPFrontendRecordValueTraps(t *testing.T) {
	for _, body := range []string{
		`return {x:0}=={x:1/0}?1:0;`,
		`return [{x:0},{x:1/0}]==[{x:1},{x:2}]?1:0;`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`}`) })
	}
}
