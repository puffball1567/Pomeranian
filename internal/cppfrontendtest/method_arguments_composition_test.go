package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const methodArgumentBytesSource = `type TextFn=(v:string)=>string;
function Mix(this:string,v:string="D\x00"):string{this+=v;return this;}
function Mix(this:string,v:int64):string{return this+formatInteger(v);}
function Mix(this:string,v:boolean):string{return v?this+"Y":this+"N";}
function Mix(this:string,v:[2]string):string{v[0]+=this;return v[0]+"|"+v[1];}
function Mix(this:[2]string,v:string):[2]string{this[0]+=v;return this;}
function Mix(this:[2]string,v:int64):[2]string{this[1]+=formatInteger(v);return this;}
function Evaluate(x:int64):string{
 let text="0123456789abcdef0123456789abcdef\x00\xff"+formatInteger(x);const original=text;
 const saved:TextFn=text.Mix;const alias=saved;text="changed";
 const nested=(tail:string=alias()):string=>saved(tail);
 let words:[2]string=["A\x00","B\xff"];
 const append:(v:string)=>[2]string=words.Mix;words[0]="changed";
 const a=append("!");const b=append("?");const mapped=map(["x","y"],alias);
 return original.Mix()+";"+original.Mix(x)+";"+original.Mix(x<0)+";"+original.Mix(["P\x00","Q\xff"])
  +";"+nested()+";"+nested("E")+";"+mapped[0]+";"+mapped[1]+";"+a[0]+";"+b[0]
  +";"+words.Mix(x)[1]+";"+words[0]+";"+text;
}function result():int64{return len(Evaluate(5));}`

type argumentText string

func (s argumentText) MixText(v string) string  { return string(s) + v }
func (s argumentText) MixNumber(v int64) string { return string(s) + strconv.FormatInt(v, 10) }
func (s argumentText) MixBool(v bool) string {
	if v {
		return string(s) + "Y"
	}
	return string(s) + "N"
}
func (s argumentText) MixWords(v [2]string) string {
	v[0] += string(s)
	return v[0] + "|" + v[1]
}

func methodArgumentBytesOracle(x int64) string {
	text := argumentText("0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(x, 10))
	original := text
	saved := text.MixText
	alias := saved
	text = "changed"
	nested := func(tail string) string { return saved(tail) }
	words := boundMethodWords{"A\x00", "B\xff"}
	appendWord := words.Append
	words[0] = "changed"
	a, b := appendWord("!"), appendWord("?")
	return strings.Join([]string{original.MixText("D\x00"), original.MixNumber(x), original.MixBool(x < 0),
		original.MixWords([2]string{"P\x00", "Q\xff"}), nested(alias("D\x00")), nested("E"), alias("x"), alias("y"),
		a[0], b[0], words[1] + strconv.FormatInt(x, 10), words[0], string(text)}, ";")
}

func TestCPPFrontendMethodArgumentsBytes(t *testing.T) {
	checkTemplateOutput(t, methodArgumentBytesSource, methodArgumentBytesOracle, false)
}

func TestCPPFrontendMethodArgumentsEvaluationOrder(t *testing.T) {
	const source = `import cpp {Reset,Calls,Add,AppendText} from "demo";
function Choose(this:uint64,v:uint64=Add(3,4)):uint64{return Add(this,v);}
function Choose(this:uint64,v:boolean):uint64{return Add(this,v?1:2);}
function Choose(this:uint64,v:string):uint64{return Add(this,uint64(len(v)));}
function Show(this:string,v:string):string{return AppendText(this,v);}
function Show(this:string,v:boolean):string{return AppendText(this,v?"T":"F");}
function Evaluate(x:int64):string{
 Reset();const a=Add(uint64(x),1).Choose(Add(2,3));const afterA=Calls();
 const b=Add(uint64(x),2).Choose(true);const afterB=Calls();
 const c=Add(uint64(x),3).Choose(AppendText("x","\x00"));const afterC=Calls();
 const f:(v:uint64)=>uint64=Add(uint64(x),4).Choose;const beforeBound=Calls();
 const d=f();const afterD=Calls();const e=f(9);const afterE=Calls();
 const word=AppendText("base","\x00").Show(AppendText("tail","\xff"));
 return §${a}|${afterA}|${b}|${afterB}|${c}|${afterC}|${beforeBound}|${d}|${afterD}|${e}|${afterE}|${word}|${Calls()}§;
}function result():int64{return len(Evaluate(5));}`
	checkTemplateOutput(t, templateSource(source), func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		appendText := func(a, b string) string { count++; return a + b }
		r := add(uint64(x), 1)
		v := add(2, 3)
		a := add(r, v)
		afterA := count
		r = add(uint64(x), 2)
		b := add(r, 1)
		afterB := count
		r = add(uint64(x), 3)
		wordArg := appendText("x", "\x00")
		c := add(r, uint64(len(wordArg)))
		afterC := count
		r = add(uint64(x), 4)
		f := func(v uint64) uint64 { return add(r, v) }
		beforeBound := count
		defaultValue := add(3, 4)
		d := f(defaultValue)
		afterD := count
		e := f(9)
		afterE := count
		prefix := appendText("base", "\x00")
		tail := appendText("tail", "\xff")
		word := appendText(prefix, tail)
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%s|%d", a, afterA, b, afterB, c, afterC, beforeBound, d, afterD, e, afterE, word, count)
	}, true)
}

