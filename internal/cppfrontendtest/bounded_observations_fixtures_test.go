package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const boundedObservationHelpers = `
type Checked={ok:boolean,value:int64};
export function Make(trace:Box<int64>,tag:int64,n:int64):BoundedBox<int64>{boxWrite(trace,boxRead(trace)*11+tag);return tryBox(n);}
export function Pass(p:BoundedBox<int64>):BoundedBox<int64>{return p;}
export function Chosen(flag:boolean,a:BoundedBox<int64>,b:BoundedBox<int64>):Checked{return boxReadChecked(flag?a:b);}
export function Pair(a:Checked,b:Checked):[4]int64{return [a.ok?1:0,a.value,b.ok?1:0,b.value];}
export function Flags(a:boolean,b:boolean):[2]boolean{return [a,b];}`

const boundedObservationMain = `
import {Make,Pass,Chosen,Pair,Flags} from "./owners.kirsrc";
type Checked={ok:boolean,value:int64};
function Evaluate(seed:int64):[36]int64{
 const n=seed%1000;const flag=n%2==0;let trace:Box<int64>=box(0);
 const first=boxReadChecked(tryBox(n));
 const has=boxHas(tryBox(n+1));
 const lazy=boxHas(Make(trace,1,n))?boxReadChecked(Make(trace,2,n+2)):boxReadChecked(Make(trace,3,n+3));
 const selected=boxReadChecked(flag?Make(trace,4,n+4):Make(trace,5,n+5));
 const forwarded=boxReadChecked(Pass(tryBox(n+6)));
 const andBoth=boxHas(tryBox(n))&&boxHas(tryBox(n+1));
 const orBoth=boxHas(tryBox(n))||boxHas(tryBox(n+1));
 const read=(v:int64):Checked=>boxReadChecked(tryBox(v));
 const mapped:[2]Checked=[n,n+1].map(read);
 let chosen=false;let spare:Checked={ok:false,value:0};
 {
  const a=tryBox(n+7);const b=tryBox(n+8);
  chosen=boxHas(flag?a:b);spare=boxReadChecked(tryBox(n+9));
 }
 const pair=Pair(boxReadChecked(tryBox(n+10)),boxReadChecked(tryBox(n+11)));
 const values:[2]Checked=[boxReadChecked(tryBox(n+12)),boxReadChecked(tryBox(n+13))];
 const sum=boxReadChecked(tryBox(n+14)).value+boxReadChecked(tryBox(n+15)).value;
 const flags=Flags(boxHas(tryBox(n)),boxHas(tryBox(n+1)));
 let pickedCall:Checked={ok:false,value:0};let callSpare:Checked={ok:false,value:0};
 {const a=tryBox(n+16);const b=tryBox(n+17);pickedCall=Chosen(flag,a,b);callSpare=boxReadChecked(tryBox(n+18));}
 const final=tryBox(42);const reused=boxReadChecked(final);
 return [first.ok?1:0,first.value,has?1:0,lazy.ok?1:0,lazy.value,selected.ok?1:0,selected.value,forwarded.ok?1:0,forwarded.value,andBoth?1:0,orBoth?1:0,mapped[0].ok?1:0,mapped[0].value,mapped[1].ok?1:0,mapped[1].value,chosen?1:0,spare.ok?1:0,spare.value,pair[0],pair[1],pair[2],pair[3],values[0].ok?1:0,values[0].value,values[1].ok?1:0,values[1].value,sum,reused.ok?1:0,reused.value,boxRead(trace),flags[0]?1:0,flags[1]?1:0,pickedCall.ok?1:0,pickedCall.value,callSpare.ok?1:0,callSpare.value];
}
function result():int64{return 0;}`

const boundedObservationText = `
function TextCase(seed:int64):string{
 const n=seed%1000;
 const texts:[2]string=[formatInteger(boxReadChecked(tryBox(n)).value),formatInteger(boxReadChecked(tryBox(n+1)).value)];
 const records:[2]{ok:boolean,label:string}=[{ok:boxHas(tryBox(n)),label:"left\0"+formatInteger(n)},{ok:boxHas(tryBox(n+1)),label:"right\0"+formatInteger(n+1)}];
 const groups:[2][2]Checked=[[boxReadChecked(tryBox(n+2)),boxReadChecked(tryBox(n+3))],[boxReadChecked(tryBox(n+4)),boxReadChecked(tryBox(n+5))]];
 return texts.join(",")+"|"+records[0].label+"|"+records[1].label+"|"+(records[0].ok?"1":"0")+(records[1].ok?"1":"0")+"|"+groups.flat().map((r:Checked):string=>formatInteger(r.value)).join(",");
}`

