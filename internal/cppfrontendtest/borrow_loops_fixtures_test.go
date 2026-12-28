package cppfrontendtest

import (
	"fmt"
	"strings"
)

const borrowLoopHelpers = `
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
function ReadView(v:Ref<int64>):int64{return refRead(v).value;}
function Guard(r:Resource,trace:Box<int64>,limit:int64):boolean{boxWrite(trace,boxRead(trace)+1);return r.tag<limit;}
function ConsumeBox(p:Box<int64>):int64{const moved=p;return boxRead(moved);}
export function RunWhile(r:Resource,trace:Box<int64>,count:int64):int64{
 const start=r.tag;const limit=start+count;let total=0;
 while(Guard(r,trace,limit)){
  const i=r.tag-start;let local=FreshLocal(i);
  {const view=i%2==0?boxRef(r.owner):boxRef(local.owner);total+=ReadView(view);}
  r.owner=box(boxRead(r.owner)+2);boxWrite(r.second,boxRead(r.second)+1);r.tag++;
  if(i==1){continue;}
  const moved={...local};total+=moved.tag;if(i==3){break;}
 }
 return total;
}
function FreshLocal(n:int64):Resource{const lookup:Map<string,int64>=new Map<string,int64>();return {owner:box(n),second:box(n+1),gate:box(n>=0),tag:n+2,label:"local\0",data:[n,n],meta:{ok:true,text:"local\0"},items:[n],lookup:lookup};}
export function RunFor(r:Resource,count:int64):int64{
 let total=0;for(let i:int64=0;i<count;i++){
  const local=box(i+3);{const view=boxRef(local);total+=ReadView(view);}
  if(i==1){continue;}total+=ConsumeBox(local);boxWrite(r.second,boxRead(r.second)+i);if(i==3){break;}
 }return total;
}
export function RunDo(r:Resource,count:int64):int64{
 let i:int64=0;let total=0;do{
  const q=box(i);{const view=boxRef(q);total+=ReadView(view);}
  r.tag++;i++;if(i==2){continue;}boxWrite(r.second,boxRead(r.second)+1);
 }while(i<count);return total;
}
export function Nested(r:Resource):int64{
 let total=0;for(let i:int64=0;i<3;i++){
  let local=FreshLocal(i);let j=0;while(j<2){const view=boxRef(local.owner);total+=ReadView(view);j++;}
  local.owner=box(i+10);const moved={...local};total+=boxRead(moved.owner);
 }return total+boxRead(r.owner);
}
export function Early(r:Resource,seed:int64):int64{
 let i=0;while(i<3){let local=FreshLocal(i);{const view=boxRef(local.owner);if(seed%2==0&&i==1){return ReadView(view);}}i++;}return r.tag;
}
export function ProduceLoop(seed:int64):Box<int64>{let i=0;while(i<3){const local=box(seed+i);if(i==1){return local;}i++;}return box(0);}
export function ObserveLoop(view:Ref<int64>,count:int64):int64{let total=0;for(let i=0;i<count;i++){total+=ReadView(view);}return total;}
`

const borrowLoopMain = `
import {Fresh} from "./resources.kirsrc";
import {RunWhile,RunFor,RunDo,Nested,Early,ObserveLoop,ProduceLoop} from "./loops.kirsrc";
function EvaluateLoop(seed:int64):string{
 const n=seed%1000;const remainder=seed%6;const count=remainder<0?-remainder:remainder;
 let r=Fresh(n);let trace:Box<int64>=box(0);const whileSum=RunWhile(r,trace,count);
 const traceCount=boxRead(trace);const whileOwner=boxRead(r.owner);const whileSecond=boxRead(r.second);const whileTag=r.tag;
 const forSum=RunFor(r,count);const forSecond=boxRead(r.second);const doSum=RunDo(r,count);const doTag=r.tag;const doSecond=boxRead(r.second);
 const nested=Nested(r);const early=Early(r,seed);let observed=0;let emptyObserved=0;
 {const outer=boxRef(r.owner);const empty:Ref<int64>=null;const selected=seed%2==0?outer:empty;observed=ObserveLoop(selected,count);emptyObserved=ObserveLoop(empty,count);}
 r.owner=box(n+90);const moved={...r};
 const callback=(v:int64):int64=>{let local=Fresh(v);let i=0;let total=0;while(i<2){{const view=boxRef(local.owner);total+=refRead(view).value;}local=Fresh(v+i+1);i++;}return total;};const callbacks:[2]int64=[n,-n].map(callback);
 const produced=ProduceLoop(n);const values:[21]int64=[whileSum,traceCount,whileOwner,whileSecond,whileTag,forSum,forSecond,doSum,doTag,doSecond,nested,early,observed,boxRead(moved.owner),moved.tag,callbacks[0],callbacks[1],moved.data[0],boxRead(moved.second),emptyObserved,boxRead(produced)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+moved.label+"|"+moved.meta.text+"|"+moved.items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func borrowLoopFiles() map[string]string {
	var source strings.Builder
	source.WriteString(borrowLoopMain)
	for _, f := range collectionFixtures()[:9] {
		value := f.name + "(seed)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			value = "seed>=0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function TypedLoop%s(seed:int64):[4]int64{
 let r={owner:box(%s)};let i=0;let payload:%s=%s;
 while(i<3){{const view=boxRef(r.owner);payload=refRead(view).value;}r.owner=box(%s);i++;}
 return [%s,i,refHas(boxRef(r.owner))?1:0,refEqual(boxRef(r.owner),boxRef(r.owner))?1:0];
}`, f.name, value, f.name, value, value, asInteger("payload"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "loops.kirsrc": borrowLoopHelpers}
}
