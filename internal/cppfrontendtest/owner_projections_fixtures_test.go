package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const ownerProjectionHelpers = `
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
export function Fresh(n:int64):Resource{
 let lookup=new Map<string,int64>();lookup=mapSet(lookup,"key\0",n+7);
 return {owner:box(n),second:box(n+1),gate:box(n%2==0),tag:n+2,label:"0123456789abcdef0123456789abcdef0123456789abcdef\0"+formatInteger(n),data:[n+3,n+4],meta:{ok:n>0,text:"meta\0"+formatInteger(n)},items:[n+5,n+6],lookup:lookup};
}
export function Make(trace:Box<int64>,tag:int64,n:int64):Resource{boxWrite(trace,boxRead(trace)*11+tag);return Fresh(n);}
export function Read(p:Box<int64>):int64{return boxRead(p);}
export function ReadPair(a:Box<int64>,b:Box<int64>):int64{return boxRead(a)+boxRead(b);}
export function Clone(p:Box<int64>):Box<int64>{return box(boxRead(p));}
export function ByField(r:Resource,flag:boolean):int64{return flag?Read(r.owner):boxRead(r.second);}`

const ownerProjectionMain = `
import {Fresh,Make,Read,ReadPair,Clone,ByField} from "./resources.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let trace:Box<int64>=box(0);
 const r=Make(trace,1,n);const s=Make(trace,2,n+10);
 const first=flag?boxRead(r.owner):Read(r.second);
 const guarded=boxRead(r.gate)?r.tag:r.data[1];
 const temporary=flag?Read(Make(trace,3,n+20).owner):boxRead(Make(trace,4,n+30).second);
 let text=flag?r.label:s.label;let meta=flag?r.meta:s.meta;
 let data=flag?r.data:s.data;const prior=flag?r.data[0]:s.data[0];data[0]+=100;
 let items=flag?r.items:s.items;items=append(items,100);const originalItems=flag?len(r.items):len(s.items);
 let lookup=flag?r.lookup:s.lookup;lookup=mapSet(lookup,"key\0",999);
 const originalMap=flag?mapGet(r.lookup,"key\0").value:mapGet(s.lookup,"key\0").value;
 const clone=flag?Clone(r.owner):Clone(s.second);const cloned=boxRead(clone);
 const indirect=ByField(r,flag);const paired=flag?ReadPair(r.owner,r.second):ReadPair(s.owner,s.second);
 const selectedTag=flag?(n>0?r:s).tag:s.tag;
 const after=flag?Make(trace,5,n+40).label:Make(trace,6,n+50).meta.text;
 const read=(v:int64):int64=>v<0?boxRead(Fresh(-v).owner):Read(Fresh(v).second);
 const callbacks:[2]int64=[n,-n].map(read);
 text+="!";meta.text+="!";
 const values:[18]int64=[first,guarded,temporary,cloned,indirect,paired,originalMap,prior,data[0],data[1],len(items),selectedTag,callbacks[0],callbacks[1],boxRead(trace),mapGet(lookup,"key\0").value,meta.ok?1:0,originalItems];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+text+"|"+meta.text+"|"+after+"|"+items.map((v:int64):string=>formatInteger(v)).join(",");
}
function result():int64{return 0;}`

func ownerProjectionFiles() map[string]string {
	var source strings.Builder
	source.WriteString(ownerProjectionMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(seed+1)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function Read%s(p:Box<%s>):%s{return boxRead(p);}
function Clone%s(p:Box<%s>):Box<%s>{return box(boxRead(p));}
function Typed%s(seed:int64):[4]int64{
 const flag=seed%%2==0;const r:{owner:Box<%s>,tag:int64}={owner:box(%s),tag:seed};
 const first=flag?boxRead(r.owner):Read%s(r.owner);
 const copy=flag?Clone%s(r.owner):box(%s);
 const tag=flag?r.tag:seed+1;
 return [%s,%s,tag,%s];
}`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, left, f.name, f.name, right, asInteger("first"), asInteger("boxRead(copy)"), asInteger("boxRead(r.owner)"))
	}
	return map[string]string{"resources.kirsrc": ownerProjectionHelpers, "main.kirsrc": source.String()}
}

type projectionReferenceResource struct {
	owner, second, tag int64
	gate               bool
	label, metaText    string
	metaOK             bool
	data               [2]int64
	items              []int64
	lookup             map[string]int64
}

func projectionReferenceFresh(n int64) projectionReferenceResource {
	return projectionReferenceResource{n, n + 1, n + 2, n%2 == 0, strings.Repeat("0123456789abcdef", 3) + "\x00" + strconv.FormatInt(n, 10), "meta\x00" + strconv.FormatInt(n, 10), n > 0, [2]int64{n + 3, n + 4}, []int64{n + 5, n + 6}, map[string]int64{"key\x00": n + 7}}
}

func handwrittenOwnerProjections(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	trace := int64(0)
	makeValue := func(tag, n int64) projectionReferenceResource {
		trace = trace*11 + tag
		return projectionReferenceFresh(n)
	}
	r, s := makeValue(1, n), makeValue(2, n+10)
	first, guarded := r.second, r.data[1]
	if flag {
		first = r.owner
	}
	if r.gate {
		guarded = r.tag
	}
	var temporary int64
	if flag {
		temporary = makeValue(3, n+20).owner
	} else {
		temporary = makeValue(4, n+30).second
	}
	snapshot := s
	if flag {
		snapshot = r
	}
	data := snapshot.data
	prior := data[0]
	data[0] += 100
	items := append([]int64(nil), snapshot.items...)
	items = append(items, 100)
	lookup := make(map[string]int64, len(snapshot.lookup))
	for k, v := range snapshot.lookup {
		lookup[k] = v
	}
	lookup["key\x00"] = 999
	cloned, paired := s.second, s.owner+s.second
	if flag {
		cloned, paired = r.owner, r.owner+r.second
	}
	selectedTag := s.tag
	if flag && n > 0 {
		selectedTag = r.tag
	}
	var after string
	if flag {
		after = makeValue(5, n+40).label
	} else {
		after = makeValue(6, n+50).metaText
	}
	read := func(v int64) int64 {
		if v < 0 {
			return projectionReferenceFresh(-v).owner
		}
		return projectionReferenceFresh(v).second
	}
	metaOK := int64(0)
	if snapshot.metaOK {
		metaOK = 1
	}
	values := []int64{first, guarded, temporary, cloned, first, paired, snapshot.lookup["key\x00"], prior, data[0], data[1], int64(len(items)), selectedTag, read(n), read(-n), trace, lookup["key\x00"], metaOK, int64(len(snapshot.items))}
	format := func(values []int64, separator string) string {
		text := make([]string, len(values))
		for i, v := range values {
			text[i] = strconv.FormatInt(v, 10)
		}
		return strings.Join(text, separator)
	}
	return format(values, "|") + "|" + snapshot.label + "!|" + snapshot.metaText + "!|" + after + "|" + format(items, ",")
}
