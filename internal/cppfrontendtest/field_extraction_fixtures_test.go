package cppfrontendtest

import (
	"fmt"
	"strings"
)

const fieldExtractionHelpers = temporaryFieldHelpers + `
export function Pick(tag:int64,n:int64):Box<int64>{return Fresh(tag,n).owner;}
export function Take(p:Box<int64>,tag:int64,n:int64):int64{const q=p;Step(tag,0);return boxRead(q)+n;}
export function TakeBox(p:Box<int64>,tag:int64):Box<int64>{const q=p;Step(tag,0);return q;}
export function TakePool(p:Box<int64>,tag:int64,n:int64):BoundedBox<int64>{const q=p;Step(tag,0);return tryBox(boxRead(q)+n);}
export function TakeNative(p:Box<int64>,tag:int64,n:int64):Counter{const q=p;Step(tag,0);return Create(boxRead(q)+n);}
export function Pack(p:Box<int64>,tag:int64,n:int64):R{Step(tag,0);return {owner:p,second:box(n+1),tag:n+2,label:"packed\0"+formatInteger(n)};}
`
const fieldExtractionMain = `
function EvaluateFieldExtraction(seed:int64):string{
 Reset();const n=seed%1000;const flag=n%2==0;
 let p=Fresh(1,n).owner;const a=Borrow(p,2,Step(3,3));p=Fresh(4,n+1).second;const b=Take(p,5,Step(6,5));
 const direct=Take(Fresh(7,n+2).owner,8,Step(9,7));const returned=Pick(10,n+3);const forwarded=TakeBox(Fresh(11,n+4).second,12);
 let record=Pack(Fresh(13,n+5).owner,14,n+6);const repacked=Borrow(record.owner,15,Step(16,11));record.owner=Fresh(17,n+7).second;const replaced=boxRead(record.owner);
 const selected=flag?Fresh(18,n+8).owner:Fresh(19,n+9).second;
 let selectedValue=0;{const left=Fresh(20,n+10);const right=Fresh(21,n+11);const q=(flag?left:right).second;selectedValue=Take(q,22,Step(23,13));}
 const pairChoice=Take((flag?Fresh(24,n+12):Fresh(25,n+13)).owner,26,Step(27,17));
 const gate=flag?boxRead(Fresh(28,n+14).owner):boxRead(Fresh(29,n+15).second);
 const pool=boxReadChecked(TakePool(Fresh(30,n+16).owner,31,Step(32,19)));
 const native=Read(TakeNative(Fresh(33,n+17).second,34,Step(35,23)));
 const callback=(v:int64):int64=>{const value=Pick(36,v);return Take(value,37,Step(38,29));};const cb=callback(-n);
 const packed=boxRead({owner:Fresh(39,n+18).owner,other:box(0)}.owner);
 let loop=0;for(let j=0;j<3;j++){const value=Fresh(40,n+j).second;loop+=Take(value,41,Step(42,1));}
 const mutable=Mutate(Fresh(43,n+19).owner,44,Step(45,31));
 const values:Array<int64>=[a,b,direct,boxRead(returned),boxRead(forwarded),repacked,replaced,boxRead(selected),selectedValue,pairChoice,gate,pool.ok?1:0,pool.value,native,cb,packed,loop,mutable,Count()];
 let trace="";for(let j=0;j<Count();j++){trace+=formatInteger(At(j))+",";}
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+trace+"|extraction\0"+formatInteger(n);
}`

func fieldExtractionFiles() map[string]string {
	files := temporaryFieldFiles()
	source := strings.Replace(files["main.kirsrc"], "MakeBox,Probe}", "MakeBox,Probe,Pick,Take,TakeBox,TakePool,TakeNative,Pack}", 1)
	if source == files["main.kirsrc"] {
		panic("missing field helper import list")
	}
	var text strings.Builder
	text.WriteString(source)
	text.WriteString(fieldExtractionMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&text, `
function TakeField%s(p:Box<%s>,n:int64):int64{const q=p;return %s+n;}
function TypedFieldExtraction%s(seed:int64):[7]int64{
 Reset();const flag=seed%%2==0;let p=Fresh%s(%s).value;
 const selected=flag?Fresh%s(%s).value:Fresh%s(%s).other;
 const first=View%s(p,Step(1,3));const a=TakeField%s(p,Step(2,5));const b=TakeField%s(Fresh%s(%s).other,Step(3,7));
 let chosen:int64=0;{const r=Fresh%s(%s);const s=Fresh%s(%s);const q=(flag?r:s).value;chosen=TakeField%s(q,Step(4,11));}
 const record:FieldRecord%s={value:Fresh%s(%s).other,other:box(%s),tag:seed};
 return [first,a,b,%s,chosen,View%s(record.value,Step(5,13)),Count()];
}`, f.name, f.name, asInt("boxRead(q)"), f.name, f.name, left, f.name, left, f.name, right, f.name, f.name, f.name, f.name, right, f.name, left, f.name, right, f.name, f.name, f.name, left, right, asInt("boxRead(selected)"), f.name)
	}
	files["main.kirsrc"], files["fields.kirsrc"] = text.String(), fieldExtractionHelpers
	return files
}