func boundedObservationFiles() map[string]string {
	var source strings.Builder
	source.WriteString(boundedObservationMain)
	source.WriteString(boundedObservationText)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(seed+1)"
		asInteger := func(value string) string { return "int64(" + value + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(value string) string { return "(" + value + "?1:0)" }
		}
		checked := "{ok:boolean,value:" + f.name + "}"
		fmt.Fprintf(&source, `function Typed%s(seed:int64):[10]int64{
 const flag=seed%%2==0;
 const first=boxReadChecked(tryBox(%s));
 const selected=boxReadChecked(flag?tryBox(%s):tryBox(%s));
 const has=boxHas(tryBox(%s));
 const read=(v:%s):%s=>boxReadChecked(tryBox(v));
 const values:[2]%s=[%s,%s];const mapped=values.map(read);
 const again=boxHas(tryBox(%s));
 return [first.ok?1:0,%s,selected.ok?1:0,%s,has?1:0,mapped[0].ok?1:0,%s,mapped[1].ok?1:0,%s,again?1:0];
}`, f.name, left, left, right, left, f.name, checked, f.name, left, right, right, asInteger("first.value"), asInteger("selected.value"), asInteger("mapped[0].value"), asInteger("mapped[1].value"))
	}
	return map[string]string{"owners.kirsrc": boundedObservationHelpers, "main.kirsrc": source.String()}
}

func handwrittenBoundedObservation(seed int64, capacity uint32) [36]int64 {
	n := seed % 1000
	flag := n%2 == 0
	trace := int64(1)
	if capacity == 0 {
		trace = trace*11 + 3
	} else {
		trace = trace*11 + 2
	}
	if flag {
		trace = trace*11 + 4
	} else {
		trace = trace*11 + 5
	}
	var result [36]int64
	result[29] = trace
	if capacity == 0 {
		return result
	}
	selected := n + 4
	if !flag {
		selected = n + 5
	}
	result = [36]int64{1, n, 1, 1, n + 2, 1, selected, 1, n + 6, 0, 1, 1, n, 1, n + 1, 0, 0, 0, 1, n + 10, 1, n + 11, 1, n + 12, 1, n + 13, n*2 + 29, 1, 42, trace, 1, 1, 0, 0, 1, n + 18}
	if flag || capacity >= 2 {
		result[15], result[16], result[17] = 1, 1, n+9
		result[32], result[33] = 1, n+16
		if !flag {
			result[33] = n + 17
		}
	}
	// Native boolean temporaries retain the first slot until the chain ends.
	// Array observations instead finish each independent value snapshot first.
	if capacity >= 2 {
		result[9] = 1
	}
	return result
}

func handwrittenBoundedTyped(typ string, seed int64, capacity uint32) [10]int64 {
	if capacity == 0 {
		return [10]int64{}
	}
	var left, right int64
	if typ == "boolean" {
		left, right = 0, 0
		if seed >= 0 {
			left = 1
		} else {
			right = 1
		}
	} else {
		left, right = ownerSelectionInteger(typ, seed), ownerSelectionInteger(typ, seed+1)
	}
	selected := left
	if seed%2 != 0 {
		selected = right
	}
	return [10]int64{1, left, 1, selected, 1, 1, left, 1, right, 1}
}

func handwrittenBoundedText(seed int64, capacity uint32) string {
	n := seed % 1000
	values := make([]string, 6)
	for i := range values {
		value := int64(0)
		if capacity > 0 {
			value = n + int64(i)
		}
		values[i] = strconv.FormatInt(value, 10)
	}
	flags := "00"
	if capacity > 0 {
		flags = "11"
	}
	return strings.Join(values[:2], ",") + "|left\x00" + strconv.FormatInt(n, 10) + "|right\x00" + strconv.FormatInt(n+1, 10) + "|" + flags + "|" + strings.Join(values[2:], ",")
}
