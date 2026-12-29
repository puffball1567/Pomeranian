package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

const dynamicValuesEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Condition(flag:boolean):boolean{Mark(1);return flag;}
function Left():Array<string>{Mark(2);return ["z-owned\0🐱-012345678901234567890","", "a-owned-012345678901234567890"];}
function Right():Array<string>{Mark(3);return ["right-owned-012345678901234567890","tail"];}
function ChooseTrace(flag:boolean):uint64{Reset();const xs=Condition(flag)?Left():Right();toSorted(xs);return Trace();}
function SortTrace(flag:boolean):uint64{Reset();const xs=toSorted(Condition(flag)?Left():Right());const changed=arrayWrite(xs,0,"changed-owned-012345678901234567890").value;return Trace()+uint64(xs.length+changed.length)*uint64(100);}
function NestedTrace(flag:boolean,inner:boolean):uint64{Reset();const xs=Condition(flag)?(Condition(inner)?Left():Right()):Right();toSorted(xs);return Trace();}
function Discard(flag:boolean):int64{const xs=flag?Left():Right();len(flag?toSorted(xs):toReversed(xs));toSorted(xs);return len(arrayRead(xs,0).value);}
function Large(n:int64,flag:boolean):int64{let xs:Array<int64> = [];for(let i=0;i<n;i++){xs=append(xs,n-i);}const empty:Array<int64> = [];const sorted=toSorted(flag?xs:empty);let hash:uint64=0;for(const v of sorted){hash=hash*7+uint64(v);}return int64(hash+uint64(arrayRead(xs,0).value));}
function result():int64{return 0;}`

func testDynamicValuesEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicValuesEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){bool flag,inner;std::int64_t n;while(std::cin>>flag>>inner>>n)std::cout<<%s(flag)<<' '<<%s(flag)<<' '<<%s(flag,inner)<<' '<<%s(flag)<<' '<<%s(n,flag)<<'\\n';}\n", symbols["ChooseTrace"], symbols["SortTrace"], symbols["NestedTrace"], symbols["Discard"], symbols["Large"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	lengths := []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 257, 4097}
	for _, n := range lengths {
		for _, flag := range []bool{false, true} {
			for _, inner := range []bool{false, true} {
				fmt.Fprintln(&input, boolDigit(flag), boolDigit(inner), n)
				trace := 12
				count := 3
				first := "z-owned\x00🐱-012345678901234567890"
				if !flag {
					trace = 13
					count = 2
					first = "right-owned-012345678901234567890"
				}
				nested := 13
				if flag {
					nested = 113
					if inner {
						nested = 112
					}
				}
				var selected []int64
				if flag {
					for i := 0; i < n; i++ {
						selected = append(selected, int64(n-i))
					}
				}
				sort.Slice(selected, func(i, j int) bool { return selected[i] < selected[j] })
				hash := int64(0)
				for _, v := range selected {
					hash = hash*7 + v
				}
				fmt.Fprintln(&want, trace, trace+count*200, nested, len(first), hash+int64(n))
			}
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct rows: both conditions, once-only/lazy/nested trace, discarded owning strings, default sorting and empty selection through length 4097", len(lengths)*4)
}

func boolDigit(value bool) int {
	if value {
		return 1
	}
	return 0
}
