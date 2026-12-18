package cppfrontendtest

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const interfaceSource = `
interface Calculator {
 run(value:int64):int64
 tag:int64
 notify(value:int64):void
}
type Alias=Calculator;
function Inc(v:int64):int64{return v+1;}
function Twice(v:int64):int64{return v*2;}
function Neg(v:int64):int64{return -v;}
function Ignore(v:int64):void{}
function First():Calculator{return {run:Inc,tag:11,notify:Ignore};}
function Second():Alias{return {notify:Ignore,tag:29,run:Twice};}
function Choose(flag:boolean):Calculator{if(flag){return First();}return Second();}
function Apply(value:Calculator,x:int64):int64{value.notify(x);return value.run(x)+value.tag;}
function Evaluate(seed:int64):int64{
 const x=seed%101;const first=First();const second=Second();
 let selected=Choose(x<0);const snapshot=selected;selected.run=Neg;selected.tag+=3;
 const rows:[2]Calculator=[first,second];let sum=0;
 for(const [i,value] of rows.entries()){sum+=Apply(value,x+i);}
 const nested:{item:Calculator}={item:Choose(x>=0)};const callback=selected.run;
 let copy=rows;copy[0].run=Twice;copy[1].tag=7;
 return sum+Apply(selected,x)+Apply(snapshot,x)+Apply(nested.item,x)+callback(x)
  +Apply(copy[0],x)+Apply(copy[1],x)+Apply(rows[0],x)+Apply(rows[1],x);
}
function result():int64{return Evaluate(5);}`

// The independent Go implementation uses real interface dispatch for the two
// implementations, and a value adapter for explicit method-field replacement.
type handwrittenCalculator interface {
	Run(int64) int64
	Tag() int64
	Notify(int64)
}
type handwrittenFirstCalculator struct{}

func (handwrittenFirstCalculator) Run(v int64) int64 { return v + 1 }
func (handwrittenFirstCalculator) Tag() int64        { return 11 }
func (handwrittenFirstCalculator) Notify(int64)      {}

type handwrittenSecondCalculator struct{}

func (handwrittenSecondCalculator) Run(v int64) int64 { return v * 2 }
func (handwrittenSecondCalculator) Tag() int64        { return 29 }
func (handwrittenSecondCalculator) Notify(int64)      {}

type handwrittenCalculatorAdapter struct {
	run func(int64) int64
	tag int64
}

func (v handwrittenCalculatorAdapter) Run(n int64) int64 { return v.run(n) }
func (v handwrittenCalculatorAdapter) Tag() int64        { return v.tag }
func (handwrittenCalculatorAdapter) Notify(int64)        {}

func handwrittenInterfaces(seed int64) int64 {
	x := seed % 101
	first, second := handwrittenFirstCalculator{}, handwrittenSecondCalculator{}
	choose := func(flag bool) handwrittenCalculator {
		if flag {
			return first
		}
		return second
	}
	apply := func(v handwrittenCalculator, n int64) int64 {
		v.Notify(n)
		return v.Run(n) + v.Tag()
	}
	snapshot := choose(x < 0)
	selected := handwrittenCalculatorAdapter{func(v int64) int64 { return -v }, snapshot.Tag() + 3}
	rows := [2]handwrittenCalculator{first, second}
	var sum int64
	for i, value := range rows {
		sum += apply(value, x+int64(i))
	}
	nested := choose(x >= 0)
	callback := selected.Run
	copy := rows
	copy[0] = handwrittenCalculatorAdapter{second.Run, first.Tag()}
	copy[1] = handwrittenCalculatorAdapter{second.Run, 7}
	return sum + apply(selected, x) + apply(snapshot, x) + apply(nested, x) + callback(x) +
		apply(copy[0], x) + apply(copy[1], x) + apply(rows[0], x) + apply(rows[1], x)
}

func interfaceModule(t *testing.T, source string) kir.Module {
	t.Helper()
	data, diag, err := invoke(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCPPFrontendInterfacesDifferential(t *testing.T) {
	m := interfaceModule(t, interfaceSource)
	// A single Apply body dispatches on its parameter. This guards against a
	// parser-only implementation or replacement with one fixed method target.
	var apply, evaluate string
	for _, f := range m.Functions {
		if f.Name == "Apply" {
			data, err := json.Marshal(f.Body)
			if err != nil || !strings.Contains(string(data), `"indirect-call"`) {
				t.Fatal("missing interface dispatch", err)
			}
			apply = f.Symbol
		}
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if apply == "" || evaluate == "" {
		t.Fatal("missing dispatch or entry function")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-999, -101, -1, 0, 1, 101, 999}
	rng := rand.New(rand.NewSource(817203))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2000001)-1000000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenInterfaces(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("%d inputs x five native modes = %d handwritten Go interface matches", len(seeds), len(seeds)*5)
}

func TestCPPFrontendInterfaceSignatures(t *testing.T) {
	source := `
interface Empty {}
interface Provider { factory():Builder; }
interface Builder { build(x:int64):[2]int64; sum(values:[2]int64,):int64; callback:()=>int64; }
interface Nullable {run(value:int64):int64;notify(value:int64):void;}
function Build(n:int64):[2]int64{return [n,n+1];}
function Sum(v:[2]int64):int64{return v[0]+v[1];}
function One():int64{return 1;}
function Inc(n:int64):int64{return n+1;}
function Factory():Builder{return {build:Build,sum:Sum,callback:One};}
function Evaluate(n:int64):int64{const empty:Empty={};const p:Provider={factory:Factory};
 const b=p.factory();let value:Nullable={run:null,notify:null};const missing=value.run==null;
 value.notify?.(3);const fallback=value.run??Inc;value.run=Inc;
 return b.sum(b.build(n))+b.callback()+(empty=={}?1:0)+(missing?7:0)+fallback(3)+value.run(5);}
function result():int64{return Evaluate(5);}`
	m := interfaceModule(t, source)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<128;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("30\n", 128), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
