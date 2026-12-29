package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const guardedCallsOwnershipSource = guardedCallsCore + `
function Read(owner:Box<int64>):void{boxWrite(owner,boxRead(owner)*10+1);}
function Consume(owner:Box<int64>):void{let taken=owner;boxRead(taken);}
function Own(flag:boolean):int64{
 let counter:Box<int64>=box(0);flag?Read(counter):Read(counter);flag&&Read(counter);flag||Read(counter);
 boxRead(counter)==11?Read(counter):Read(counter);
 let moved:Box<int64>=box(99);flag?Consume(moved):Consume(moved);return boxRead(counter);
}
function Raise(code:int64):void{const held=box(code);throw boxRead(held);}
function Errors(flag:boolean,code:int64):int64{
 let answer:int64=7;const outside=box(3);
 try{flag?Raise(code):Text(4);answer+=11;}catch(error:int64){answer+=error;}
 return answer+boxRead(outside);
}
function LogicalErrors(flag:boolean,code:int64):int64{
 let answer:int64=0;try{flag&&Raise(code);flag||Raise(code+1);answer=9;}catch(error){answer=error;}return answer;
}
function Scope(tag:int64):void{defer Hit(9);Hit(tag);}
function Deferred(flag:boolean):uint64{Reset();flag?Scope(1):Scope(2);return Trace();}
function Resources(flag:boolean,n:int64):int64{
 const base:Array<string> = ["owned\0🐱-012345678901234567890","","tail-owned-012345678901234567890"];const xs=slice(base,0,n);
 flag?arrayPop(xs):arrayShift(xs);flag&&toSorted(xs);flag||arrayRemoveAt(xs,-1);
 return len(arrayRead(xs,0).value)+xs.length;
}
function result():int64{return 0;}`

func testGuardedCallsOwnership(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, guardedCallsOwnershipSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t x;bool a,b;while(std::cin>>x>>a>>b)std::cout<<%s(a)<<' '<<%s(a,x)<<' '<<%s(b,x)<<' '<<%s(a)<<' '<<%s(a,static_cast<std::int64_t>(static_cast<std::uint64_t>(x)%%4))<<'\\n';}\n", symbols["Own"], symbols["Errors"], symbols["LogicalErrors"], symbols["Deferred"], symbols["Resources"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	for _, row := range guardedCallInputs() {
		fmt.Fprintln(&input, row.x, boolDigit(row.a), boolDigit(row.b))
		errorResult := int64(21)
		if row.a {
			errorResult = row.x + 10
		}
		logical := row.x
		if !row.b {
			logical++
		}
		deferred := 19
		if !row.a {
			deferred = 29
		}
		n := int(uint64(row.x) % 4)
		score := n
		if n > 0 {
			score += len("owned\x00🐱-012345678901234567890")
		}
		fmt.Fprintln(&want, 111, errorResult, logical, deferred, score)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("1024 distinct tuples: guarded mutable borrows and same-owner consume joins, caught source errors, deferred scalar cleanup, discarded string/array/extraction records and unchanged input")
}
