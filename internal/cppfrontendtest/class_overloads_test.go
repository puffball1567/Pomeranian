package cppfrontendtest

import (
	"fmt"
	"strconv"
	"testing"
)

const classOverloadsDeclarations = `type Point={x:int64,y:int64};
class Envelope{
 data:string;rows:[2]int64;base:int64=7;
 constructor(n:int64=3){
  if(n%2==0){const seed=n+1;this.data=formatInteger(seed)+"E";this.rows=[seed,n];}
  else{const seed=n-1;this.data=formatInteger(seed)+"O";this.rows=[n,seed];}
 }
 constructor(s:string,count:int64=len(s)){
  if(count==0){const text=s+"empty";this.data=text;this.rows=[0,len(text)];}
  else{const text=s+"\0\xff";this.data=text;this.rows=[count,len(text)];}
 }
 constructor(values:[2]int64){this.data="array";this.rows=values;}
 constructor(flag:boolean){this.data=flag?"yes":"no";this.rows=[flag?1:2,3];}
 constructor(point:Point){this.data="point";this.rows=[point.x,point.y];}
 constructor(n:int32){this.data="narrow";this.rows=[int64(n),5];}
 Score():int64{return this.base+len(this.data)+this.rows[0]+this.rows[1];}
 Score(n:int64):int64{return this.Score()+n;}
 Score(n:int32):int64{return this.Score()+int64(n)*2;}
 Score(flag:boolean):int64{return this.Score()+(flag?11:-11);}
 Score(s:string,bonus:int64=len(s)):int64{return len(this.data)+len(s)+bonus;}
 Score(values:[2]int64):int64{return this.Score()+values[0]-values[1];}
}
type EnvelopeAlias=Envelope;
`

const classOverloadsEvaluate = `function Evaluate(x:int64):int64{
 const n=x%31;const seed="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\0\xff"+formatInteger(n);
 const a=new Envelope(n);const b=new Envelope(seed);const c=new Envelope(seed,5);
 const rows:int64[2]=[n,4];const point:Point={x:n,y:2};
 const d=new Envelope(rows);const e=new Envelope(n<0);const f=new Envelope(point);
 const g=new Envelope(int32(n));const fallback=new EnvelopeAlias();
 const saved=a.Score();let changed=a;changed.data="changed";changed.rows[0]=999;assert(a.Score()==saved);
 const numeric:(v:int64)=>int64=a.Score;const narrow:(v:int32)=>int64=a.Score;
 const text:(s:string,bonus:int64)=>int64=b.Score;const plain:()=>int64=a.Score;
 const alias=numeric;const captured=():int64=>alias(n)+plain()+text("!");
 const items=[a,b];const mapped=map(items,(p:Envelope):int64=>p.Score("!"));
 return a.Score()+b.Score()+c.Score()+d.Score()+e.Score()+f.Score()+g.Score()+fallback.Score()
  +a.Score(int64(4))+a.Score(4)+a.Score(n<0)+a.Score([int64(4),int64(2)])+b.Score("!",3)
  +numeric(2)+narrow(int32(2))+text("!",2)+captured()+mapped[0]+mapped[1];
}`

const classOverloadsSource = classOverloadsDeclarations + classOverloadsEvaluate +
	`function result():int64{let total:int64=0;for(let i=0;i<512;i++){total+=Evaluate(i-256);}return total;}`

type overloadedEnvelope struct {
	data string
	rows [2]int64
	base int64
}

func envelopeNumber(n int64) overloadedEnvelope {
	if n%2 == 0 {
		seed := n + 1
		return overloadedEnvelope{strconv.FormatInt(seed, 10) + "E", [2]int64{seed, n}, 7}
	}
	seed := n - 1
	return overloadedEnvelope{strconv.FormatInt(seed, 10) + "O", [2]int64{n, seed}, 7}
}

func envelopeText(s string, count int64) overloadedEnvelope {
	if count == 0 {
		text := s + "empty"
		return overloadedEnvelope{text, [2]int64{0, int64(len(text))}, 7}
	}
	text := s + "\x00\xff"
	return overloadedEnvelope{text, [2]int64{count, int64(len(text))}, 7}
}

func (e overloadedEnvelope) score() int64 {
	return e.base + int64(len(e.data)) + e.rows[0] + e.rows[1]
}
func (e overloadedEnvelope) number(n int64) int64 { return e.score() + n }
func (e overloadedEnvelope) narrow(n int32) int64 { return e.score() + int64(n)*2 }
func (e overloadedEnvelope) text(s string, bonus int64) int64 {
	return int64(len(e.data)+len(s)) + bonus
}
func (e overloadedEnvelope) flag(flag bool) int64 {
	if flag {
		return e.score() + 11
	}
	return e.score() - 11
}
func (e overloadedEnvelope) pair(values [2]int64) int64 {
	return e.score() + values[0] - values[1]
}

// Distinct Go constructors/methods provide the oracle; no overload choice is
// inferred from generated symbols or frontend metadata.
func classOverloadsOracle(x int64) int64 {
	n := x % 31
	seed := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(n, 10)
	a, b, c := envelopeNumber(n), envelopeText(seed, int64(len(seed))), envelopeText(seed, 5)
	d := overloadedEnvelope{"array", [2]int64{n, 4}, 7}
	e := overloadedEnvelope{"no", [2]int64{2, 3}, 7}
	if n < 0 {
		e = overloadedEnvelope{"yes", [2]int64{1, 3}, 7}
	}
	f, g, fallback := overloadedEnvelope{"point", [2]int64{n, 2}, 7}, overloadedEnvelope{"narrow", [2]int64{int64(int32(n)), 5}, 7}, envelopeNumber(3)
	changed := a
	changed.data, changed.rows[0] = "changed", 999
	numeric, narrow, text, plain := a.number, a.narrow, b.text, a.score
	alias := numeric
	captured := func() int64 { return alias(n) + plain() + text("!", 1) }
	items := [2]overloadedEnvelope{a, b}
	var mapped [2]int64
	for i, p := range items {
		mapped[i] = p.text("!", 1)
	}
	return a.score() + b.score() + c.score() + d.score() + e.score() + f.score() + g.score() + fallback.score() +
		a.number(4) + a.narrow(4) + a.flag(n < 0) + a.pair([2]int64{4, 2}) + b.text("!", 3) +
		numeric(2) + narrow(2) + text("!", 2) + captured() + mapped[0] + mapped[1]
}

func TestCPPFrontendClassOverloadsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classOverloadsSource, classOverloadsOracle)
}

func TestCPPFrontendClassOverloadsMemory(t *testing.T) {
	var want int64
	for i := int64(0); i < 512; i++ {
		want += classOverloadsOracle(i - 256)
	}
	checkGeneratedStringsMemory(t, classOverloadsSource, fmt.Sprintf("%d\n", want))
}

func TestCPPFrontendClassOverloadsSyntax(t *testing.T) {
	const source = `const START:int64=3
class Counter {
 value:int64
 constructor(){this.value=START}
 constructor(n:int64){this.value=n}
 Read():int64{return this.value}
 Read(n:int64):int64{return this.value+n}
}
function Evaluate(x:int64):int64 {
 const n=x%31
 const a=new Counter()
 const b=new Counter(n)
 return a.Read()+b.Read()+b.Read(2)
}
function result():int64{return Evaluate(5)}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 { return 5 + 2*(x%31) })
}
