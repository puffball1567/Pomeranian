package cppfrontendtest

import (
	"fmt"
	"strings"
)

const temporaryFieldHelpers = `
import cpp {Step} from "argument_trace";import cpp {Create} from "counter";
type R={owner:Box<int64>,second:Box<int64>,tag:int64,label:string};type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
export function Fresh(tag:int64,n:int64):R{Step(tag,0);return {owner:box(n),second:box(n+1),tag:n+2,label:"record payload beyond inline capacity\0"+formatInteger(n)};}
export function Pass(r:R):R{return r;}
export function Borrow(p:Box<int64>,tag:int64,n:int64):int64{Step(tag,0);return boxRead(p)+n;}
export function Mutate(p:Box<int64>,tag:int64,n:int64):int64{Step(tag,0);boxWrite(p,boxRead(p)+n);return boxRead(p);}
export function Pair(p:Box<int64>,q:Box<int64>,tag:int64,n:int64):int64{Step(tag,0);boxWrite(p,boxRead(p)+n);return boxRead(p)+boxRead(q);}
export function Generic<T>(p:Box<int64>,value:T,tag:int64):T{Step(tag,0);boxRead(p);return value;}
export function Pool(p:Box<int64>,tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(boxRead(p)+n);}
export function Native(p:Box<int64>,tag:int64,n:int64):Counter{Step(tag,0);return Create(boxRead(p)+n);}
export function MakeBox(p:Box<int64>,tag:int64,n:int64):Box<int64>{Step(tag,0);return box(boxRead(p)+n);}
export function Probe(tag:int64,n:int64):int64{Step(tag,0);const x=boxReadChecked(tryBox(n));return x.value+(x.ok?100:0);}
`
const temporaryFieldMain = `
import cpp {Reset,Step,Count,At} from "argument_trace";import cpp {Read} from "counter";
import {Fresh,Pass,Borrow,Mutate,Pair,Generic,Pool,Native,MakeBox,Probe} from "./fields.kirsrc";
function EvaluateTemporaryFields(seed:int64):string{
 Reset();const n=seed%1000;const flag=n%2==0;
 const a=Borrow(Fresh(1,n).owner,2,Step(3,3));const b=Mutate(Fresh(4,n+1).second,5,Step(6,5));
 const c=Borrow({...Fresh(7,n+2),tag:n+3}.owner,8,Step(9,7));
 const d=Pair(Fresh(10,n+3).owner,Fresh(11,n+4).second,12,Step(13,11));
 const e=Borrow(Pass(Fresh(14,n+5)).owner,15,Step(16,13));
 let selected=0;{const left=Fresh(17,n+6);const right=Fresh(18,n+7);selected=Mutate((flag?left:right).second,19,Step(20,17));}
 const hint=Generic<{code:int64,text:string}>(Fresh(22,n+8).owner,{code:Step(23,19),text:"hint\0"+formatInteger(n)},24);
 const callback=(v:int64):int64=>Mutate(Fresh(25,v).owner,26,Step(27,23));const cb=callback(-n);
 const pooled=boxReadChecked(Pool(Fresh(28,n+9).second,29,Step(30,29)));
 const native=Read(Native(Fresh(31,n+10).owner,32,Step(33,31)));
 const kept=MakeBox(Fresh(34,n+11).second,35,Step(36,37));
 const nested=Borrow(Fresh(37,n+12).owner,38,Borrow(Fresh(39,n+13).second,40,Step(41,41)));
 const during=Borrow(Fresh(42,n+14).owner,43,boxReadChecked(Pool(Fresh(44,n+15).owner,45,Step(46,43))).value+Probe(47,47));
 let loop=0;for(let j=0;j<3;j++){loop+=Borrow(Fresh(48,n+j).owner,50,Step(49,1));}
 const values:Array<int64>=[a,b,c,d,e,selected,hint.code,cb,pooled.ok?1:0,pooled.value,native,boxRead(kept),nested,during,loop,Count()];
 let trace="";for(let j=0;j<Count();j++){trace+=formatInteger(At(j))+",";}
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+hint.text+"|"+trace+"|field temporaries\0";
}function result():int64{return 0;}`

func temporaryFieldFiles() map[string]string {
	var source strings.Builder
	source.WriteString(temporaryFieldMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
type FieldRecord%s={value:Box<%s>,other:Box<%s>,tag:int64};
function Fresh%s(v:%s):FieldRecord%s{return {value:box(v),other:box(v),tag:1};}
function View%s(p:Box<%s>,n:int64):int64{return %s+n;}
function Set%s(p:Box<%s>,v:%s,n:int64):int64{boxWrite(p,v);return %s+n;}
function TypedTemporaryField%s(seed:int64):[5]int64{
 Reset();const flag=seed%%2==0;
 const a=View%s(Fresh%s(%s).value,Step(1,3));const b=Set%s(Fresh%s(%s).other,%s,Step(2,5));
 let selected:int64=0;{const r=Fresh%s(%s);const s=Fresh%s(%s);selected=View%s((flag?r:s).value,Step(3,7));}
 const d=View%s({value:box(%s),other:box(%s),tag:seed}.other,Step(4,11));return [a,b,selected,d,Count()];
}`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, asInt("boxRead(p)"), f.name, f.name, f.name, asInt("boxRead(p)"), f.name, f.name, f.name, left, f.name, f.name, left, right, f.name, left, f.name, right, f.name, f.name, left, right)
	}
	return map[string]string{"main.kirsrc": source.String(), "fields.kirsrc": temporaryFieldHelpers}
}
