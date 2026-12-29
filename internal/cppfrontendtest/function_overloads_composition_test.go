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

const functionOverloadBytesSource = `type JoinType=(prefix:string,tail:string)=>string;
function Join(prefix:string,tail:string="D\x00"):string{return prefix+tail;}
function Join(prefix:string,n:int64):string{return prefix+formatInteger(n);}
function Join(prefix:string,flag:boolean):string{return flag?prefix+"Y":prefix+"N";}
function Join(prefix:string,words:[2]string):string{words[0]+=prefix;return words[0]+"|"+words[1];}
function Format(n:int64):string{return formatInteger(n);}
function Format(flag:boolean):string{return flag?"true":"false";}
function Read(words:[2]string,index:int64):string{return words[index];}
function Read(words:[2]string,first:boolean):string{return words[first?0:1];}
function Returned():JoinType{return Join;}
function Evaluate(x:int64):string{
 const prefix="0123456789abcdef0123456789abcdef\x00\xff"+Format(x);
 const f:JoinType=Join;const alias=f;const returned=Returned();
 const nested=(tail:string=f(prefix,"N\x00")):string=>alias(prefix,tail);
 const words:[2]string=["A\x00","B\xff"];
 const reader:(words:[2]string,index:int64)=>string=Read;
 const callbacks:[2]JoinType=[Join,returned];const fields:{f:JoinType}={f:Join};
 const mapped=map(["X","Y"],(tail:string):string=>Join(prefix,tail));
 return Join(prefix)+";"+Join(prefix,x)+";"+Join(prefix,x<0)+";"+Join(prefix,words)
  +";"+nested()+";"+nested("E")+";"+reader(words,1)+";"+Read(words,true)
  +";"+callbacks[0](prefix,"Q")+";"+fields.f(prefix,"R")+";"+mapped[0]+";"+mapped[1]+";"+Format(x<0);
}function result():int64{return len(Evaluate(5));}`

func functionOverloadBytesOracle(x int64) string {
	prefix := "0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(x, 10)
	join := func(a, b string) string { return a + b }
	joinNumber := func(a string, n int64) string { return a + strconv.FormatInt(n, 10) }
	joinBool := func(a string, b bool) string {
		if b {
			return a + "Y"
		}
		return a + "N"
	}
	joinWords := func(a string, words [2]string) string { words[0] += a; return words[0] + "|" + words[1] }
	f := join
	alias := f
	nested := func(tail string) string { return alias(prefix, tail) }
	words := [2]string{"A\x00", "B\xff"}
	reader := func(words [2]string, index int64) string { return words[index] }
	callbacks := [2]func(string, string) string{join, join}
	fields := struct{ f func(string, string) string }{join}
	return strings.Join([]string{join(prefix, "D\x00"), joinNumber(prefix, x), joinBool(prefix, x < 0), joinWords(prefix, words),
		nested(f(prefix, "N\x00")), nested("E"), reader(words, 1), words[0], callbacks[0](prefix, "Q"), fields.f(prefix, "R"),
		join(prefix, "X"), join(prefix, "Y"), strconv.FormatBool(x < 0)}, ";")
}

func TestCPPFrontendFunctionOverloadsBytes(t *testing.T) {
	checkTemplateOutput(t, functionOverloadBytesSource, functionOverloadBytesOracle, false)
}

