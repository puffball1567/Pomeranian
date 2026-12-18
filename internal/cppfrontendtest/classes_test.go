package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const classesSource = `type PointAlias=Point;
class Bundle {
 point:Point;
 rows:[2]Point;
 label:Label;
 Score():int64{return this.point.Total()+this.rows[0].Total()+this.rows[1].Total()+len(this.label.text);}
}
class Point {
 x:int64;
 y:int64=4;
 Move(delta:int64=this.x):Point{return new Point(this.x+delta,this.y-delta);}
 Total():int64{return this.x+this.y;}
}
class Other {x:int64;y:int64=4;Total():int64{return this.x-this.y;}}
class Label {
 text:string="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
 Append(tail:string="!"):Label{return new Label(this.text+tail);}
 Total():int64{return len(this.text);}
}
class Empty {Total():int64{return 7;}}
function Pick(p:Point):int64{return p.Total();}
function Pick(p:Other):int64{return p.Total();}
function Invoke(value:Point,callback:(p:Point)=>int64):int64{return callback(value);}
function Evaluate(x:int64):int64{
 const n=x%31;
 let p=new Point(n);
 const saved=p;
 const bound=p.Total;
 const q=p.Move(2);
 const defaultMove=p.Move();
 const alias=new PointAlias(n,9);
 p.x+=3;
 const rows=map([saved,q],(v:Point):Point=>v.Move(1));
 const label=new Label().Append().Append("\0\xff");
 const box=new Bundle(alias,rows,label);
 const copy=box;
 let changed=box;changed.point.y=99;changed.rows[0].x=88;changed.label.text="changed";
 const read=(v:Point):int64=>v.Total();
 const total=Invoke(saved,read);
 assert(saved.x==n);assert(saved.y==4);assert(bound()==n+4);
 assert(copy.point.y==9);assert(copy.rows[0].x==n+1);assert(len(copy.label.text)==67);
 assert(defaultMove.Total()==saved.Total());assert(saved==new Point(n));
 return box.Score()+p.Total()+q.Total()+defaultMove.Total()+Pick(saved)+Pick(new Other(n))+
        total+bound()+new Empty().Total()+label.Total();
}
function result():int64{return Evaluate(5);}`

type classPoint struct{ x, y int64 }

func (p classPoint) move(delta int64) classPoint { return classPoint{p.x + delta, p.y - delta} }
func (p classPoint) total() int64                { return p.x + p.y }

func classesOracle(x int64) int64 {
	type other struct{ x, y int64 }
	type label struct{ text string }
	type box struct {
		point classPoint
		rows  [2]classPoint
		label label
	}
	n := x % 31
	p := classPoint{n, 4}
	saved := p
	bound := p.total
	q := p.move(2)
	defaultMove := p.move(p.x)
	alias := classPoint{n, 9}
	p.x += 3
	rows := [2]classPoint{saved.move(1), q.move(1)}
	text := label{"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" + "!" + "\x00\xff"}
	b := box{alias, rows, text}
	copy := b
	changed := b
	changed.point.y = 99
	changed.rows[0].x = 88
	changed.label.text = "changed"
	if saved != (classPoint{n, 4}) || bound() != n+4 || copy.point.y != 9 || copy.rows[0].x != n+1 || len(copy.label.text) != 67 || defaultMove.total() != saved.total() {
		panic("class oracle copy/default mismatch")
	}
	read := func(p classPoint) int64 { return p.total() }
	invoke := func(p classPoint, callback func(classPoint) int64) int64 { return callback(p) }
	pickOther := func(p other) int64 { return p.x - p.y }
	score := b.point.total() + b.rows[0].total() + b.rows[1].total() + int64(len(b.label.text))
	return score + p.total() + q.total() + defaultMove.total() + saved.total() + pickOther(other{n, 4}) + invoke(saved, read) + bound() + 7 + int64(len(text.text))
}

func TestCPPFrontendClassesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classesSource, classesOracle)
}

func TestCPPFrontendClassesLowering(t *testing.T) {
	data, diagnostic, err := invoke(t, buildFrontend(t), classesSource)
	if err != nil || diagnostic != "" {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	if strings.Contains(string(data), `class:`) || strings.Contains(string(data), `class-new`) || strings.Contains(string(data), `member-call`) {
		t.Fatal("source-only class types/operations escaped into KIR")
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != "hosted" {
		t.Fatal("owning class string did not select hosted memory")
	}
	if _, err := kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
}

func TestCPPFrontendClassesNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classesSource, classesOracle)
}

var classSyntaxCases = []struct {
	name, source string
	oracle       func(int64) int64
}{
	{"semicolon-free narrow and bool", `class Small {
 value:uint8
 enabled:boolean=true
 Read():int64{return this.enabled?int64(this.value):0}
}
function Evaluate(x:int64):int64{return new Small(uint8(x)).Read()}
function result():int64{return Evaluate(5)}`, func(x int64) int64 { return int64(uint8(x)) }},
	{"dependent constructor defaults", `class Pair{first:uint8=1;second:uint8=first+1;Read():int64{return int64(this.first)+int64(this.second);}}
function Evaluate(x:int64):int64{return new Pair(uint8(x)).Read()+new Pair().Read();}
function result():int64{return Evaluate(5);}`, func(x int64) int64 {
		first := uint8(x)
		return int64(first) + int64(first+1) + 3
	}},
	{"nominal callback field", `class Point{x:int64;}class Operation{call:(p:Point)=>Point;}
function Change(p:Point):Point{return new Point(p.x+1);}
function Evaluate(x:int64):int64{const op=new Operation(Change);return op.call(new Point(x%31)).x;}
function result():int64{return Evaluate(5);}`, func(x int64) int64 {
		type point struct{ x int64 }
		change := func(p point) point { return point{p.x + 1} }
		op := struct{ call func(point) point }{change}
		return op.call(point{x % 31}).x
	}},
	{"contextual class identifier", `const
class:int64=3;
class Holder{class:int64;Read(class:int64):int64{return this.class+class;}}
function Evaluate(class:int64):int64{return new Holder(class%31).Read(3);}
function result():int64{return Evaluate(class);}`, func(x int64) int64 { return x%31 + 3 }},
	{"multiline field defaults", `class Point{x:int64;}
class Pair {
 first:int64=1
   +2
 point:Point=new
   Point(7)
 Read():int64{return this.first+this.point.x}
}
function Evaluate(x:int64):int64{return new Pair().Read()+x%31}
function result():int64{return Evaluate(5)}`, func(x int64) int64 { return 10 + x%31 }},
}

func TestCPPFrontendClassesSyntaxDifferential(t *testing.T) {
	for _, tc := range classSyntaxCases {
		t.Run(tc.name, func(t *testing.T) { checkScalarLoopDifferential(t, tc.source, tc.oracle) })
	}
}
