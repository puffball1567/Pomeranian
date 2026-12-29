package cppfrontendtest

import (
	"fmt"
	"strings"
)

const terminalSwitchHelpers = fieldRefHelpers + `
export function PickInt(a:Resource,b:Resource,key:int64):Resource{
 switch(key%4){
  case 0:return a;
  case 1:{a.owner=box(boxRead(a.owner)+3);return a;}
  case 2:{if(key%3==0){return b;}return a;}
  default:{const selected=key>0?a:b;return selected;}
 }
}
export function ForwardPick(a:Resource,b:Resource,key:int64):Resource{return PickInt(a,b,key);}
export function PickBool(a:Resource,b:Resource,flag:boolean):Resource{
 switch(flag){
  case true:{if(a.tag>0){return a;}return b;}
  default:{switch(a.tag%3){case 0:return b;default:return a;}}
 }
}
export function PickText(a:Resource,b:Resource,key:string):Resource{
 switch(key){
  case a.label:return a;
  case b.label:{boxWrite(b.second,boxRead(b.second)+4);return b;}
  default:{let selected=b;selected.tag+=7;return selected;}
 }
}
export function ConsumeOrRead(r:Resource,key:int64):int64{
 switch(key%3){
  case 0:{const taken=r;return Observe(taken);}
  case 1:{r.owner=box(boxRead(r.owner)+5);}break;
  default:{r.tag+=2;}break;
 }return Observe(r);
}
export function Conditional(r:Resource,flag:boolean):Resource{
 switch(flag){case true:{if(r.tag>0){let picked=r;picked.tag+=9;return picked;}return r;}default:return r;}
}
export function Recurse(r:Resource,depth:int64):Resource{
 switch(depth){case 0:return r;default:{r.tag++;return Recurse(r,depth-1);}}
}
export function LoopPick(n:int64):Resource{
 let i=0;while(i<2){let local=FreshForLoop(n+i);switch(n%2){case 0:return local;default:{local.tag++;return local;}}}
 return FreshForLoop(n+10);
}
function FreshForLoop(n:int64):Resource{
 let lookup=new Map<string,int64>();lookup=mapSet(lookup,"key\0",n+7);
 return {owner:box(n),second:box(n+1),gate:box(n%2==0),tag:n+2,label:"loop\0"+formatInteger(n),data:[n+3,n+4],meta:{ok:n>0,text:"loop\0"},items:[n+5,n+6],lookup:lookup};
}
export function Dispose(r:Resource,trace:Box<int64>,flag:boolean):void{switch(flag){case true:{const taken=r;boxWrite(trace,Observe(taken)+5);return;}default:{boxWrite(trace,Observe(r)+7);return;}}}
export function NoDefault(r:Resource,key:int64):int64{
 switch(key%2){case 0:{let taken=r;taken.tag+=11;return Observe(taken);}}return Observe(r);
}
`
const terminalSwitchMain = `
import {Fresh} from "./resources.kirsrc";
import {ForwardPick,PickBool,PickText,ConsumeOrRead,Conditional,Recurse,LoopPick,NoDefault,Observe,Dispose} from "./choose.kirsrc";
function EvaluateTerminal(seed:int64):string{
 const n=seed%1000;const flag=seed%2==0;
 let a=Fresh(n);let b=Fresh(n+10);const oldLabel=a.label;const identity=refEqual(boxRef(a.owner),boxRef(b.owner))?1:0;
 const picked=ForwardPick(a,b,seed);
 let ba=Fresh(n+20);let bb=Fresh(n+30);const boolPicked=PickBool(ba,bb,flag);
 let ta=Fresh(n+40);let tb=Fresh(n+50);const textKey=seed%3==0?ta.label:seed%3==1?tb.label:"missing\0";const textPicked=PickText(ta,tb,textKey);
 const partial=ConsumeOrRead(Fresh(n+60),seed);const conditional=Conditional(Fresh(n+70),flag);
 const rem=seed%4;const depth=rem<0?-rem:rem;const recursive=Recurse(Fresh(n+80),depth);const fromLoop=LoopPick(n+90);const after=NoDefault(Fresh(n+100),seed);
 const callback=(v:int64):int64=>{let local=box(v);switch(v%2){case 0:{const moved=local;return boxRead(moved)+3;}default:return boxRead(local)+4;}};const callbacks:[2]int64=[n,-n].map(callback);
 let disposeTrace:Box<int64>=box(0);let disposed=Fresh(n+110);Dispose(disposed,disposeTrace,flag);
 const values:[27]int64=[boxRead(picked.owner),picked.tag,boxRead(picked.second),Observe(picked),boxRead(boolPicked.owner),boolPicked.tag,boxRead(textPicked.owner),textPicked.tag,boxRead(textPicked.second),partial,boxRead(conditional.owner),conditional.tag,boxRead(recursive.owner),recursive.tag,boxRead(fromLoop.owner),fromLoop.tag,after,identity,depth,picked.data[0],arrayRead(boolPicked.items,0).value,mapGet(textPicked.lookup,"key\0").value,boxRead(picked.gate)?1:0,len(textKey),callbacks[0],callbacks[1],boxRead(disposeTrace)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+oldLabel+"|"+picked.label+"|"+boolPicked.meta.text+"|"+textKey+"|"+textPicked.label+"|"+recursive.items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func terminalSwitchFiles() map[string]string {
	var source strings.Builder
	source.WriteString(terminalSwitchMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
type Return%s={owner:Box<%s>,tag:int64};
function PickBox%s(a:Box<%s>,b:Box<%s>,flag:boolean):Box<%s>{switch(flag){case true:return a;default:return b;}}
function PickRecord%s(a:Return%s,b:Return%s,flag:boolean):Return%s{switch(flag){case true:return a;default:return b;}}
function TypedTerminal%s(seed:int64):[6]int64{
 const flag=seed%%2==0;const a=box(%s);const b=box(%s);const selected=PickBox%s(a,b,flag);
 const ra:Return%s={owner:box(%s),tag:1};const rb:Return%s={owner:box(%s),tag:2};const record=PickRecord%s(ra,rb,flag);
 return [%s,%s,record.tag,refHas(boxRef(selected))?1:0,refHas(boxRef(record.owner))?1:0,refEqual(boxRef(selected),boxRef(record.owner))?1:0];
}`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, left, right, f.name, f.name, left, f.name, right, f.name, asInteger("boxRead(selected)"), asInteger("boxRead(record.owner)"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "choose.kirsrc": terminalSwitchHelpers}
}
