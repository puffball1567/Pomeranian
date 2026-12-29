package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const dynamicExtractEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Input(n:int64):Array<string>{Mark(1);const values:Array<string> = ["owned\0🐱-012345678901234567890","","tail-owned-012345678901234567890"];return slice(values,0,n);}
function Index(i:int64):int64{Mark(2);return i;}
function RemoveTrace(n:int64,i:int64):uint64{Reset();const item=arrayRemoveAt(Input(n),Index(i));return Trace()*uint64(100)+uint64(item.rest.length)*uint64(10)+(item.ok?uint64(1):uint64(0));}
function PopTrace(n:int64):uint64{Reset();const item=arrayPop(Input(n));return Trace()*uint64(100)+uint64(item.rest.length)*uint64(10)+(item.ok?uint64(1):uint64(0));}
function ShiftTrace(n:int64):uint64{Reset();const item=arrayShift(Input(n));return Trace()*uint64(100)+uint64(item.rest.length)*uint64(10)+(item.ok?uint64(1):uint64(0));}
function Discard(n:int64,i:int64):int64{const xs=Input(n);arrayPop(xs);arrayShift(xs);arrayRemoveAt(xs,i);return len(arrayRead(xs,0).value);}
function OwnerInput(count:Box<int64>):Array<int64>{boxWrite(count,boxRead(count)*10+1);return [8,3];}
function OwnerIndex(count:Box<int64>):int64{boxWrite(count,boxRead(count)*10+2);return 1;}
function OnceOwner():int64{let count:Box<int64>=box(0);const item=arrayRemoveAt(OwnerInput(count),OwnerIndex(count));return boxRead(count)*100+item.value*10+item.rest.length;}
function MoveIndex(count:Box<int64>):int64{let taken=count;return boxRead(taken)-1;}
function OnceConsume():int64{let count:Box<int64>=box(0);const item=arrayRemoveAt(OwnerInput(count),MoveIndex(count));return item.value*10+item.rest.length;}
function Drain(xs:Array<string>):Array<string>{let result:Array<string> = [];while(xs.length>0){const item=arrayPop(xs);xs=item.rest;result=append(result,item.value);}return result;}
function Compose():int64{
 const xs:Array<string> = ["first-owned-012345678901234567890","","third\0🐱"];
 const {ok,value,rest}=arrayShift(xs);const tail=arrayPop(rest);const changed=arrayWrite(tail.rest,0,"changed-owned-012345678901234567890").value;
 const empty:Array<string> = [];const absent=arrayPop(empty);const flagged=arrayPop(xs.length>0?xs:empty);
 const copied=Drain(xs);let hash=0;for(const word of copied){hash=hash*7+len(word);}
 return (ok?1:0)+len(value)+len(tail.value)+len(arrayRead(changed,0).value)+len(arrayRead(xs,0).value)+hash+(absent.ok?10:0)+(flagged.ok?100:0);
}
function Literals():int64{
 const a:{ok:boolean,value:string,rest:Array<string>}=arrayPop(["owned\0🐱-012345678901234567890",""]);
 const b:{ok:boolean,value:int64,rest:Array<int64>}=arrayShift([]);
 const c:{ok:boolean,value:boolean,rest:Array<boolean>}=arrayRemoveAt([true,false],uint8(1));
 return a.rest.length*100+len(a.value)+b.rest.length+(b.ok?10:0)+(c.ok?1:0)+(c.value?10:0)+c.rest.length;
}
function result():int64{return 0;}`

func testDynamicExtractEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicExtractEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n,i;while(std::cin>>n>>i)std::cout<<%s(n,i)<<' '<<%s(n)<<' '<<%s(n)<<' '<<%s(n,i)<<' '<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s()<<'\\n';}\n", symbols["RemoveTrace"], symbols["PopTrace"], symbols["ShiftTrace"], symbols["Discard"], symbols["OnceOwner"], symbols["OnceConsume"], symbols["Compose"], symbols["Literals"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	for n := 0; n <= 3; n++ {
		for _, i := range []int64{-1 << 63, -1, 0, 1, 2, 3, 4, 1<<63 - 1} {
			fmt.Fprintln(&input, n, i)
			present := n > 0 && i >= 0 && i < int64(n)
			size := n
			if present {
				size--
			}
			remove := 1200 + size*10 + boolDigit(present)
			ends := 100 + max(0, n-1)*10 + boolDigit(n > 0)
			length := 0
			if n > 0 {
				length = len("owned\x00🐱-012345678901234567890")
			}
			xs := []string{"first-owned-012345678901234567890", "", "third\x00🐱"}
			hash := 0
			for k := len(xs) - 1; k >= 0; k-- {
				hash = hash*7 + len(xs[k])
			}
			compose := 1 + len(xs[0]) + len(xs[2]) + len("changed-owned-012345678901234567890") + len(xs[0]) + hash + 100
			fmt.Fprintln(&want, remove, ends, ends, length, 1231, 81, compose, 102)
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("32 distinct length/index rows; ordered input/index traces, owner mutation/consume, discard, destructuring, conditional composition, draining loop and contextual literals")
}
