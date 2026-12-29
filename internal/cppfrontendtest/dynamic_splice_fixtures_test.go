package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"strings"
)

func dynamicSpliceSource() string {
	return dynamicCollectionSource() + `
function Splice<T>(xs:Array<T>,start:int64,count:int64,a:T,b:T):Array<T>{return toSpliced(xs,start,count,a,b);}
function Delete<T>(xs:Array<T>,start:int64,count:int64):Array<T>{return toSpliced(xs,start,count);}
function ChangedSplice<T>(xs:Array<T>,start:int64,count:int64,a:T,b:T):Array<T>{const copied=toSpliced(xs,start,count,a,b);return arrayWrite(copied,0,b).value;}
function LiteralEmptySplice():Array<int64>{return toSpliced([],0,0,1,2);}
function LiteralNarrowSplice():Array<uint8>{return toSpliced([255,0],-1,1,254);}
function LiteralBoolSplice():Array<boolean>{return toSpliced([true,false],0,0,false);}
function LiteralStringSplice():Array<string>{return toSpliced(["long-owned-012345678901234567890"],0,1,"new\0🐱-012345678901234567890");}
function SpliceDiscard<T>(xs:Array<T>,value:T):void{toSpliced(xs,0,0,value);}
`
}

type spliceInput struct {
	seed         uint64
	n            uint32
	start, count int64
}

func spliceInputs() []spliceInput {
	seen := map[spliceInput]bool{}
	var rows []spliceInput
	add := func(row spliceInput) {
		if !seen[row] {
			seen[row] = true
			rows = append(rows, row)
		}
	}
	for _, row := range collectionInputs() {
		add(spliceInput{row.seed, row.n, row.start, row.end})
	}
	rng := rand.New(rand.NewSource(813592))
	for len(rows) < 1024 {
		add(spliceInput{rng.Uint64(), uint32(rng.Intn(6)), int64(rng.Uint64()), int64(rng.Uint64())})
	}
	return rows
}

// Build a new Go backing array from a prefix, explicit inserted values and a
// suffix. Signed comparisons bound endpoints before any addition/conversion.
func spliceReference[T any](values []T, start, count int64, inserted ...T) []T {
	position := collectionOffset(len(values), start)
	removed := 0
	if count > 0 {
		removed = len(values) - position
		if count < int64(removed) {
			removed = int(count)
		}
	}
	result := make([]T, 0, len(values)-removed+len(inserted))
	result = append(result, values[:position]...)
	result = append(result, inserted...)
	return append(result, values[position+removed:]...)
}

func dynamicSpliceExpected(row spliceInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		xs := f.values(row.seed)[:row.n]
		a, b := f.find(row.seed, true), f.find(row.seed, false)
		deleted := spliceReference(xs, row.start, row.count)
		inserted := spliceReference(xs, row.start, 0, a, b)
		replaced := spliceReference(xs, row.start, row.count, a, b)
		changed := handwrittenGenericCopy(replaced)
		changed[0] = b
		for _, values := range [][]collectionValue{deleted, inserted, replaced, changed, xs} {
			writeCollection(&out, values)
		}
	}
	out.WriteByte('\n')
	return out.String()
}

var dynamicSpliceEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Input(n:int64):Array<string>{Mark(1);const values:Array<string> = ["owned\0🐱-012345678901234567890","","tail-owned-012345678901234567890"];return slice(values,0,n);}
function Start(n:int64):int64{Mark(2);return n;}
function Count(n:int64):int64{Mark(3);return n;}
function Item(n:int64):string{Mark(n);return "item-owned-012345678901234567890"+formatInteger(n);}
function Ordered(n:int64,start:int64,count:int64):uint64{Reset();const result=toSpliced(Input(n),Start(start),Count(count),Item(4),Item(5));return Trace()*uint64(100)+uint64(result.length);}
function Discard(n:int64,start:int64,count:int64):int64{const xs=Input(n);toSpliced(xs,start,count,Item(4));return xs.length*100+len(arrayRead(xs,0).value);}
function OwnerInput(owner:Box<int64>):Array<int64>{boxWrite(owner,boxRead(owner)*10+1);return [8,3];}
function Step(owner:Box<int64>,tag:int64):int64{boxWrite(owner,boxRead(owner)*10+tag);return tag==2?-1:tag==3?1:tag;}
function OnceOwner():int64{let owner:Box<int64>=box(0);const xs=toSpliced(OwnerInput(owner),Step(owner,2),Step(owner,3),Step(owner,4),Step(owner,5));let hash=0;for(const v of xs){hash=hash*10+v;}return boxRead(owner)*10000+hash;}
function Drop(owner:Box<int64>):int64{let taken=owner;return boxRead(taken);}
function OnceConsume():int64{let owner:Box<int64>=box(0);const xs=toSpliced(OwnerInput(owner),0,1,Drop(owner));return arrayRead(xs,0).value*10+arrayRead(xs,1).value;}
function Compose():int64{
 const source:Array<string> = ["first-owned-012345678901234567890","","third\0🐱"];
 const replace=(values:Array<string>):Array<string> => toSpliced(values,-2,1,"new-owned-012345678901234567890");
 const changed=replace(source);const {rest}=arrayPop(changed);const copy=arrayWrite(rest,0,"updated-owned-012345678901234567890").value;
 let score=0;for(const word of copy){score=score*7+len(word);}return score+len(arrayRead(changed,0).value)+len(arrayRead(source,1).value)+len(arrayRead(source,2).value);
}
function Literals():int64{
 const a:Array<int64> = toSpliced([],0,0,1,2);
 const b:Array<uint8> = toSpliced([255,0],-1,1,254);
 const c:Array<boolean> = toSpliced([true,false],0,0,false);
 const d:Array<string> = toSpliced(["long-owned-012345678901234567890"],0,1,"new\0🐱-012345678901234567890");
 return a.length*1000+int64(arrayRead(b,1).value)+c.length*100+len(arrayRead(d,0).value);
}
function Many():int64{const source:Array<int64> = [];const xs=toSpliced(source,0,0,` + "1," + strings.Repeat("1,", 62) + `1);return xs.length;}
function result():int64{return 0;}`

func spliceCompositionScore() int {
	xs := []string{"first-owned-012345678901234567890", "", "third\x00🐱"}
	changed := spliceReference(xs, -2, 1, "new-owned-012345678901234567890")
	copy := handwrittenGenericCopy(changed[:len(changed)-1])
	copy[0] = "updated-owned-012345678901234567890"
	score := 0
	for _, word := range copy {
		score = score*7 + len(word)
	}
	return score + len(changed[0]) + len(xs[1]) + len(xs[2])
}

func spliceInputText(row spliceInput) string {
	return fmt.Sprintln(row.seed, row.n, row.start, row.count)
}
