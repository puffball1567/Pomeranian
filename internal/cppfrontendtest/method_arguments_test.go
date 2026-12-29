package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const methodArgumentDeclarations = `type Point={x:int64,y:int64};
type NumberCall=(v:int64)=>int64;
type TextCall=(v:string)=>int64;
function Identity(v:int64):int64{return v;}
function Pick(this:int64,v:int64=this%3):int64{return this+v;}
function Pick(this:int64,v:int32):int64{return this-int64(v);}
function Pick(this:int64,v:boolean):int64{return v?this+7:this-7;}
function Pick(this:int64,v:string):int64{return this+len(v);}
function Pick(this:int64,v:int64[2]):int64{v[0]+=this;return v[0]-v[1];}
function Pick(this:int64,v:Point):int64{v.x+=this;return v.x+v.y;}
function Pick(this:int64,v:NumberCall):int64{return v(this)+2;}
function Pick(this:int64,a:int64,b:int64):int64{return this+a-b;}
function Pick(this:string,v:string="!\x00"):int64{return len(this+v);}
function Walk(this:int64):int64{return this<=0?0:(this-1).Walk()+1;}
function Walk(this:int64,v:boolean):int64{return v?this.Walk():0;}
function Context(this:int64,kind:boolean,values:int64[0]):int64{return this+len(values);}
function Context(this:int64,kind:string,values:string[0]):int64{return this+len(values);}
function Nullable(this:int64,kind:boolean,f:NumberCall):int64{return f==null?this:f(this);}
function Nullable(this:int64,kind:string,f:TextCall):int64{return f==null?this+1:f(kind);}
function Apply(v:NumberCall,n:int64):int64{return v(n);}
`

const methodArgumentEvaluate = `function Evaluate(x:int64):int64{
 const n=x%31;const pair:int64[2]=[n,3];const point:Point={x:n,y:4};
 let total=n.Pick()+n.Pick(int64(2))+n.Pick(int32(3))+n.Pick(n<0)+n.Pick("a\x00\xff");
 total+=n.Pick(pair)+n.Pick(point)+n.Pick(Identity)+n.Pick(7,2);
 const items:int64[2]=[2,4];const other:Point={x:3,y:6};total+=n.Pick(items)+n.Pick(other)+n.Pick((v:int64):int64=>v+5);
 let receiver=n;const f:NumberCall=receiver.Pick;const alias=f;receiver=999;
 const text:TextCall=n.Pick;const g=(v:int64=f()):int64=>alias(v)+text("z");
 const inputs:int64[2]=[1,2];const mapped=map(inputs,f);total+=g()+g(4)+mapped[0]+mapped[1]+alias(2)+receiver;
 const fields={Pick:Identity};{const Pick=0;total+=fields.Pick(8)+Pick;}
 total+="abc".Pick()+"abc".Pick("x")+(n%5).Walk()+(n%5).Walk(true);
 total+=n.Context(true,[])+n.Context("X",[])+n.Nullable(true,null)+n.Nullable("X",null);
 return total+pair[0]+point.x+Apply((v:int64):int64=>v.Pick(true),n);
}`

const methodArgumentSource = methodArgumentDeclarations + methodArgumentEvaluate + `function result():int64{return Evaluate(5);}`

// Go does not overload methods: distinct handwritten operations serve as the
// semantic oracle rather than translating the selected KIR targets back to Go.
type argumentNumber int64

func (n argumentNumber) PickNumber(v int64) int64 { return int64(n) + v }
func (n argumentNumber) PickNarrow(v int32) int64 { return int64(n) - int64(v) }
func (n argumentNumber) PickBool(v bool) int64 {
	if v {
		return int64(n) + 7
	}
	return int64(n) - 7
}
func (n argumentNumber) PickText(v string) int64 { return int64(n) + int64(len(v)) }
func (n argumentNumber) PickPair(v [2]int64) int64 {
	v[0] += int64(n)
	return v[0] - v[1]
}
func (n argumentNumber) PickPoint(v boundMethodPoint) int64 {
	v.x += int64(n)
	return v.x + v.y
}
func (n argumentNumber) PickCallback(v func(int64) int64) int64 { return v(int64(n)) + 2 }
func (n argumentNumber) PickTwo(a, b int64) int64               { return int64(n) + a - b }
func (n argumentNumber) Walk() int64 {
	if n <= 0 {
		return 0
	}
	return (n - 1).Walk() + 1
}

func methodArgumentOracle(x int64) int64 {
	n := argumentNumber(x % 31)
	pair := [2]int64{int64(n), 3}
	point := boundMethodPoint{int64(n), 4}
	identity := func(v int64) int64 { return v }
	total := n.PickNumber(int64(n)%3) + n.PickNumber(2) + n.PickNarrow(3) + n.PickBool(n < 0) + n.PickText("a\x00\xff")
	total += n.PickPair(pair) + n.PickPoint(point) + n.PickCallback(identity) + n.PickTwo(7, 2)
	total += n.PickPair([2]int64{2, 4}) + n.PickPoint(boundMethodPoint{3, 6}) + n.PickCallback(func(v int64) int64 { return v + 5 })
	receiver := n
	f := receiver.PickNumber
	alias := f
	receiver = 999
	text := n.PickText
	g := func(v int64) int64 { return alias(v) + text("z") }
	total += g(f(int64(n)%3)) + g(4) + f(1) + f(2) + alias(2) + int64(receiver)
	total += identity(8) + int64(len("abc!\x00")) + int64(len("abcx")) + argumentNumber(n%5).Walk()*2
	return total + pair[0] + point.x + n.PickBool(true) + int64(n)*4 + 1
}

func TestCPPFrontendMethodArgumentsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, methodArgumentSource, methodArgumentOracle)
}

func TestCPPFrontendMethodArgumentsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, methodArgumentSource, methodArgumentOracle)
}

func TestCPPFrontendMethodArgumentsLowering(t *testing.T) {
	data, diagnostic, err := invoke(t, buildFrontend(t), methodArgumentSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	methods := 0
	for _, f := range m.Functions {
		if strings.HasPrefix(f.Name, "$method_") {
			methods++
		}
	}
	if methods != 15 {
		t.Fatalf("expected 15 private overloads, got %d", methods)
	}
	for _, marker := range []string{"member-call", "checked-value", "bound-capture", "$bound-callable"} {
		if strings.Contains(string(data), marker) {
			t.Fatalf("private marker escaped: %s", marker)
		}
	}
}
