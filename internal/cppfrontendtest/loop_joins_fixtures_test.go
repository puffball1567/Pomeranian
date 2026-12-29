package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const loopJoinHelpers = ownerProjectionHelpers + `
export function Cycle(r:Resource,count:int64,key:int64,trace:Box<int64>):Resource{
 let i=0;while(i<count){const taken=r;r=Make(trace,1,boxRead(taken.owner)+i+1);if(i%2==0){i++;continue;}i++;if(key%3==0){break;}}return r;
}
export function ForCycle(r:Resource,count:int64,trace:Box<int64>):Resource{
 for(let i=0;i<count;i++){let observed=0;{const view=boxRef(r.owner);observed=refRead(view).value;}
  const taken=r;r=Make(trace,2,observed+2);
  switch(i%3){case 0:continue;case 1:{r.owner=box(boxRead(r.owner)+3);}break;default:break;}r.tag+=i;
 }return r;
}
export function DoCycle(r:Resource,count:int64):Resource{
 let i=0;do{const taken=r;r=Fresh(boxRead(taken.owner)+3);i++;if(i<count){continue;}}while(i<count);return r;
}
export function Nested(n:int64,count:int64):int64{
 let p=box(n);let i=0;while(i<count){const taken=p;let j=0;while(j<2){j++;continue;}p=box(boxRead(taken)+4);i++;}return boxRead(p);
}
export function Stop(r:Resource,count:int64,flag:boolean):int64{
 let i=0;while(i<count){if(flag){const moved=r;return boxRead(moved.owner)+11;}i++;}return boxRead(r.owner)+12;
}
export function PickLoop(a:Resource,b:Resource,count:int64,flag:boolean):Resource{
 let i=0;while(i<count){if(flag){return a;}return b;}return b;
}
export function ConsumeBreak(n:int64,count:int64):int64{
 let p=box(n);let i=0;let seen=-1;while(i<count){const taken=p;seen=boxRead(taken);break;}return seen;
}
`
const loopJoinMain = `
import {Fresh,Cycle,ForCycle,DoCycle,Nested,Stop,PickLoop,ConsumeBreak} from "./loops.kirsrc";
function EvaluateLoopJoins(seed:int64):string{
 const n=seed%1000;const rem=seed%4;const count=rem<0?-rem:rem;const flag=seed%2==0;let trace:Box<int64>=box(0);
 let incoming=Fresh(n);const saved=incoming.label;const r=Cycle(incoming,count,seed,trace);
 const s=ForCycle(Fresh(n+20),count,trace);const d=DoCycle(Fresh(n+40),count);
 const selected=PickLoop(Fresh(n+50),Fresh(n+60),count,flag);
 const callback=(v:int64):int64=>{let p=box(v);for(let i=0;i<3;i++){const taken=p;p=box(boxRead(taken)+1);if(i%2==0){continue;}}return boxRead(p);};const callbacks:[2]int64=[n,-n].map(callback);
 const values:[17]int64=[boxRead(r.owner),r.tag,boxRead(s.owner),s.tag,boxRead(d.owner),d.tag,boxRead(trace),Nested(n,count),Stop(Fresh(n+70),count,flag),boxRead(selected.owner),ConsumeBreak(n,count),count,r.data[0],arrayRead(s.items,0).value,mapGet(d.lookup,"key\0").value,callbacks[0],callbacks[1]];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+saved+"|"+r.label+"|"+s.meta.text+"|"+selected.label;
}function result():int64{return 0;}`

func loopJoinFiles() map[string]string {
	var source strings.Builder
	source.WriteString(loopJoinMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function TypedLoopJoins%s(seed:int64):[4]int64{
 const rem=seed%%4;const count=rem<0?-rem:rem;let p=box(%s);let r:{owner:Box<%s>,tag:int64}={owner:box(%s),tag:0};
 for(let i=0;i<count;i++){const taken=p;p=box(boxRead(taken));const record=r;r={owner:box(boxRead(record.owner)),tag:record.tag+1};if(i%%2==0){continue;}}
 return [%s,%s,r.tag,refEqual(boxRef(p),boxRef(r.owner))?1:0];
}`, f.name, left, f.name, right, asInt("boxRead(p)"), asInt("boxRead(r.owner)"))
	}
	return map[string]string{"main.kirsrc": source.String(), "loops.kirsrc": loopJoinHelpers}
}

// The reference uses ordinary Go values and loops, independently of KIR.
func handwrittenLoopJoins(seed int64) string {
	n := seed % 1000
	count := seed % 4
	if count < 0 {
		count = -count
	}
	flag := seed%2 == 0
	trace := int64(0)
	makeValue := func(tag, value int64) projectionReferenceResource {
		trace = trace*11 + tag
		return projectionReferenceFresh(value)
	}
	incoming := projectionReferenceFresh(n)
	r := incoming
	i := int64(0)
	for i < count {
		old := r
		r = makeValue(1, old.owner+i+1)
		if i%2 == 0 {
			i++
			continue
		}
		i++
		if seed%3 == 0 {
			break
		}
	}
	s := projectionReferenceFresh(n + 20)
	for j := int64(0); j < count; j++ {
		observed := s.owner
		s = makeValue(2, observed+2)
		switch j % 3 {
		case 0:
			continue
		case 1:
			s.owner += 3
		}
		s.tag += j
	}
	d := projectionReferenceFresh(n + 40)
	for j := int64(0); ; {
		d = projectionReferenceFresh(d.owner + 3)
		j++
		if j >= count {
			break
		}
	}
	selected := projectionReferenceFresh(n + 60)
	if count > 0 && flag {
		selected = projectionReferenceFresh(n + 50)
	}
	stop := n + 82
	if count > 0 && flag {
		stop = n + 81
	}
	seen := int64(-1)
	if count > 0 {
		seen = n
	}
	values := []int64{r.owner, r.tag, s.owner, s.tag, d.owner, d.tag, trace, n + 4*count, stop, selected.owner, seen, count, r.data[0], s.items[0], d.lookup["key\x00"], n + 3, -n + 3}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(text, "|") + "|" + incoming.label + "|" + r.label + "|" + s.metaText + "|" + selected.label
}
