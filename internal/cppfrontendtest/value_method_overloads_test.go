package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const valueMethodOverloadDeclarations = `const WIDTH:int64=2;
type Point={x:int64,y:int64};type PointAlias={y:int64,x:int64};type Pair=[WIDTH]int64;
function Project(this:Point,bonus:int64=1):int64{this.x+=bonus;return this.x+this.y;}
function Project(this:Pair,bonus:int64=this[0]%3):int64{this[0]+=bonus;return this[0]-this[1];}
function Project(this:[0]int64):int64{return 17;}
function Project(this:string,suffix:string="!\x00"):int64{this+=suffix;return len(this);}
function Project(this:int64,bonus:int64=this%5):int64{return this+bonus;}
function Project(this:int32):int64{return int64(this)*2;}
function Project(this:boolean):int64{return this?7:-7;}
function Walk(this:int64):int64{if(this<=0){return 0;}return (this-1).Walk()+1;}
function Walk(this:Point):int64{return this.x.Walk()+this.y.Walk();}
function Observe(this:Point):void{assert(this.y==4);}
function Observe(this:boolean):void{assert(this);}
function Identity(v:int64):int64{return v;}
function FieldScope(n:int64):int64{
 let Project=n;const value=n;const fields={Project:Identity};
 const captured=():int64=>fields.Project(value);
 const detached=(row:{Project:(v:int64)=>int64},v:int64):int64=>row.Project(v);
 const callbacks=[detached];
 const defaultCall=(row:{Project:(v:int64)=>int64}=fields,v:int64=value):int64=>row.Project(v);
 const outer=():int64=>{const inner=():int64=>fields.Project(value);return inner();};
 return captured()+callbacks[0](fields,value)+defaultCall()+outer()+Project;
}
`

const valueMethodOverloadEvaluate = `function Evaluate(x:int64):int64{
 const n=x%31;const p:PointAlias={y:4,x:n};const pair:Pair=[n,3];const empty:[0]int64=[];
 const text="0123456789abcdef0123456789abcdef\x00"+formatInteger(n);
 const captured=():int64=>p.Project(3)+pair.Project();
 const forward=(v:Point):int64=>v.Project(2);
 const items:[2]Point=[p,{x:3,y:n}];const mapped=map(items,(v:Point):int64=>v.Project());
 const fields={Project:Identity};
 p.Observe();true.Observe();42.Project();-2.Project();[int64(1),int64(2)].Project();
 "0123456789abcdef0123456789abcdef".Project();
 const run=():void=>p.Observe();run();
 return captured()+forward(p)+mapped[0]+mapped[1]+n.Project().Project(1)
  +int32(n).Project()+(n<0).Project()+text.Project()+len(text)+empty.Project()
  +fields.Project(9)+(n%7).Walk()+p.Walk()+pair[0]+p.x+FieldScope(n);
}`

const valueMethodOverloadSource = valueMethodOverloadDeclarations + valueMethodOverloadEvaluate +
	`function result():int64{return Evaluate(5);}`

type methodOverloadPoint struct{ x, y int64 }
type methodOverloadPair [2]int64
type methodOverloadEmpty [0]int64
type methodOverloadString string
type methodOverloadInt64 int64
type methodOverloadInt32 int32
type methodOverloadBool bool

func (p methodOverloadPoint) Project(bonus int64) int64 {
	p.x += bonus
	return p.x + p.y
}
func (p methodOverloadPair) Project(bonus int64) int64 {
	p[0] += bonus
	return p[0] - p[1]
}
func (methodOverloadEmpty) Project() int64 { return 17 }
func (s methodOverloadString) Project(suffix string) int64 {
	s += methodOverloadString(suffix)
	return int64(len(s))
}
func (n methodOverloadInt64) Project(bonus int64) int64 { return int64(n) + bonus }
func (n methodOverloadInt32) Project() int64            { return int64(n) * 2 }
func (b methodOverloadBool) Project() int64 {
	if b {
		return 7
	}
	return -7
}
func (n methodOverloadInt64) Walk() int64 {
	if n <= 0 {
		return 0
	}
	return (n - 1).Walk() + 1
}
func (p methodOverloadPoint) Walk() int64 {
	return methodOverloadInt64(p.x).Walk() + methodOverloadInt64(p.y).Walk()
}

func valueMethodOverloadOracle(x int64) int64 {
	n := x % 31
	p := methodOverloadPoint{n, 4}
	pair := methodOverloadPair{n, 3}
	text := methodOverloadString("0123456789abcdef0123456789abcdef\x00" + strconv.FormatInt(n, 10))
	captured := func() int64 { return p.Project(3) + pair.Project(pair[0]%3) }
	forward := func(v methodOverloadPoint) int64 { return v.Project(2) }
	items := [2]methodOverloadPoint{p, {3, n}}
	var mapped [2]int64
	for i, v := range items {
		mapped[i] = v.Project(1)
	}
	fields := struct{ Project func(int64) int64 }{func(v int64) int64 { return v }}
	fieldScope := func(n int64) int64 {
		project := n
		fields := struct{ Project func(int64) int64 }{func(v int64) int64 { return v }}
		captured := func() int64 { return fields.Project(n) }
		detached := func(row struct{ Project func(int64) int64 }, v int64) int64 { return row.Project(v) }
		callbacks := [1]func(struct{ Project func(int64) int64 }, int64) int64{detached}
		defaultCall := func() int64 { return detached(fields, n) }
		outer := func() int64 { inner := func() int64 { return fields.Project(n) }; return inner() }
		return captured() + callbacks[0](fields, n) + defaultCall() + outer() + project
	}
	first := methodOverloadInt64(n).Project(n % 5)
	return captured() + forward(p) + mapped[0] + mapped[1] + methodOverloadInt64(first).Project(1) +
		methodOverloadInt32(n).Project() + methodOverloadBool(n < 0).Project() + text.Project("!\x00") + int64(len(text)) +
		(methodOverloadEmpty{}).Project() + fields.Project(9) + methodOverloadInt64(n%7).Walk() + p.Walk() + pair[0] + p.x + fieldScope(n)
}

func TestCPPFrontendValueMethodOverloadsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, valueMethodOverloadSource, valueMethodOverloadOracle)
}

func valueMethodChainSource() string {
	return `function Hop(this:int64):int64{return this+1;}
function Hop(this:string):int64{return len(this);}
function Evaluate(x:int64):int64{return (x%31)` + strings.Repeat(".Hop()", 48) + `;}
function result():int64{return Evaluate(5);}`
}

func TestCPPFrontendValueMethodDeepChains(t *testing.T) {
	checkScalarLoopDifferential(t, valueMethodChainSource(), func(x int64) int64 { return x%31 + 48 })
}

func TestCPPFrontendValueMethodOverloadsLowering(t *testing.T) {
	data, diagnostic, err := invoke(t, buildFrontend(t), valueMethodOverloadSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	methods := 0
	for _, fn := range m.Functions {
		if !strings.HasPrefix(fn.Name, "$method_") {
			continue
		}
		methods++
		if len(fn.Parameters) == 0 || !strings.Contains(string(data), `"op":"call","target":"`+fn.Symbol+`"`) {
			t.Fatalf("receiver overload %s lacks a checked direct call", fn.Name)
		}
	}
	if methods != 11 || strings.Contains(string(data), "member-call") || strings.Contains(string(data), "method-shadow") || strings.Contains(string(data), "checked-value") {
		t.Fatalf("incorrect receiver overload lowering: %d methods", methods)
	}
}
