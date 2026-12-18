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

func TestCPPFrontendNestedCallablesFreestanding(t *testing.T) {
	const source = `type Point={x:int64,y:int64};
function Add(this:Point,v:int64=this.y):int64{this.x+=v;return this.x+this.y;}
function Evaluate(x:int64):int64{
 const n=x%31;let p:Point={x:n,y:4};const method=p.Add;p.x=99;
 const first=(v:int64=n):int64=>method(v)+n;const alias=first;
 const compose=(v:int64=first()):int64=>alias(v)+first(v);
 const outer=():int64=>{const mid=(v:int64):int64=>compose(v);const copy=mid;return copy(2);};
 return compose()+outer()+first(3)+p.x;
}function result():int64{return Evaluate(5);}`
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxRecordFields: 2, FreestandingMaxCallDepth: 16}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatalf("invalid freestanding closure KIR: %v", err)
	}
	for _, op := range []string{`"op":"function-ref"`, `"op":"indirect-call"`} {
		if strings.Contains(string(data), op) {
			t.Fatalf("unresolved closure dispatch: %s", op)
		}
	}
	tooShallow := options
	tooShallow.FreestandingMaxCallDepth = 1
	if out, err := sourcecompiler.Generate(context.Background(), tooShallow, strings.NewReader(source)); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "source call depth") {
		t.Fatalf("closure call graph escaped depth checking: %v", err)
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
		n := x % 31
		p := boundMethodPoint{n, 4}
		method := p.Add
		p.x = 99
		first := func(v int64) int64 { return method(v) + n }
		alias := first
		compose := func(v int64) int64 { return alias(v) + first(v) }
		outer := func() int64 { mid := func(v int64) int64 { return compose(v) }; copy := mid; return copy(2) }
		return compose(first(n)) + outer() + first(3) + p.x
	})
}

func TestCPPFrontendNestedCallablesLibrary(t *testing.T) {
	source := nestedCallableDeclarations + strings.Replace(nestedCallableEvaluate, "function Evaluate", "export function Evaluate", 1)
	data, d, e := invokeLibrary(t, buildFrontend(t), source)
	if e != nil {
		t.Fatalf("frontend: %v %s", e, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Exports) != 1 || m.Exports[0].Name != "Evaluate" {
		t.Fatal("private captured callable leaked into export table")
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
		fmt.Fprintln(&want, nestedCallableOracle(x))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 handwritten Go comparisons in the native matrix (see per-mode pass/skip results) through separately compiled library/client")
}

func TestCPPFrontendNestedCallablesBytes(t *testing.T) {
	const source = `function Join(this:string,tail:string="M\x00"):string{this+=tail;return this;}
function Append(this:[2]string,tail:string):[2]string{this[0]+=tail;return this;}
function Evaluate(x:int64):string{
 const base="0123456789abcdef0123456789abcdef\x00\xff"+formatInteger(x);
 const words:[2]string=["a\x00","b\xff"];let original=base;const method=original.Join;original="changed";
 const f=(tail:string="F\x00"):string=>base+tail;const alias=f;
 const g=(tail:string=alias()):string=>method(tail)+"|"+f(tail);
 const h=(tail:string=g()):string=>g(tail)+alias("H");
 const reader=(index:int64=1):string=>words[index];const readAlias=reader;
 const builder=():string=>reader()+readAlias(0)+h("Z");
 const mapped=map(["x","y"],(s:string):string=>g(s)+reader(0));
 const fold=reduce(["P","Q"],(acc:string,s:string):string=>acc+h(s),"");
 const wordMethod=words.Append;const nestedMethod=(tail:string):string=>wordMethod(tail)[0];
 return h()+";"+builder()+";"+mapped[0]+";"+mapped[1]+";"+fold+";"+original+";"+nestedMethod("1")+";"+nestedMethod("2");
}function result():int64{return len(Evaluate(5));}`
	checkTemplateOutput(t, source, func(x int64) string {
		base := "0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(x, 10)
		words := boundMethodWords{"a\x00", "b\xff"}
		original := boundMethodString(base)
		method := original.Join
		original = "changed"
		f := func(tail string) string { return base + tail }
		alias := f
		g := func(tail string) string { return method(tail) + "|" + f(tail) }
		h := func(tail string) string { return g(tail) + alias("H") }
		reader := func(index int64) string { return words[index] }
		readAlias := reader
		builder := func() string { return reader(1) + readAlias(0) + h("Z") }
		var mapped [2]string
		for i, s := range [2]string{"x", "y"} {
			mapped[i] = g(s) + reader(0)
		}
		fold := ""
		for _, s := range [2]string{"P", "Q"} {
			fold += h(s)
		}
		wordMethod := words.Append
		nestedMethod := func(tail string) string { return wordMethod(tail)[0] }
		return strings.Join([]string{h(g(alias("F\x00"))), builder(), mapped[0], mapped[1], fold, string(original), nestedMethod("1"), nestedMethod("2")}, ";")
	}, false)
}

func TestCPPFrontendNestedCallablesEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, templateSource(`import cpp {Reset,Calls,Add,AppendText} from "demo";
function Offset(this:uint64,step:uint64):uint64{return this+step;}
function Tag(this:string,tail:string):string{return this+tail;}
function Evaluate(x:int64):string{
 Reset();const seed=uint64(x);const first=Add(seed,1).Offset;
 const f=(step:uint64=Add(2,3)):uint64=>first(step);
 const g=(step:uint64=f()):uint64=>f(step)+first(step);
 const saved=AppendText("base", "\x00").Tag;
 const text=(tail:string=AppendText("D","!")):string=>saved(tail);
 const nested=(tail:string=text()):string=>text(tail)+saved("N");
 const before=Calls();const a=g();const after=Calls();const b=g(4);const afterExplicit=Calls();
 const word=nested();
 return §${before}|${a}|${after}|${b}|${afterExplicit}|${word}|${Calls()}§;
}function result():int64{return len(Evaluate(5));}`), func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		appendText := func(a, b string) string { count++; return a + b }
		receiver := add(uint64(x), 1)
		first := func(step uint64) uint64 { return receiver + step }
		f := func(step uint64) uint64 { return first(step) }
		g := func(step uint64) uint64 { return f(step) + first(step) }
		prefix := appendText("base", "\x00")
		saved := func(tail string) string { return prefix + tail }
		text := func(tail string) string { return saved(tail) }
		nested := func(tail string) string { return text(tail) + saved("N") }
		before := count
		a := g(f(add(2, 3)))
		after := count
		b := g(4)
		afterExplicit := count
		word := nested(text(appendText("D", "!")))
		return fmt.Sprintf("%d|%d|%d|%d|%d|%s|%d", before, a, after, b, afterExplicit, word, count)
	}, true)
}
