package cppfrontendtest

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func arraySpliceOracle[T any](source []T, start, removed int, insert ...T) []T {
	out := append([]T(nil), source[:start]...)
	out = append(out, insert...)
	return append(out, source[start+removed:]...)
}

const arraySpliceSource = `function Plus(x:int64):int64{return x+3;}
function Evaluate(x:int64):int64{
 const original=[x,x+1,x+2,x+3];
 let changed=toSpliced(original,1,2,x+7,x+8,x+9);const saved=changed;changed[0]=x+99;
 const deleted=toSpliced(original,1,2);const added=toSpliced(original,4,0,x+4);
 const clear=toSpliced(original,0,4);const same=toSpliced(original,2,0);
 const empty:[0]int64=[];const fromEmpty=toSpliced(empty,0,0,x,x+1);
 const rows=[{v:[x,x+1],flag:false},{v:[x+2,x+3],flag:true}];
 let replaced=toSpliced(rows,0,1,{v:[x+7,x+8],flag:true});replaced[1].v[0]=x+20;
 const calls=toSpliced([Plus],0,1,(v:int64):int64=>v+4);
 const consume=(a:[4]int64):void=>toSpliced(a,0,4);consume(original);toSpliced(original,0,4);
 assert(len(clear)==0);assert(len(changed)==5);assert(original[0]==x);assert(rows[1].v[0]==x+2);
 return saved[0]+saved[1]+saved[2]+saved[3]+saved[4]+changed[0]+deleted[1]+added[4]+same[2]+fromEmpty[1]+replaced[0].v[1]+replaced[1].v[0]+calls[0](x);
}function result():int64{return Evaluate(5);}`

func spliceScalarOracle(x int64) int64 {
	original := []int64{x, x + 1, x + 2, x + 3}
	changed := arraySpliceOracle(original, 1, 2, x+7, x+8, x+9)
	saved := append([]int64(nil), changed...)
	changed[0] = x + 99
	deleted := arraySpliceOracle(original, 1, 2)
	added := arraySpliceOracle(original, 4, 0, x+4)
	same := arraySpliceOracle(original, 2, 0)
	fromEmpty := arraySpliceOracle([]int64{}, 0, 0, x, x+1)
	return saved[0] + saved[1] + saved[2] + saved[3] + saved[4] + changed[0] + deleted[1] + added[4] + same[2] + fromEmpty[1] + (x + 8) + (x + 20) + (x + 4)
}

func TestCPPFrontendArraySpliceDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraySpliceSource, spliceScalarOracle)
}

const arraySpliceStrings = `function Evaluate(x:int64):string{
 const word=formatInteger(x)+"\0\xff";const input=[word,"tail","end"];
 let edited=toSpliced(input,1,1,"new",word+"!");const saved=edited;edited[0]="changed";
 const empty:[0]string=[];const fromEmpty=toSpliced(empty,0,0,word);const removed=toSpliced(input,0,3);
 const rows=[{v:[word,"a"],name:"first"},{v:["b",word],name:"second"}];
 let copied=toSpliced(rows,1,1,{v:[word+"?","c"],name:"third"});const copy=copied;copied[0].v[0]="changed";
 assert(input[0]==word);assert(rows[0].v[0]==word);assert(len(removed)==0);
 return saved[0]+"|"+saved[1]+"|"+saved[2]+"|"+saved[3]+"|"+edited[0]+"|"+fromEmpty[0]+"|"+copy[0].v[0]+"|"+copy[1].v[0]+"|"+copied[0].v[0];
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArraySpliceStrings(t *testing.T) {
	checkTemplateOutput(t, arraySpliceStrings, func(x int64) string {
		word := strconv.FormatInt(x, 10) + "\x00\xff"
		input := []string{word, "tail", "end"}
		edited := arraySpliceOracle(input, 1, 1, "new", word+"!")
		saved := append([]string(nil), edited...)
		edited[0] = "changed"
		fromEmpty := arraySpliceOracle([]string{}, 0, 0, word)
		return strings.Join([]string{saved[0], saved[1], saved[2], saved[3], edited[0], fromEmpty[0], word, word + "?", "changed"}, "|")
	}, false)
}

const arraySpliceOrder = `import cpp {Reset,Calls,Add} from "demo";
function Values(x:int64):[3]int64{return [int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls()))];}
function Insert(x:int64):int64{return int64(Add(uint64(x),Calls()));}
function Evaluate(x:int64):string{
 Reset();const edited=toSpliced(Values(x),1,1,Insert(x),Insert(x));const c1=Calls();
 const discarded=toSpliced(Values(x),0,3);const c2=Calls();
 const empty:[0]int64=[];const fromEmpty=toSpliced(empty,0,0,Insert(x),Insert(x));
 return formatInteger(edited[0])+","+formatInteger(edited[1])+","+formatInteger(edited[2])+","+formatInteger(edited[3])+":"+formatInteger(c1)+","+formatInteger(len(discarded))+":"+formatInteger(c2)+","+formatInteger(fromEmpty[0])+","+formatInteger(fromEmpty[1])+":"+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArraySpliceEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, arraySpliceOrder, func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		values := func() []int64 {
			a := int64(add(uint64(x), count))
			b := int64(add(uint64(x), count))
			c := int64(add(uint64(x), count))
			return []int64{a, b, c}
		}
		insert := func() int64 { return int64(add(uint64(x), count)) }
		input := values()
		a, b := insert(), insert()
		edited := arraySpliceOracle(input, 1, 1, a, b)
		c1 := count
		discarded := arraySpliceOracle(values(), 0, 3)
		c2 := count
		a, b = insert(), insert()
		fromEmpty := arraySpliceOracle([]int64{}, 0, 0, a, b)
		return fmt.Sprintf("%d,%d,%d,%d:%d,%d:%d,%d,%d:%d", edited[0], edited[1], edited[2], edited[3], c1, len(discarded), c2, fromEmpty[0], fromEmpty[1], count)
	}, true)
}