func TestCPPFrontendMethodArgumentsLibrary(t *testing.T) {
	source := methodArgumentDeclarations + strings.Replace(methodArgumentEvaluate, "function Evaluate", "export function Evaluate", 1)
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Exports) != 1 || m.Exports[0].Name != "Evaluate" {
		t.Fatal("private overloads leaked into exports")
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, body := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(`#include "library.hpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x)std::cout<<sample::Evaluate(x)<<'\n';}`)} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	var input, want strings.Builder
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintln(&want, methodArgumentOracle(x))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 handwritten Go comparisons in the native matrix (see per-mode pass/skip results) through separately compiled library/client")
}

func TestCPPFrontendMethodArgumentsFreestanding(t *testing.T) {
	const source = `type Point={x:int64,y:int64};type C=(v:int64)=>int64;
function Pick(this:int64,v:int64=this%3):int64{return this+v;}
function Pick(this:int64,v:boolean):int64{return v?this+7:this-7;}
function Pick(this:int64,v:[2]int64):int64{return this+v[0]-v[1];}
function Pick(this:int64,v:Point):int64{return this+v.x+v.y;}
function Evaluate(x:int64):int64{
 const n=x%31;const f:C=n.Pick;const alias=f;
 const g=(v:int64=f()):int64=>alias(v)+n.Pick(true);
 const pair:int64[2]=[1,3];const point:Point={x:2,y:4};
 return g()+g(2)+n.Pick(pair)+n.Pick(point);
}function result():int64{return Evaluate(5);}`
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 2, FreestandingMaxCallDepth: 16}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatalf("invalid bounded overload KIR: %v", err)
	}
	for _, op := range []string{`"op":"function-ref"`, `"op":"indirect-call"`} {
		if strings.Contains(string(data), op) {
			t.Fatalf("unresolved bound overload: %s", op)
		}
	}
	tooShallow := options
	tooShallow.FreestandingMaxCallDepth = 1
	if out, err := sourcecompiler.Generate(context.Background(), tooShallow, strings.NewReader(source)); err == nil || len(out) != 0 {
		t.Fatal("overload default adapter escaped the call-depth limit")
	}
	var symbol string
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, symbol, func(x int64) int64 {
		n := argumentNumber(x % 31)
		f := n.PickNumber
		alias := f
		g := func(v int64) int64 { return alias(v) + n.PickBool(true) }
		return g(f(int64(n)%3)) + g(2) + int64(n) + 1 - 3 + int64(n) + 2 + 4
	})
}
