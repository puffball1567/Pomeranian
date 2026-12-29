package cppfrontendtest

import (
	"fmt"
	"strings"
)

const sharedControlHelpers = `
type Owner=SharedBox<int64>;type Observer=WeakBox<int64>;
export function Retain(p:Owner,flag:boolean):Owner{switch(flag){case true:{let i=0;while(i<1){const alias=p;return alias;}return p;}default:return p;}}
export function Rebind(p:Owner,n:int64,count:int64):Owner{for(let i=0;i<count;i++){switch(i%2){case 0:{p=sharedBox(n+i);continue;}default:{p=null;}break;}}return p;}
export function Expired(n:int64):Observer{let w:Observer=null;do{const p=sharedBox(n);w=weakBox(p);}while(false);return w;}
export function Early(n:int64,key:int64):Observer{let w:Observer=null;for(let i=0;i<3;i++){const p=sharedBox(n+i);w=weakBox(p);switch(key%3){case 0:return w;case 1:break;default:continue;}break;}return w;}
export function Label(w:Observer,trace:Box<int64>):int64{boxWrite(trace,boxRead(trace)*11+8);return weakRead(w).ok?1:2;}
export function Probe(w:Observer,trace:Box<int64>):boolean{boxWrite(trace,boxRead(trace)*11+9);return weakRead(w).ok;}
export function TextKeep(p:Owner,key:string):Owner{switch(key){case "keep\0":{const local=p;return local;}default:return null;}}
export function LoopCopy(p:Owner,count:int64):Owner{let result=p;for(let i=0;i<count;i++){const local=result;result=local;const w=weakBox(local);weakRead(w);}return result;}
`
const sharedControlMain = `
import {Retain,Rebind,Expired,Early,Label,Probe,TextKeep} from "./handles.kirsrc";
function EvaluateSharedControl(seed:int64):string{
 const n=seed%1000;const rem=seed%4;const count=rem<0?-rem:rem;const flag=seed%2==0;let trace:Box<int64>=box(0);
 let p=sharedBox(n);let alias=Retain(p,flag);const original=weakBox(p);const same=original;
 switch(seed%3){case 0:{const local=p;p=null;sharedRead(local);boxWrite(trace,boxRead(trace)*11+1);}
 case Label(original,trace):{alias=null;boxWrite(trace,boxRead(trace)*11+2);}break;
 default:{p=null;alias=null;boxWrite(trace,boxRead(trace)*11+3);}}
 const phase=weakRead(original);p=null;alias=null;const expired=weakRead(original);
 let current=sharedBox(n+10);let prior:WeakBox<int64> =null;let remembered:WeakBox<int64> =null;let kept:SharedBox<int64> =null;let sum=0;
 for(let i=0;i<count;i++){prior=weakBox(current);if(i==0){remembered=prior;kept=current;}
  {const transient=current;current=null;sum+=weakRead(prior).ok?1:0;sharedRead(transient);}
  sum+=weakRead(prior).ok?10:100;current=sharedBox(n+20+i);switch(i%2){case 0:continue;default:{sum+=1000;}break;}}
 const last=weakRead(prior);const saved=weakRead(remembered);kept=null;const savedAfter=weakRead(remembered);
 const rebound=Rebind(current,n+100,count);const returned=Retain(rebound,flag);const text=TextKeep(returned,flag?"keep\0":"drop\0");
 let tries=0;{let gate=sharedBox(n+200);const observer=weakBox(gate);while(Probe(observer,trace)){gate=null;tries++;}}
 let dow:WeakBox<int64> =null;let j=0;do{const owner=sharedBox(n+300+j);dow=weakBox(owner);j++;if(j<count){continue;}}while(j<count);
 const callback=(v:int64):int64=>{let owner=sharedBox(v);const w=weakBox(owner);let seen=0;for(let i=0;i<2;i++){const copy=owner;owner=null;seen=weakRead(w).ok?1:0;if(i==0){owner=copy;continue;}}return seen*10+(weakRead(w).ok?1:0);};
 const values:[26]int64=[phase.value,phase.ok?1:0,expired.ok?1:0,sum,sharedRead(current).value,last.value,last.ok?1:0,saved.value,saved.ok?1:0,savedAfter.ok?1:0,sharedRead(rebound).value,sharedRead(rebound).ok?1:0,sharedEqual(current,rebound)?1:0,sharedEqual(rebound,returned)?1:0,tries,boxRead(trace),j,weakRead(dow).ok?1:0,weakRead(Expired(n)).ok?1:0,weakEqual(original,same)?1:0,weakEqual(original,prior)?1:0,callback(n),callback(-n),weakRead(Early(n,seed)).ok?1:0,sharedRead(text).value,sharedRead(text).ok?1:0];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|shared\0"+formatInteger(count);
}function result():int64{return 0;}`

func sharedControlFiles() map[string]string {
	var source strings.Builder
	source.WriteString(sharedControlMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function TypedSharedControl%s(seed:int64):[6]int64{
 let p=sharedBox(%s);const w=weakBox(p);let keep:SharedBox<%s> =null;let i=0;
 while(i<2){switch(i){case 0:{keep=p;p=null;}break;default:{p=keep;keep=null;}break;}i++;}
 const live=weakRead(w);let q=sharedBox(%s);const z=weakBox(q);
 switch(seed%%2){case 0:{const local=q;q=null;sharedRead(local);}break;default:{q=null;}break;}
 p=null;const dead=weakRead(w);return [%s,live.ok?1:0,dead.ok?1:0,weakEqual(w,w)?1:0,weakEqual(w,z)?1:0,weakRead(z).ok?1:0];
}`, f.name, left, f.name, right, asInt("live.value"))
	}
	return map[string]string{"main.kirsrc": source.String(), "handles.kirsrc": sharedControlHelpers}
}
