package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const boundMethodDeclarations = `type Point={x:int64,y:int64};
type Callback=(delta:int64)=>int64;
function Add(this:int64,delta:int64=this%3):int64{this+=delta;return this;}
function Add(this:Point,delta:int64=this.y):int64{this.x+=delta;return this.x+this.y;}
function Add(this:[2]int64,delta:int64):int64{this[0]+=delta;return this[0]-this[1];}
function Join(this:string,tail:string="!\x00"):string{this+=tail;return this;}
function Above(this:int64,value:int64):boolean{return value>this;}
function Accumulate(this:Point,acc:int64,value:int64,index:int64):int64{return acc+this.x+value+index;}
function Compare(this:int64,a:int64,b:int64):int64{return this<0?b-a:a-b;}
function Check(this:boolean,value:int64):void{assert(this&&value>=0);}
function Identity(v:int64):int64{return v;}
function FieldReceiver(n:int64):int64{
 let Add=n;const value=n;const fields={Add:Identity};
 const nested=():int64=>{const extracted=fields.Add;const alias=extracted;return alias(value);};
 return nested()+Add;
}
`

const boundMethodEvaluate = `function Evaluate(x:int64):int64{
 const n=x%31;let scalar=n;const scalarMethod:Callback=scalar.Add;const scalarAlias=scalarMethod;
 scalar=99;
 let p:Point={x:n,y:4};const pointMethod:Callback=p.Add;const pointAlias:Callback=pointMethod;
 p.x=99;p.y=100;
 let pair:[2]int64=[n,3];const pairMethod=pair.Add;pair[0]=99;
 let text="0123456789abcdef0123456789abcdef\x00"+formatInteger(n);
 const textMethod=text.Join;const textAlias=textMethod;const oldLength=len(text);text="changed";
 const values:[3]int64=[-2,0,3];const mapped=map(values,pointAlias);
 const pairMapped=map(values,pairMethod);
 const predicate=n.Above;const found=findIndex(values,predicate);const counted=countIf(values,predicate);
 const reducer=({x:n,y:int64(0)}).Accumulate;const reduced=reduce(values,reducer,0);
 const comparator=n.Compare;const sorted=toSorted(values,comparator);
 const check=true.Check;const checkAlias=check;checkAlias(0);checkAlias?.(1);const checked:int64[2]=[0,1];forEach(checked,checkAlias);
 const literal=int64(42).Add;const temporary=(n+1).Add;
 const fields={Add:Identity};const fieldMethod=fields.Add;
 {const scalar=888;assert(scalarAlias(2)==n+2);}
 let iteration=0;for(const value of values){const perIteration=value.Add;iteration+=perIteration(2);}
 const outer=():int64=>{const nestedMethod=n.Add;const nestedAlias=nestedMethod;return nestedAlias(5);};
 const base=n;const captured=(v:int64=base):int64=>base+v;
 const capturedAlias:(v:int64)=>int64=captured;const secondAlias=capturedAlias;
 {const base=777;assert(secondAlias()==n+n);}
 const captureMapped=map(values,secondAlias);
 return scalarMethod()+scalarAlias(2)+pointMethod()+pointAlias(1)+pointAlias(1)
  +pairMethod(2)+pair[0]+p.x+p.y+scalar+mapped[0]+mapped[1]+mapped[2]
  +pairMapped[0]+pairMapped[1]+pairMapped[2]+found+counted+reduced+sorted[0]+sorted[2]
  +len(textMethod())+len(textAlias("tail\x00"))+oldLength+len(text)+literal(1)+temporary(2)
  +fieldMethod(9)+iteration+outer()+secondAlias()+secondAlias(4)
  +captureMapped[0]+captureMapped[1]+captureMapped[2]+FieldReceiver(n);
}`

const boundMethodSource = boundMethodDeclarations + boundMethodEvaluate + `function result():int64{return Evaluate(5);}`

type boundMethodInt int64
type boundMethodPoint struct{ x, y int64 }
type boundMethodPair [2]int64
type boundMethodString string