func TestCPPFrontendFunctionOverloadsEvaluationOrder(t *testing.T) {
	const source = `import cpp {Reset,Calls,Add,AppendText} from "demo";
function Combine(a:uint64,b:uint64=Add(3,4)):uint64{return Add(a,b);}
function Combine(a:uint64,b:boolean):uint64{return Add(a,b?1:2);}
function Combine(a:uint64,b:string):uint64{return Add(a,uint64(len(b)));}
function Show(a:string,b:string):string{return AppendText(a,b);}
function Show(a:string,b:boolean):string{return AppendText(a,b?"T":"F");}
function Evaluate(x:int64):string{
 Reset();const a=Combine(Add(uint64(x),1),Add(2,3));const afterA=Calls();
 const b=Combine(Add(uint64(x),2),true);const afterB=Calls();
 const c=Combine(Add(uint64(x),3),AppendText("x","\x00"));const afterC=Calls();
 const d=Combine(Add(uint64(x),4));const afterD=Calls();
 const f:(a:uint64,b:uint64)=>uint64=Combine;const e=f(Add(uint64(x),5),9);const afterE=Calls();
 const word=Show(AppendText("base","\x00"),AppendText("tail","\xff"));
 return §${a}|${afterA}|${b}|${afterB}|${c}|${afterC}|${d}|${afterD}|${e}|${afterE}|${word}|${Calls()}§;
}function result():int64{return len(Evaluate(5));}`
	checkTemplateOutput(t, templateSource(source), func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		appendText := func(a, b string) string { count++; return a + b }
		a := add(add(uint64(x), 1), add(2, 3))
		afterA := count
		b := add(add(uint64(x), 2), 1)
		afterB := count
		c := add(add(uint64(x), 3), uint64(len(appendText("x", "\x00"))))
		afterC := count
		d := add(add(uint64(x), 4), add(3, 4))
		afterD := count
		f := func(a, b uint64) uint64 { return add(a, b) }
		e := f(add(uint64(x), 5), 9)
		afterE := count
		word := appendText(appendText("base", "\x00"), appendText("tail", "\xff"))
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%s|%d", a, afterA, b, afterB, c, afterC, d, afterD, e, afterE, word, count)
	}, true)
}

func TestCPPFrontendFunctionOverloadsLibrary(t *testing.T) {
	source := functionOverloadDeclarations + strings.Replace(functionOverloadEvaluate, "function Evaluate", "export function Evaluate", 1)
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Exports) != 1 || m.Exports[0].Name != "Evaluate" {
		t.Fatal("private overloads leaked into public exports")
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
		fmt.Fprintln(&want, functionOverloadOracle(x))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 handwritten Go comparisons in the native matrix (see per-mode pass/skip results) through separately compiled library/client")
}

func TestCPPFrontendFunctionOverloadsFreestanding(t *testing.T) {
	const source = `type Point={x:int64,y:int64};
function Pick(v:int64=3):int64{return v+1;}
function Pick(v:boolean):int64{return v?7:-7;}
function Pick(v:[2]int64):int64{return v[0]-v[1];}
function Pick(v:Point):int64{return v.x+v.y;}
function Add(this:int64,v:int64=this%3):int64{return this+v;}
function Add(this:int64,v:boolean):int64{return this+(v?7:-7);}
function Evaluate(x:int64):int64{
 const n=x%31;const f:(v:int64)=>int64=n.Add;
 const nested=(v:int64=f()):int64=>Pick(v)+Pick(v<0);
 const pair:int64[2]=[1,4];const point:Point={x:2,y:5};
 return Pick()+Pick(n)+Pick(pair)+Pick(point)+nested()+nested(2)+n.Add(true);
}function result():int64{return Evaluate(5);}`
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 2, FreestandingMaxCallDepth: 16}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatalf("invalid bounded overload module: %v", err)
	}
	for _, op := range []string{`"op":"function-ref"`, `"op":"indirect-call"`} {
		if strings.Contains(string(data), op) {
			t.Fatalf("unresolved static callable: %s", op)
		}
	}
	tooShallow := options
	tooShallow.FreestandingMaxCallDepth = 1
	if out, err := sourcecompiler.Generate(context.Background(), tooShallow, strings.NewReader(source)); err == nil || len(out) != 0 {
		t.Fatal("overload calls escaped the bounded call graph")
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
		nested := func(v int64) int64 { return overloadNumber(v) + overloadBool(v < 0) }
		return overloadNumber(3) + overloadNumber(int64(n)) + 1 - 4 + 2 + 5 + nested(f(int64(n)%3)) + nested(2) + n.PickBool(true)
	})
}