const arraySpliceFreestanding = `function Evaluate(x:int64):int64{
 const input=[x,x+1,x+2];const empty:[0]int64=[];
 const added=toSpliced(empty,0,0,x);const edited=toSpliced(input,1,1,x+3,x+4);const clear=toSpliced(input,0,3);
 const rows=[{v:[x,x+1]},{v:[x+2,x+3]}];const changed=toSpliced(rows,0,1,{v:[x+4,x+5]});
 assert(len(clear)==0);return added[0]+edited[0]+edited[1]+edited[2]+edited[3]+changed[0].v[1]+changed[1].v[0];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraySpliceFreestanding(t *testing.T) {
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 16, FreestandingMaxRecordFields: 16}, strings.NewReader(arraySpliceFreestanding))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		a := arraySpliceOracle([]int64{x, x + 1, x + 2}, 1, 1, x+3, x+4)
		return x + a[0] + a[1] + a[2] + a[3] + (x + 5) + (x + 2)
	})
}

const arraySpliceConstants = `const Input:[3]uint8=[1,2,3];const START:int64=1;const COUNT:int64=1;
const Edited:[4]uint8=toSpliced(Input,START,COUNT,7,8);const Cleared:[0]uint8=toSpliced(Input,0,len(Input));
const Empty:[0]string=[];const Words:[2]string=toSpliced(Empty,0,0,"a\0\xff","b");
const SIZE:int64=len(toSpliced([1,2,3],0,2,8));
function Evaluate(x:int64):int64{
 const expected:[4]uint8=[1,7,8,3];assert(Edited==expected);assert(len(Cleared)==0);assert(Words[0]=="a\0\xff");
 const live=toSpliced(Input,START,COUNT,7,8);assert(live==Edited);const shaped:[SIZE]uint8=[9,10];
 return x+int64(live[1])+int64(live[2])+len(shaped);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArraySpliceConstants(t *testing.T) {
	checkScalarLoopDifferential(t, arraySpliceConstants, func(x int64) int64 { return x + 17 })
}

func TestCPPFrontendArraySpliceCallContexts(t *testing.T) {
	checkScalarLoopDifferential(t, `function Consume(a:[2]int64):void{toSpliced(a,0,2);}
function Evaluate(x:int64):int64{
 const a=[x,x+1];Consume(a);const consume=(b:[2]int64):void=>toSpliced(b,1,1);consume(a);
 let total=0;let i=0;for(toSpliced(a,0,2);i<3;toSpliced(a,1,0,x),i++){total+=i;}
 if(toSpliced(a,0,0,x);true){total+=2;}
 switch(toSpliced(a,1,1);1){default:total+=3;break;}
 return x+total;
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 8 })
}
