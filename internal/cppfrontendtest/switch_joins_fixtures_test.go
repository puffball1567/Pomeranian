package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const switchJoinHelpers = ownerProjectionHelpers + `
export function Rebuild(r:Resource,trace:Box<int64>,key:int64,n:int64):Resource{
 switch(key%3){
  case 0:{const taken=r;boxWrite(trace,boxRead(trace)+boxRead(taken.owner));r=Make(trace,1,n+10);}break;
  case 1:{if(key%2==0){const taken=r;r=Make(trace,2,n+20);break;}r=Make(trace,3,n+30);}break;
  default:{const taken=r;r=Make(trace,4,n+40);}
 }return r;
}
function Label(r:Resource,trace:Box<int64>):int64{boxWrite(trace,boxRead(trace)*11+8);return boxRead(r.owner)==boxRead(r.owner)?1:2;}
export function Falling(r:Resource,trace:Box<int64>,key:int64,n:int64):Resource{
 switch(key%3){
  case 0:{const taken=r;boxWrite(trace,boxRead(trace)+boxRead(taken.owner));}
  case Label(r,trace):{r=Make(trace,5,n+50);}break;
  default:{r=Make(trace,6,n+60);}
 }return r;
}
export function PriorMove(key:int64,n:int64):int64{
 let r=Fresh(n);const before=r;
 switch(key%2){case 0:{r=Fresh(n+1);}break;default:{r=Fresh(n+2);}break;}
 return boxRead(r.owner)+boxRead(before.owner);
}
export function Nested(key:int64,n:int64):int64{
 let p=box(n);
 switch(key%2){
  case 0:{const taken=p;switch(n%2){case 0:break;default:break;}while(false){break;}p=box(boxRead(taken)+3);}break;
  default:{if(n>0){return boxRead(p)+4;}p=box(n+5);}break;
 }return boxRead(p);
}
export function LocalLoop(n:int64):int64{
 let i=0;let total=0;
 while(i<3){let p=box(n+i);switch(i%2){case 0:{const taken=p;p=box(boxRead(taken)+1);}break;default:{p=box(n+i+2);}break;}total+=boxRead(p);i++;}
 return total;
}
export function NoDefault(n:int64,key:int64):int64{
 let p=box(n);switch(key%2){case 0:{const view=boxRef(p);refRead(view);} // view ends before transfer
  case 1:{const taken=p;p=box(boxRead(taken)+7);}break;}
 return boxRead(p);
}
`
const switchJoinMain = `
import {Fresh,Rebuild,Falling,PriorMove,Nested,LocalLoop,NoDefault} from "./joins.kirsrc";
function EvaluateJoins(seed:int64):string{
 const n=seed%1000;let trace:Box<int64>=box(0);let original=Fresh(n);const saved=original.label;
 const r=Rebuild(original,trace,seed,n);const s=Falling(Fresh(n+100),trace,seed,n+100);
 const callback=(v:int64):int64=>{let p=box(v);switch(v%2){case 0:{const taken=p;p=box(boxRead(taken)+3);}break;default:{p=box(v+4);}break;}return boxRead(p);};
 const callbacks:[2]int64=[n,-n].map(callback);
 const values:[17]int64=[boxRead(r.owner),r.tag,boxRead(r.second),boxRead(s.owner),s.tag,boxRead(trace),PriorMove(seed,n),Nested(seed,n),LocalLoop(n),NoDefault(n,seed),r.data[0],arrayRead(s.items,0).value,mapGet(r.lookup,"key\0").value,boxRead(s.gate)?1:0,callbacks[0],callbacks[1],len(r.label)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+saved+"|"+r.label+"|"+s.meta.text;
}function result():int64{return 0;}`

func switchJoinFiles() map[string]string {
	var source strings.Builder
	source.WriteString(switchJoinMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function TypedJoins%s(seed:int64):[4]int64{
 let p=box(%s);let r:{owner:Box<%s>,tag:int64}={owner:box(%s),tag:1};
 switch(seed%%2){case 0:{const taken=p;p=box(%s);const record=r;r={owner:box(boxRead(record.owner)),tag:2};}break;
 default:{p=box(%s);const record=r;r={owner:box(%s),tag:3};}break;}
 return [%s,%s,r.tag,refEqual(boxRef(p),boxRef(r.owner))?1:0];
}`, f.name, left, f.name, left, left, right, right, asInt("boxRead(p)"), asInt("boxRead(r.owner)"))
	}
	return map[string]string{"main.kirsrc": source.String(), "joins.kirsrc": switchJoinHelpers}
}

// This oracle uses ordinary Go values and control flow, independently of KIR.
func handwrittenSwitchJoins(seed int64) string {
	n := seed % 1000
	trace := int64(0)
	makeValue := func(tag, value int64) projectionReferenceResource {
		trace = trace*11 + tag
		return projectionReferenceFresh(value)
	}
	original := projectionReferenceFresh(n)
	var r projectionReferenceResource
	switch seed % 3 {
	case 0:
		trace += original.owner
		r = makeValue(1, n+10)
	case 1:
		if seed%2 == 0 {
			r = makeValue(2, n+20)
		} else {
			r = makeValue(3, n+30)
		}
	default:
		r = makeValue(4, n+40)
	}
	incoming := projectionReferenceFresh(n + 100)
	var s projectionReferenceResource
	// Dynamic labels run during dispatch, never again on fallthrough.
	switch seed % 3 {
	case 0:
		trace += incoming.owner
		s = makeValue(5, n+150)
	default:
		trace = trace*11 + 8
		if seed%3 == 1 {
			s = makeValue(5, n+150)
		} else {
			s = makeValue(6, n+160)
		}
	}
	prior, nested, nd := 2*n+2, n+5, n
	if seed%2 == 0 {
		prior = 2*n + 1
		nested = n + 3
		nd = n + 7
	} else if n > 0 {
		nested = n + 4
	}
	if seed%2 == 1 {
		nd = n + 7
	}
	callback := func(v int64) int64 {
		if v%2 == 0 {
			return v + 3
		}
		return v + 4
	}
	gate := int64(0)
	if s.gate {
		gate = 1
	}
	values := []int64{r.owner, r.tag, r.second, s.owner, s.tag, trace, prior, nested, 3*n + 7, nd, r.data[0], s.items[0], r.lookup["key\x00"], gate, callback(n), callback(-n), int64(len(r.label))}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(text, "|") + "|" + original.label + "|" + r.label + "|" + s.metaText
}
