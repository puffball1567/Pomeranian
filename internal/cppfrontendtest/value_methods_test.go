package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const valueMethodsSource = `type Point={x:int64,y:int64};
function Move(this:Point,delta:int64):Point{return {x:this.x+delta,y:this.y+delta};}
function Rotate(this:[2]int64):[2]int64{return [this[1],this[0]];}
function Suffix(this:string,tail:string):string{return this+tail;}
function Bump(this:int64,step:int64=3):int64{return this+step;}
function Apply(this:int64,v:int64):int64{return this+v+10;}
function Identity(v:int64):int64{return v;}
function Evaluate(x:int64):int64{
 const n=x%31;
 const p:Point={x:n,y:4};const q=p.Move(2);
 const a:[2]int64=[n,3];const b=a.Rotate();
 const base="ab";const s=base.Suffix("cd");
 const methods={Apply:Identity};
 return q.x+q.y+p.x+b[0]+b[1]+a[0]+n.Bump().Bump(1)+len(s)+methods.Apply(5);
}
function result():int64{return Evaluate(5);}`

func valueMethodsOracle(x int64) int64 {
	type point struct{ x, y int64 }
	move := func(p point, delta int64) point { return point{p.x + delta, p.y + delta} }
	rotate := func(a [2]int64) [2]int64 { return [2]int64{a[1], a[0]} }
	suffix := func(s, tail string) string { return s + tail }
	bump := func(n, step int64) int64 { return n + step }
	n := x % 31
	p := point{n, 4}
	q := move(p, 2)
	a := [2]int64{n, 3}
	b := rotate(a)
	s := suffix("ab", "cd")
	methods := struct{ Apply func(int64) int64 }{func(v int64) int64 { return v }}
	return q.x + q.y + p.x + b[0] + b[1] + a[0] + bump(bump(n, 3), 1) + int64(len(s)) + methods.Apply(5)
}

func TestCPPFrontendValueMethodsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, valueMethodsSource, valueMethodsOracle)
}

func TestCPPFrontendValueMethodsLowering(t *testing.T) {
	frontend := buildFrontend(t)
	data, diagnostic, err := invoke(t, frontend, valueMethodsSource)
	if err != nil || diagnostic != "" {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	if strings.Contains(string(data), "member-call") {
		t.Fatalf("member call was not lowered to KIR direct calls: %s", data)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Move", "Rotate", "Suffix", "Bump"} {
		var symbol string
		for _, fn := range module.Functions {
			if fn.Name == name {
				symbol = fn.Symbol
			}
		}
		if symbol == "" || !strings.Contains(string(data), `"op":"call","target":"`+symbol+`"`) {
			t.Fatalf("%s was not lowered to a direct KIR call", name)
		}
	}
}

func TestCPPFrontendValueMethodsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	cases := []string{
		`function result():int64{return 1.Missing();}`,
		`function Move(this:{x:int64}):int64{return this.x;}function result():int64{return 1.Move();}`,
		`function Plain(v:int64):int64{return v;}function result():int64{return 1.Plain();}`,
		`function Bad(v:int64,this:int64):int64{return v;}function result():int64{return 0;}`,
		`function Bad(this:int64=1):int64{return this;}function result():int64{return 0;}`,
		`const Bad=(this:int64):int64=>this;function result():int64{return 0;}`,
		`function Bad(this:int64):int64{return this;}function result():int64{const x=1;const Bad=(v:int64):int64=>v;return x.Bad();}`,
		`export c function Bad(this:int64):int64{return this;}function result():int64{return 0;}`,
	}
	for _, source := range cases {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid method accepted: %s", source)
		}
	}
}

func TestCPPFrontendValueMethodsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: valueMethodsSource},
		{source: `function result():int64{return 1.Missing();}`, reject: true},
	})
}
