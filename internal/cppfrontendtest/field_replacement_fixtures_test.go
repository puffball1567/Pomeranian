package cppfrontendtest

import (
	"fmt"
	"strings"
)

const fieldReplacementHelpers = `
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
export function Install(r:Resource,p:Box<int64>):int64{r.owner=p;return boxRead(r.owner);}
export function Forward(r:Resource,p:Box<int64>):int64{return Install(r,p);}
export function ClonePlus(p:Box<int64>,n:int64):Box<int64>{return box(boxRead(p)+n);}
export function Choose(r:Resource,a:Box<int64>,b:Box<int64>,flag:boolean):int64{r.second=flag?a:b;return boxRead(r.second);}
export function Recursive(r:Resource,depth:int64,n:int64):int64{if(depth<=0){r.owner=box(n);return boxRead(r.owner);}return Recursive(r,depth-1,n);}
export function Rebuild(r:Resource,n:int64):Resource{r.owner=box(n);r.tag+=10;return r;}
export function Make(trace:Box<int64>,tag:int64,n:int64):Box<int64>{boxWrite(trace,boxRead(trace)*11+tag);return box(n);}`

const fieldReplacementMain = `
import {Fresh,Read} from "./resources.kirsrc";
import {Forward,ClonePlus,Choose,Recursive,Rebuild,Make} from "./replacement.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);let s=Fresh(n+10);
 const label=r.label;const data=r.data;const items=r.items;const lookup=r.lookup;const meta=r.meta;
 const first=Read(r.owner);r.owner=box(n+20);const fresh=Read(r.owner);
 const incoming=box(n+30);const forwarded=Forward(r,incoming);
 r.owner=ClonePlus(r.owner,3);const cloned=Read(r.owner);
 const left=box(n+40);const right=box(n+50);const chosen=Choose(r,left,right,flag);
 r.gate=box(!boxRead(r.gate));const gate=boxRead(r.gate)?1:0;
 const recursive=Recursive(s,2,n+60);
 let trace:Box<int64>=box(0);r.owner=flag?Make(trace,1,n+70):Make(trace,2,n+80);const selected=Read(r.owner);
 const rebuilt=Rebuild(r,n+90);s.owner=ClonePlus(s.owner,4);
 const callback=(v:int64):int64=>{let local=Fresh(v);const p=box(v+1);local.owner=p;return Read(local.owner);};const callbacks:[2]int64=[n,-n].map(callback);
 const values:[24]int64=[first,fresh,forwarded,cloned,chosen,gate,recursive,selected,Read(rebuilt.owner),Read(rebuilt.second),rebuilt.tag,Read(s.owner),Read(s.second),s.tag,boxRead(trace),callbacks[0],callbacks[1],data[0],data[1],mapGet(lookup,"key\0").value,mapGet(rebuilt.lookup,"key\0").value,len(items),meta.ok?1:0,rebuilt.meta.ok?1:0];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+label+"|"+rebuilt.label+"|"+s.meta.text+"|"+meta.text+"|"+items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func fieldReplacementFiles() map[string]string {
	var source strings.Builder
	source.WriteString(fieldReplacementMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(seed+1)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function Typed%s(seed:int64):[4]int64{
 let r={owner:box(%s),tag:seed};r.owner=box(%s);const first=boxRead(r.owner);
 const p=box(%s);r.owner=p;const second=boxRead(r.owner);
 const a=box(%s);const b=box(%s);r.owner=seed%%2==0?a:b;r.tag+=1;
 return [%s,%s,%s,r.tag];
}`, f.name, left, right, left, right, left, asInteger("first"), asInteger("second"), asInteger("boxRead(r.owner)"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "replacement.kirsrc": fieldReplacementHelpers}
}
