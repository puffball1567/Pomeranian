package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const lazyOwnerTemporaryHelpers = `
type Resource={owner:Box<int64>,tag:int64,label:string};
export function Make(trace:Box<int64>,tag:int64,n:int64):Box<int64>{boxWrite(trace,boxRead(trace)*11+tag);return box(n);}
export function Read(p:Box<int64>):int64{return boxRead(p);}
export function Take(p:Box<int64>):int64{const owned=p;return boxRead(owned);}
export function Positive(p:Box<int64>):boolean{return boxRead(p)>=0;}
export function Record(n:int64):Resource{return {owner:box(n),tag:n+1,label:"temporary\0"+formatInteger(n)};}
export function Score(r:Resource):int64{return boxRead(r.owner)+r.tag*3+len(r.label);}
export function ConsumeRecord(r:Resource):int64{const owned=r;return Score(owned);}`

const lazyOwnerTemporarySource = `
import {Make,Read,Take,Positive,Record,Score,ConsumeRecord} from "./owners.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let trace:Box<int64>=box(0);
 const first=Positive(Make(trace,1,n))?Read(Make(trace,2,n+1)):Take(Make(trace,3,n-1));
 const andValue=flag&&Positive(Make(trace,4,n));
 const orValue=flag||Positive(Make(trace,5,n));
 const nested=flag?boxRead(n<0?Make(trace,6,n+2):Make(trace,7,n+3)):boxRead(Make(trace,8,n+4));
 const record=flag?Score(Record(n)):ConsumeRecord(Record(n+1));
 const a=Record(n+2);const b=Record(n+3);
 const borrowed=flag?Score(a):Score(b);
 const consumed=flag?ConsumeRecord(a):ConsumeRecord(b);
 const chosen=flag?Read(flag?box(n+5):box(n+6)):Take(box(n+7));
 const values:[8]int64=[first,andValue?1:0,orValue?1:0,nested,record,borrowed,consumed,chosen];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+formatInteger(boxRead(trace));
}
function result():int64{return 0;}`

func lazyOwnerTemporaryFiles() map[string]string {
	var source strings.Builder
	source.WriteString(lazyOwnerTemporarySource)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(n)", f.name+"(n+1)"
		read := func(v string) string { return "int64(boxRead(" + v + "))" }
		if f.name == "boolean" {
			left, right = "n>=0", "n<0"
			read = func(v string) string { return "(boxRead(" + v + ")?1:0)" }
		}
		fmt.Fprintf(&source, `function Typed%s(seed:int64):int64{const n=seed%%1000;const flag=n%%2==0;return flag?%s:%s;}`, f.name, read("box("+left+")"), read("flag?box("+left+"):box("+right+")"))
	}
	return map[string]string{"owners.kirsrc": lazyOwnerTemporaryHelpers, "main.kirsrc": source.String()}
}

func handwrittenLazyOwnerTemporaries(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	trace := int64(0)
	makeValue := func(tag, value int64) int64 { trace = trace*11 + tag; return value }
	var first int64
	if makeValue(1, n) >= 0 {
		first = makeValue(2, n+1)
	} else {
		first = makeValue(3, n-1)
	}
	andValue := flag && makeValue(4, n) >= 0
	orValue := flag || makeValue(5, n) >= 0
	var nested int64
	if flag {
		if n < 0 {
			nested = makeValue(6, n+2)
		} else {
			nested = makeValue(7, n+3)
		}
	} else {
		nested = makeValue(8, n+4)
	}
	score := func(value int64) int64 {
		return value + (value+1)*3 + int64(len("temporary\x00"+strconv.FormatInt(value, 10)))
	}
	record, borrowed, chosen := score(n), score(n+2), n+5
	if !flag {
		record, borrowed, chosen = score(n+1), score(n+3), n+7
	}
	boolean := func(value bool) int64 {
		if value {
			return 1
		}
		return 0
	}
	values := []int64{first, boolean(andValue), boolean(orValue), nested, record, borrowed, borrowed, chosen, trace}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(text, "|")
}
