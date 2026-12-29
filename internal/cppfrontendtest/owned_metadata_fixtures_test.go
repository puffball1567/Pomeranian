package cppfrontendtest

import (
	"fmt"
	"strings"
)

const ownedMetadataHelpers = `
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
export function Update(r:Resource,delta:int64):int64{
 r.tag+=delta;r.label+="|"+formatInteger(delta);r.data[0]+=delta;
 r.meta.ok=!r.meta.ok;r.meta.text+="|"+formatInteger(r.tag);
 r.items=append(r.items,r.tag);r.lookup=mapSet(r.lookup,"key\0",r.tag);return r.tag;
}
export function Forward(r:Resource,delta:int64):int64{return Update(r,delta);}
export function Recursive(r:Resource,depth:int64,delta:int64):int64{if(depth<=0){return Forward(r,delta);}return Recursive(r,depth-1,delta);}
export function TakeAfter(r:Resource):Resource{r.tag+=100;return r;}
export function Index(trace:Box<int64>,n:int64):int64{boxWrite(trace,boxRead(trace)*11+n);return n%2;}
export function Value(trace:Box<int64>,n:int64):int64{boxWrite(trace,boxRead(trace)*11+n);return n;}`

const ownedMetadataMain = `
import {Fresh,Read} from "./resources.kirsrc";
import {Forward,Recursive,TakeAfter,Index,Value} from "./updates.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);let s=Fresh(n+10);
 const beforeTag=r.tag;const oldLabel=r.label;const oldData=r.data;const oldItems=r.items;const oldMap=r.lookup;const oldMeta=r.meta;
 const first=Forward(r,3);const second=Recursive(r,2,4);
 const chosen=flag?Forward(r,5):Forward(s,6);
 const predicate=flag&&Forward(r,7)>0;const fallback=flag||Forward(s,8)>0;
 let trace:Box<int64>=box(0);r.data[Index(trace,1)]=Value(trace,2);r.data[Index(trace,3)]+=Value(trace,4);r.data[Index(trace,5)]^=Value(trace,6);
 boxWrite(r.owner,boxRead(r.owner)+r.tag);r.tag+=boxRead(r.owner);
 r.label=flag?oldLabel:s.label;
 const moved={...r};const taken=TakeAfter(s);
 const callback=(v:int64):int64=>{let local=Fresh(v);local.tag++;local.meta.text+="!";return local.tag;};const callbacks:[2]int64=[n,-n].map(callback);
 const values:[24]int64=[beforeTag,first,second,chosen,predicate?1:0,fallback?1:0,oldData[0],oldData[1],moved.tag,Read(moved.owner),Read(moved.second),moved.data[0],moved.data[1],len(oldItems),len(moved.items),mapGet(oldMap,"key\0").value,mapGet(moved.lookup,"key\0").value,taken.tag,boxRead(trace),callbacks[0],callbacks[1],oldMeta.ok?1:0,moved.meta.ok?1:0,Read(taken.owner)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+oldLabel+"|"+moved.label+"|"+oldMeta.text+"|"+moved.meta.text+"|"+taken.label+"|"+moved.items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func ownedMetadataFiles() map[string]string {
	var source strings.Builder
	source.WriteString(ownedMetadataMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(seed+1)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function Typed%s(seed:int64):[4]int64{
 let r={owner:box(%s),tag:seed,row:[%s,%s]};r.tag+=1;r.row[0]=%s;r.row[1]=boxRead(r.owner);
 const moved={...r};return [%s,%s,%s,moved.tag];
}`, f.name, left, left, right, right, asInteger("boxRead(moved.owner)"), asInteger("moved.row[0]"), asInteger("moved.row[1]"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "updates.kirsrc": ownedMetadataHelpers}
}
