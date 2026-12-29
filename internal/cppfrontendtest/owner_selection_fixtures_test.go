package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const ownerSelectionHelpers = `
type Resource={owner:Box<int64>,extra:Box<int64>,tag:int64,label:string};
export function Touch(trace:Box<int64>,tag:int64):void{boxWrite(trace,boxRead(trace)*11+tag);}
export function Make(trace:Box<int64>,tag:int64,n:int64):Box<int64>{Touch(trace,tag);return box(n);}
export function Pass(p:Box<int64>):Box<int64>{return p;}
export function Choose(flag:boolean,a:Box<int64>,b:Box<int64>):Box<int64>{return flag?a:b;}
export function ResourceAt(trace:Box<int64>,tag:int64,n:int64):Resource{Touch(trace,tag);return {owner:box(n),extra:box(n+1),tag:n+2,label:"owned\0"+formatInteger(n)};}
export function PassResource(r:Resource):Resource{return r;}
export function Pack(flag:boolean,a:Box<int64>,b:Box<int64>):Resource{return flag?{owner:a,extra:b,tag:0,label:"packed\0"}:{owner:b,extra:a,tag:0,label:"packed\0"};}
export function Score(r:Resource):int64{return boxRead(r.owner)+boxRead(r.extra)*3+r.tag*5+len(r.label);}`

const ownerSelectionMain = `import {Make,Pass,Choose,ResourceAt,PassResource,Pack,Score} from "./resources.kirsrc";
type Resource={owner:Box<int64>,extra:Box<int64>,tag:int64,label:string};
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let trace:Box<int64>=box(0);
 let a=box(n);let b=box(n+1);const picked=flag?a:b;const first=boxRead(picked);
 a=box(n+2);b=box(n+3);const viaCall=Choose(n<0,a,b);const second=boxRead(viaCall);
 const same=flag?picked:picked;const third=boxRead(same);
 const nested=n%3==0?(flag?Make(trace,1,n+4):Make(trace,2,n+5)):Make(trace,3,n+6);
 const fourth=boxRead(nested);
 const returned=flag?Pass(viaCall):Make(trace,4,n+7);const fifth=boxRead(returned);
 const r1=ResourceAt(trace,5,n+8);const r2=ResourceAt(trace,6,n+9);
 const record=flag?r1:r2;const score=Score(record);const label=record.label;
 const literal:Resource=n<0?{owner:box(n+10),extra:box(n+11),tag:n+12,label:"literal\0"+formatInteger(n)}:ResourceAt(trace,7,n+12);
 const literalScore=Score(literal);const literalLabel=literal.label;
 const passed=flag?PassResource(record):ResourceAt(trace,8,n+13);
 const passedScore=Score(passed);
 const immediate=boxRead(flag?box(n+14):box(n+15));
 const classify=(v:int64):int64=>{const chosen=v<0?box(-v):box(v);return boxRead(chosen);};
 const callbacks:[2]int64=[n,-n].map(classify);
 const context:Box<uint8> = flag?box(255):box(0);
 const packed=Pack(flag,box(n+16),box(n+17));
 const fields:[13]int64=[first,second,third,fourth,fifth,score,literalScore,passedScore,immediate,callbacks[0],callbacks[1],int64(boxRead(context)),Score(packed)];
 return fields.map((v:int64):string=>formatInteger(v)).join("|")+"|"+label+"|"+literalLabel+"|"+passed.label+"|"+packed.label+"|"+formatInteger(boxRead(trace));
}
function result():int64{return 0;}`

func ownerSelectionFiles() map[string]string {
	var source strings.Builder
	source.WriteString(ownerSelectionMain)
	for _, f := range collectionFixtures()[:9] {
		left, right, zero, extra := f.name+"(n)", f.name+"(n+1)", f.name+"(-n)", f.name+"(n)"
		read := func(v string) string { return "int64(boxRead(" + v + "))" }
		if f.name == "boolean" {
			left, right, zero, extra = "n>=0", "n<0", "true", "false"
			read = func(v string) string { return "(boxRead(" + v + ")?1:0)" }
		}
		fmt.Fprintf(&source, `function Typed%s(seed:int64):[2]int64{const n=seed%%1000;const flag=n%%2==0;const a:Box<%s> = box(%s);const b:Box<%s> = box(%s);const chosen=flag?a:b;const fresh:Box<%s> = n<0?box(%s):box(%s);return [%s,%s];}`, f.name, f.name, left, f.name, right, f.name, zero, extra, read("chosen"), read("fresh"))
	}
	return map[string]string{"resources.kirsrc": ownerSelectionHelpers, "main.kirsrc": source.String()}
}

type ownerSelectionResource struct {
	value, extra, tag int64
	label             string
}

func handwrittenOwnerSelection(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	trace := int64(0)
	makeValue := func(tag, n int64) int64 { trace = trace*11 + tag; return n }
	resource := func(tag, n int64) ownerSelectionResource {
		trace = trace*11 + tag
		return ownerSelectionResource{n, n + 1, n + 2, "owned\x00" + strconv.FormatInt(n, 10)}
	}
	score := func(r ownerSelectionResource) int64 { return r.value + r.extra*3 + r.tag*5 + int64(len(r.label)) }
	first := n
	if !flag {
		first = n + 1
	}
	second := n + 3
	if n < 0 {
		second = n + 2
	}
	var fourth int64
	if n%3 == 0 {
		if flag {
			fourth = makeValue(1, n+4)
		} else {
			fourth = makeValue(2, n+5)
		}
	} else {
		fourth = makeValue(3, n+6)
	}
	fifth := second
	if !flag {
		fifth = makeValue(4, n+7)
	}
	r1, r2 := resource(5, n+8), resource(6, n+9)
	selected := r1
	if !flag {
		selected = r2
	}
	literal := ownerSelectionResource{n + 10, n + 11, n + 12, "literal\x00" + strconv.FormatInt(n, 10)}
	if n >= 0 {
		literal = resource(7, n+12)
	}
	passed := selected
	if !flag {
		passed = resource(8, n+13)
	}
	immediate := n + 14
	if !flag {
		immediate = n + 15
	}
	context := int64(255)
	if !flag {
		context = 0
	}
	packed := ownerSelectionResource{n + 16, n + 17, 0, "packed\x00"}
	if !flag {
		packed.value, packed.extra = packed.extra, packed.value
	}
	fields := []int64{first, second, first, fourth, fifth, score(selected), score(literal), score(passed), immediate, absLazyOwner(n), absLazyOwner(n), context, score(packed)}
	var text []string
	for _, v := range fields {
		text = append(text, strconv.FormatInt(v, 10))
	}
	return strings.Join(text, "|") + "|" + selected.label + "|" + literal.label + "|" + passed.label + "|" + packed.label + "|" + strconv.FormatInt(trace, 10)
}

func ownerSelectionInteger(typ string, n int64) int64 {
	switch typ {
	case "int8":
		return int64(int8(n))
	case "int16":
		return int64(int16(n))
	case "int32":
		return int64(int32(n))
	case "int64":
		return n
	case "uint8":
		return int64(uint8(n))
	case "uint16":
		return int64(uint16(n))
	case "uint32":
		return int64(uint32(n))
	case "uint64":
		return int64(uint64(n))
	}
	panic("unsupported test integer family")
}
