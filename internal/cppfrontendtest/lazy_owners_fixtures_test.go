package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

const lazyOwnerFunctions = `
export function Take(p:Box<int64>):int64{const q=p;return boxRead(q);}
export function Bump(p:Box<int64>):int64{boxWrite(p,boxRead(p)+1);return boxRead(p);}
export function TakePositive(p:Box<int64>):boolean{return Take(p)>=0;}
export function Touch(p:Box<int64>,tag:int64):void{boxWrite(p,boxRead(p)*11+tag);}
export function Gate(p:Box<int64>,n:int64):boolean{Touch(p,1);return n%2==0;}
export function Visit(p:Box<int64>,tag:int64,n:int64):int64{Touch(p,tag);return n;}
export function FloatStep(p:Box<int64>,tag:int64,n:int64):float64{Touch(p,tag);return float64(n);}
export function Frame(p:Box<int64>,n:int64):{value:int64,text:string}{Touch(p,4);return {value:n,text:formatInteger(n)};}
export function Values(p:Box<int64>,n:int64):Array<int64>{Touch(p,5);return [n,n+1];}
export function Pick<T extends comparable>(p:Box<int64>,a:T,b:T):T{return boxRead(p)>0?a:b;}
export function Transfers(n:int64):[5]int64{
 let p=box(n);
 const first=n%2==0?Take(p):Take(p);
 p=box(n+2);const second=n%2==0?Take(p):Bump(p);
 p=box(n+3);const both=n%2==0&&TakePositive(p);
 p=box(n+4);const either=n%2==0||TakePositive(p);
 p=box(n+5);return [first,second,both?1:0,either?1:0,boxRead(p)];
}`

const lazyOwnerMain = `import {Take,Bump,TakePositive,Touch,Gate,Visit,FloatStep,Frame,Values,Pick,Transfers} from "./owners.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;let trace:Box<int64>=box(0);
 const choice=Gate(trace,n)?Visit(trace,2,n):Visit(trace,3,-n);
 const both=Gate(trace,n+1)&&Gate(trace,n+2);
 const either=Gate(trace,n+3)||Gate(trace,n+4);
 const nested=Gate(trace,n+5)?(Gate(trace,n+6)?Visit(trace,7,n+7):Visit(trace,8,n+8)):Visit(trace,9,n+9);
 const neighbor=n%2==0?nextAfter(FloatStep(trace,1,n),FloatStep(trace,2,n+1)):nextUp(FloatStep(trace,3,n));
 const frame=n<0?Frame(trace,n):Frame(trace,n+1);
 const values=n%2==0?Values(trace,n):Values(trace,-n);
 const gauge=box(n);const word=Pick(gauge,"positive","nonpositive");const simple=n>=0?boxRead(gauge):-boxRead(gauge);
 const moved=Transfers(n);
 const classify=(v:int64):int64=>{let local=box(v);return v<0?Bump(local):boxRead(local);};
 const inputs:int64[3]=[-1,0,1];
 const callbacks:[3]int64=inputs.map(classify);
 const fields:[16]int64=[choice,both?1:0,either?1:0,nested,frame.value,values.at(0).value,values.at(1).value,moved[0],moved[1],moved[2],moved[3],moved[4],callbacks[0],callbacks[1],callbacks[2],simple];
 return fields.map((v:int64):string=>formatInteger(v)).join("|")+"|"+frame.text+"|"+word+"|"+formatInteger(bitCast<uint64>(neighbor))+"|"+formatInteger(boxRead(trace));
}
function result():int64{return 0;}`

func lazyOwnerFiles() map[string]string {
	return map[string]string{"owners.kirsrc": lazyOwnerFunctions, "main.kirsrc": lazyOwnerMain}
}

func lazyOwnerInputs() []int64 {
	rows := []int64{math.MinInt64, math.MinInt64 + 1, -1001, -1000, -999, -1, 0, 1, 999, 1000, 1001, math.MaxInt64 - 1, math.MaxInt64}
	for n := int64(-512); n <= 512; n++ {
		rows = append(rows, n)
	}
	rng := rand.New(rand.NewSource(701933))
	for i := 0; i < 512; i++ {
		rows = append(rows, int64(rng.Uint64()))
	}
	return rows
}

// This reference uses ordinary Go values and conditional evaluation. It does
// not reproduce KIR ownership inference or native expression emission.
func handwrittenLazyOwners(seed int64) string {
	n := seed % 1000
	trace := int64(0)
	touch := func(tag int64) { trace = trace*11 + tag }
	gate := func(v int64) bool { touch(1); return v%2 == 0 }
	visit := func(tag, v int64) int64 { touch(tag); return v }
	choice := int64(0)
	if gate(n) {
		choice = visit(2, n)
	} else {
		choice = visit(3, -n)
	}
	both := gate(n+1) && gate(n+2)
	either := gate(n+3) || gate(n+4)
	nested := int64(0)
	if gate(n + 5) {
		if gate(n + 6) {
			nested = visit(7, n+7)
		} else {
			nested = visit(8, n+8)
		}
	} else {
		nested = visit(9, n+9)
	}
	var neighbor float64
	if n%2 == 0 {
		a := float64(visit(1, n))
		b := float64(visit(2, n+1))
		neighbor = math.Nextafter(a, b)
	} else {
		neighbor = math.Nextafter(float64(visit(3, n)), math.Inf(1))
	}
	touch(4)
	frame := n
	if n >= 0 {
		frame = n + 1
	}
	touch(5)
	value := n
	if n%2 != 0 {
		value = -n
	}
	second := n + 2
	if n%2 != 0 {
		second++
	}
	and := n%2 == 0 && n+3 >= 0
	or := n%2 == 0 || n+4 >= 0
	b := func(v bool) int64 {
		if v {
			return 1
		}
		return 0
	}
	fields := []int64{choice, b(both), b(either), nested, frame, value, value + 1, n, second, b(and), b(or), n + 5, 0, 0, 1, absLazyOwner(n)}
	var text []string
	for _, v := range fields {
		text = append(text, strconv.FormatInt(v, 10))
	}
	word := "nonpositive"
	if n > 0 {
		word = "positive"
	}
	return strings.Join(text, "|") + fmt.Sprintf("|%d|%s|%d|%d", frame, word, math.Float64bits(neighbor), trace)
}

func absLazyOwner(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
