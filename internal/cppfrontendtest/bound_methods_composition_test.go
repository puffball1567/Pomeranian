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

func TestCPPFrontendBoundMethodsFreestanding(t *testing.T) {
	const source = `type Point={x:int64,y:int64};
function Add(this:int64,delta:int64=this%3):int64{return this+delta;}
function Add(this:Point,delta:int64=this.y):int64{this.x+=delta;return this.x+this.y;}
function Add(this:[2]int64,delta:int64):int64{this[0]+=delta;return this[0]-this[1];}
function Evaluate(x:int64):int64{
 const n=x%31;let p:Point={x:n,y:4};const f=p.Add;const alias=f;p.x=99;
 let pair:[2]int64=[n,3];const pairMethod=pair.Add;pair[0]=99;
 let value=n;const scalar=value.Add;value=99;
 return f()+alias(2)+alias(2)+pairMethod(1)+scalar()+scalar(2)+p.x+pair[0]+value;
}function result():int64{return Evaluate(5);}`
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 2, FreestandingMaxCallDepth: 4}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	tooShallow := options
	tooShallow.FreestandingMaxCallDepth = 3
	if out, err := sourcecompiler.Generate(context.Background(), tooShallow, strings.NewReader(source)); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "call depth 4") {
		t.Fatalf("receiver default adapter escaped the call-depth bound: %v", err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatalf("invalid bounded method KIR: %v", err)
	}
	var symbol string
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" || strings.Contains(string(data), `"op":"function-ref"`) || strings.Contains(string(data), `"op":"indirect-call"`) {
		t.Fatal("freestanding method binding retained runtime callable state")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, symbol, func(x int64) int64 {
		n := x % 31
		p := boundMethodPoint{n, 4}
		f := p.Add
		alias := f
		p.x = 99
		pair := boundMethodPair{n, 3}
		pairMethod := pair.Add
		pair[0] = 99
		value := boundMethodInt(n)
		scalar := value.Add
		value = 99
		return f(4) + alias(2) + alias(2) + pairMethod(1) + scalar(n%3) + scalar(2) + p.x + pair[0] + int64(value)
	})
}

func TestCPPFrontendBoundMethodsLibrary(t *testing.T) {
	source := boundMethodDeclarations + strings.Replace(boundMethodEvaluate, "function Evaluate", "export function Evaluate", 1)
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Exports) != 1 || m.Exports[0].Name != "Evaluate" {
		t.Fatal("bound method state leaked into exports")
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
		fmt.Fprintln(&want, boundMethodOracle(x))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 handwritten Go comparisons in the native matrix (see per-mode pass/skip results) through separately compiled public library/client")
}

type boundMethodWords [2]string

func (words boundMethodWords) Append(tail string) [2]string {
	words[0] += tail
	return [2]string{words[0], words[1]}
}

func TestCPPFrontendBoundMethodsBytes(t *testing.T) {
	const source = `function Join(this:string,tail:string="!\x00"):string{this+=tail;return this;}
function Append(this:[2]string,tail:string):[2]string{this[0]+=tail;return this;}
function Evaluate(x:int64):string{
 let text="0123456789abcdef0123456789abcdef\x00\xff"+formatInteger(x);
 const f=text.Join;const alias=f;const prefix=text;text="changed";
 const captured=(tail:string="C\x00"):string=>prefix+tail;const capturedAlias=captured;
 const savedWords:[2]string=["saved\x00","other\xff"];
 const reader=(index:int64=1):string=>savedWords[index];const readerAlias=reader;
 let words:[2]string=["first\x00","second\xff"];const append=words.Append;const second=append;words[0]="new";
 const a=append("A");const b=second("B");const values=map(["X","\xff"],alias);
 return f()+"|"+alias("tail\x00")+"|"+values[0]+"|"+values[1]+"|"+text+"|"+a[0]+"|"+a[1]+"|"+b[0]+"|"+b[1]+"|"+words[0]+"|"+capturedAlias()+"|"+capturedAlias("D")+"|"+readerAlias()+"|"+readerAlias(0);
}function result():int64{return len(Evaluate(5));}`
	checkTemplateOutput(t, source, func(x int64) string {
		text := boundMethodString("0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(x, 10))
		f := text.Join
		alias := f
		prefix := string(text)
		text = "changed"
		captured := func(tail string) string { return prefix + tail }
		capturedAlias := captured
		savedWords := [2]string{"saved\x00", "other\xff"}
		reader := func(index int64) string { return savedWords[index] }
		readerAlias := reader
		words := boundMethodWords{"first\x00", "second\xff"}
		appendWord := words.Append
		second := appendWord
		words[0] = "new"
		a, b := appendWord("A"), second("B")
		return strings.Join([]string{f("!\x00"), alias("tail\x00"), alias("X"), alias("\xff"), string(text), a[0], a[1], b[0], b[1], words[0], capturedAlias("C\x00"), capturedAlias("D"), readerAlias(1), readerAlias(0)}, "|")
	}, false)
}

func TestCPPFrontendBoundMethodsEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, templateSource(`import cpp {Reset,Calls,Add,AppendText} from "demo";
function Offset(this:uint64,step:uint64):uint64{return this+step;}
function Tag(this:string,tail:string):string{return this+tail;}
function Evaluate(x:int64):string{
 Reset();const before=Calls();const f=Add(uint64(x),1).Offset;const after=Calls();const alias=f;
 const first=alias(2);const second=f(3);const afterCalls=Calls();
 const text=AppendText("base", "\x00").Tag;const textAlias=text;const afterText=Calls();
 const unused=Add(2,3).Offset;const afterUnused=Calls();
 return §${before}|${after}|${first}|${second}|${afterCalls}|${afterText}|${text("A")}|${textAlias("B")}|${afterUnused}|${Calls()}§;
}function result():int64{return len(Evaluate(5));}`), func(x int64) string {
		receiver := uint64(x) + 1
		f := func(step uint64) uint64 { return receiver + step }
		alias := f
		text := boundMethodString("base\x00").Join
		textAlias := text
		return fmt.Sprintf("0|1|%d|%d|1|2|%s|%s|3|3", alias(2), f(3), text("A"), textAlias("B"))
	}, true)
}
