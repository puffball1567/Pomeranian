package cppfrontendtest

import (
	"fmt"
	"strings"
)

const borrowSwitchHelpers = fieldRefHelpers + `
export function Mark(r:Resource,trace:Box<int64>,tag:int64,value:int64):int64{boxWrite(trace,boxRead(trace)*11+tag);return value+boxRead(r.owner);}
export function ConsumeBox(p:Box<int64>):int64{const moved=p;return boxRead(moved);}
export function ConsumeRecord(r:Resource):int64{const moved=r;return boxRead(moved.owner)+moved.tag;}
export function Repeated(view:Ref<int64>):int64{let total=0;for(let i=0;i<2;i++){total+=ReadView(view);}return total;}
function TextMark(r:Resource,trace:Box<int64>,tag:int64,text:string):string{boxWrite(trace,boxRead(trace)*11+tag);return text+formatInteger(boxRead(r.owner));}
export function TextSwitch(r:Resource,trace:Box<int64>,seed:int64):int64{
 const selector=seed%3;const text=selector==0?"key\0":selector==1?"other\0":"missing\0";
 switch(TextMark(r,trace,1,text)){
  case TextMark(r,trace,2,"key\0"):{const view=boxRef(r.owner);return ReadView(view);}
  default:{const local=box(boxRead(r.owner)+40);return ConsumeBox(local);}
  case TextMark(r,trace,3,"other\0"):{const local=box(boxRead(r.owner)+30);return ConsumeBox(local);}
 }
}
export function LoopSwitch(r:Resource):int64{
 let total=0;for(let i:int64=0;i<4;i++){
  switch(i){
   case 0:{const local=box(boxRead(r.owner)+i);const view=boxRef(local);total+=ReadView(view);}
   case 1:{r.tag++;if(i==1){continue;}}break;
   case 2:{const local={owner:box(i)};{const view=boxRef(local.owner);total+=ReadView(view);}boxWrite(r.second,boxRead(r.second)+1);}break;
   default:{const local=box(i);total+=ConsumeBox(local);}
  }
  total+=10;
 }return total;
}
export function ProduceSwitch(seed:int64):Box<int64>{
 switch(seed%3){
  case 0:{const local=box(seed+1);return local;}
  case 1:{const local={owner:box(seed)};return box(boxRead(local.owner)+2);}
  default:{const local=box(seed+3);return local;}
 }
}
`

const borrowSwitchMain = `
import {Fresh} from "./resources.kirsrc";
import {Mark,ConsumeBox,ConsumeRecord,Repeated,TextSwitch,LoopSwitch,ProduceSwitch,ReadView,Observe} from "./cases.kirsrc";
function EvaluateSwitch(seed:int64):string{
 const n=seed%1000;const rem=seed%5;const key=rem<0?-rem:rem;const flag=seed%2==0;let r=Fresh(n);let trace:Box<int64>=box(0);let total=0;
 switch(Mark(r,trace,1,key)){
  case Mark(r,trace,2,0):{let local=Fresh(n+3);{const view=flag?boxRef(r.owner):boxRef(local.owner);total+=ReadView(view);}r.owner=box(n+10);total+=ConsumeRecord(local);}
  case Mark(r,trace,3,1):{const local=box(n+4);{const view=boxRef(local);total+=ReadView(view);}total+=ConsumeBox(local);r.tag++;}break;
  default:{const local=box(n+5);{const view=boxRef(local);total+=ReadView(view);}r.owner=box(n+20);}
  case Mark(r,trace,4,2):{
   switch(flag){case true:{const view=boxRef(r.second);total+=ReadView(view);}break;default:{boxWrite(r.second,boxRead(r.second)+2);total+=boxRead(r.second);}}
   r.tag+=2;
  }break;
  case Mark(r,trace,5,3):{const view=boxRef(r.owner);total+=Repeated(view);}break;
 }
 const dispatchTrace=boxRead(trace);const afterOwner=boxRead(r.owner);const afterSecond=boxRead(r.second);const afterTag=r.tag;
 let observed=0;{const outer=boxRef(r.owner);switch(flag){case true:observed=ReadView(outer);break;default:observed=ReadView(boxRef(r.second));}}
 let textTrace:Box<int64>=box(0);const textResult=TextSwitch(r,textTrace,seed);const textCount=boxRead(textTrace);
 const loopSum=LoopSwitch(r);const loopTag=r.tag;const loopSecond=boxRead(r.second);const late=Observe(r);
 let noMatch=0;switch(int64(99)){case boxRead(r.owner):{const local=box(7);noMatch=boxRead(local);}break;}
 const produced=ProduceSwitch(n);
 const callback=(v:int64):int64=>{let own=box(v);let snapshot=0;switch(v%2){case 0:{const view=boxRef(own);snapshot=refRead(view).value;}break;default:{const local=box(v+1);snapshot=ConsumeBox(local);}}own=box(v+2);return snapshot+boxRead(own);};const callbacks:[2]int64=[n,-n].map(callback);
 let missing=-1;let nullSame=0;const empty:Ref<int64>=null;switch(false){case refHas(empty):{missing=ReadView(empty);nullSame=refEqual(empty,null)?1:0;}break;default:missing=-3;}
 r.owner=box(n+90);const moved={...r};
 const values:[22]int64=[total,dispatchTrace,afterOwner,afterSecond,afterTag,observed,textResult,textCount,loopSum,loopTag,loopSecond,late,noMatch,boxRead(produced),callbacks[0],callbacks[1],missing,boxRead(moved.owner),moved.tag,moved.data[0],mapGet(moved.lookup,"key\0").value,nullSame];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+moved.label+"|"+moved.meta.text+"|"+moved.items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func borrowSwitchFiles() map[string]string {
	var source strings.Builder
	source.WriteString(borrowSwitchMain)
	for _, f := range collectionFixtures()[:9] {
		value := f.name + "(seed)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			value = "seed>=0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function TypedSwitch%s(seed:int64):[5]int64{
 let r={owner:box(%s)};let payload:%s=%s;let visits=0;const empty:Ref<%s>=null;
 switch(seed%%3){
  case 0:{const view=boxRef(r.owner);payload=refRead(view).value;visits++;}
  case 1:{r.owner=box(%s);visits++;}break;
  default:{const local=box(%s);const view=boxRef(local);payload=refRead(view).value;visits++;}
 }
 return [%s,visits,refHas(boxRef(r.owner))?1:0,refEqual(boxRef(r.owner),boxRef(r.owner))?1:0,%s];
}`, f.name, value, f.name, value, f.name, value, value, asInteger("payload"), asInteger("refRead(empty).value"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "cases.kirsrc": borrowSwitchHelpers}
}