func (n boundMethodInt) Add(delta int64) int64 { n += boundMethodInt(delta); return int64(n) }
func (p boundMethodPoint) Add(delta int64) int64 {
	p.x += delta
	return p.x + p.y
}
func (p boundMethodPair) Add(delta int64) int64                     { p[0] += delta; return p[0] - p[1] }
func (s boundMethodString) Join(tail string) string                 { s += boundMethodString(tail); return string(s) }
func (n boundMethodInt) Above(value int64) bool                     { return value > int64(n) }
func (p boundMethodPoint) Accumulate(acc, value, index int64) int64 { return acc + p.x + value + index }
func (n boundMethodInt) Compare(a, b int64) int64 {
	if n < 0 {
		return b - a
	}
	return a - b
}

func boundMethodOracle(x int64) int64 {
	n := x % 31
	scalar := boundMethodInt(n)
	scalarMethod := scalar.Add
	scalarAlias := scalarMethod
	scalar = 99
	p := boundMethodPoint{n, 4}
	pointMethod := p.Add
	pointAlias := pointMethod
	p.x, p.y = 99, 100
	pair := boundMethodPair{n, 3}
	pairMethod := pair.Add
	pair[0] = 99
	text := boundMethodString("0123456789abcdef0123456789abcdef\x00" + strconv.FormatInt(n, 10))
	textMethod := text.Join
	textAlias := textMethod
	oldLength := int64(len(text))
	text = "changed"
	values := [3]int64{-2, 0, 3}
	var mapped, pairMapped, captureMapped [3]int64
	predicate := boundMethodInt(n).Above
	found, counted := int64(-1), int64(0)
	reducer := (boundMethodPoint{n, 0}).Accumulate
	reduced := int64(0)
	comparator := boundMethodInt(n).Compare
	sorted := values
	for i, value := range values {
		mapped[i], pairMapped[i] = pointAlias(value), pairMethod(value)
		if predicate(value) {
			if found == -1 {
				found = int64(i)
			}
			counted++
		}
		reduced = reducer(reduced, value, int64(i))
		captureMapped[i] = n + value
	}
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && comparator(sorted[j], sorted[j-1]) < 0; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	literal, temporary := boundMethodInt(42).Add, boundMethodInt(n+1).Add
	iteration := int64(0)
	for _, value := range values {
		perIteration := boundMethodInt(value).Add
		iteration += perIteration(2)
	}
	outer := func() int64 {
		nestedMethod := boundMethodInt(n).Add
		nestedAlias := nestedMethod
		return nestedAlias(5)
	}
	captured := func(v int64) int64 { return n + v }
	secondAlias := captured
	return scalarMethod(n%3) + scalarAlias(2) + pointMethod(4) + pointAlias(1) + pointAlias(1) +
		pairMethod(2) + pair[0] + p.x + p.y + int64(scalar) + mapped[0] + mapped[1] + mapped[2] +
		pairMapped[0] + pairMapped[1] + pairMapped[2] + found + counted + reduced + sorted[0] + sorted[2] +
		int64(len(textMethod("!\x00"))) + int64(len(textAlias("tail\x00"))) + oldLength + int64(len(text)) + literal(1) + temporary(2) +
		9 + iteration + outer() + secondAlias(n) + secondAlias(4) + captureMapped[0] + captureMapped[1] + captureMapped[2] + 2*n
}

func TestCPPFrontendBoundMethodsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, boundMethodSource, boundMethodOracle)
}

func TestCPPFrontendBoundMethodsLowering(t *testing.T) {
	data, diagnostic, err := invoke(t, buildFrontend(t), boundMethodSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	if _, err := kir.Decode(data); err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"member-call", "method-shadow", "bound-capture", "checked-value", "$bound-callable"} {
		if strings.Contains(string(data), marker) {
			t.Fatalf("compiler marker %s escaped into KIR", marker)
		}
	}
}

func TestCPPFrontendBoundMethodsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, boundMethodSource, boundMethodOracle)
}
