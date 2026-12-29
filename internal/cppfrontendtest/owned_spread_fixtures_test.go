package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const ownedSpreadMain = `
import {Fresh,Make,Read} from "./resources.kirsrc";
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
function Patch(r:Resource,n:int64):Resource{return {...r,tag:n,label:"patch\0"+formatInteger(n)};}
function Choose(flag:boolean,r:Resource,s:Resource):Resource{return flag?{...r,tag:int64(300)}:{...s,tag:int64(400)};}
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;
 const a=Fresh(n);const first={saved:a.tag,...a,tag:n+100};
 const saved=first.saved;const copied={...first};
 const b=Fresh(n+10);const c=Fresh(n+20);
 const merged={...b,...c,owner:box(n+30)};
 const patched=Patch(Fresh(n+40),n+200);
 const retired={...patched,owner:n+60,second:n+61,gate:true};
 let lookup=retired.lookup;lookup=mapSet(lookup,"key\0",999);
 const r=Fresh(n+70);const s=Fresh(n+80);const chosen=Choose(flag,r,s);
 const same=Fresh(n+90);const selected=flag?{...same,tag:n+500}:{...same,tag:n+600};
 let trace:Box<int64>=box(0);
 const lazy=flag?{...Make(trace,1,n+100),tag:n+700}:{...Make(trace,2,n+110),tag:n+800};
 const changed={...Fresh(n+120),owner:box(uint8(n))};
 const dropped={...Fresh(n+130),owner:"released",second:n,gate:flag};
 const copies=[dropped,dropped];let edit=copies[0];edit.owner+="!";edit.data[0]=777;
 const values:[20]int64=[saved,Read(copied.owner),copied.tag,Read(merged.owner),Read(merged.second),merged.tag,retired.owner,retired.second,mapGet(retired.lookup,"key\0").value,mapGet(lookup,"key\0").value,Read(chosen.owner),chosen.tag,Read(selected.owner),selected.tag,Read(lazy.owner),lazy.tag,boxRead(trace),int64(boxRead(changed.owner)),dropped.data[0],edit.data[0]];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+copied.label+"|"+merged.meta.text+"|"+retired.label+"|"+lazy.label+"|"+dropped.owner+"|"+edit.owner+"|"+copied.items.map((v:int64):string=>formatInteger(v)).join(",");
}
function result():int64{return 0;}`

func ownedSpreadFiles() map[string]string {
	var source strings.Builder
	source.WriteString(ownedSpreadMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(seed+1)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function Typed%s(seed:int64):[4]int64{
 const r={owner:box(%s),tag:seed};const s={owner:box(%s),tag:seed+1};
 const merged={...r,...s};const first=boxRead(merged.owner);
 const replaced={...merged,owner:box(%s)};const second=boxRead(replaced.owner);
 const cleared={...replaced,owner:int64(42)};
 return [%s,%s,cleared.owner,cleared.tag];
}`, f.name, left, right, left, asInteger("first"), asInteger("second"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers}
}

// Ordinary Go structs, slices and maps provide an independent value oracle.
func handwrittenOwnedSpread(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	copied := projectionReferenceFresh(n)
	saved := copied.tag
	copied.tag = n + 100
	merged := projectionReferenceFresh(n + 20)
	merged.owner = n + 30
	retired := projectionReferenceFresh(n + 40)
	retired.owner = n + 60
	retired.second = n + 61
	retired.gate = true
	retired.tag = n + 200
	retired.label = "patch\x00" + strconv.FormatInt(n+200, 10)
	lookup := make(map[string]int64, len(retired.lookup))
	for k, v := range retired.lookup {
		lookup[k] = v
	}
	lookup["key\x00"] = 999
	chosen := projectionReferenceFresh(n + 80)
	chosen.tag = 400
	selected := projectionReferenceFresh(n + 90)
	selected.tag = n + 600
	lazy := projectionReferenceFresh(n + 110)
	lazy.tag = n + 800
	trace := int64(2)
	if flag {
		chosen = projectionReferenceFresh(n + 70)
		chosen.tag = 300
		selected.tag = n + 500
		lazy = projectionReferenceFresh(n + 100)
		lazy.tag = n + 700
		trace = 1
	}
	values := []int64{saved, copied.owner, copied.tag, merged.owner, merged.second, merged.tag, retired.owner, retired.second, retired.lookup["key\x00"], lookup["key\x00"], chosen.owner, chosen.tag, selected.owner, selected.tag, lazy.owner, lazy.tag, trace, int64(uint8(n)), n + 133, 777}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(copied.items))
	for i, v := range copied.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(text, "|") + "|" + copied.label + "|" + merged.metaText + "|" + retired.label + "|" + lazy.label + "|released|released!|" + strings.Join(items, ",")
}
