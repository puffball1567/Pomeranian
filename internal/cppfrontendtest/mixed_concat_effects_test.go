package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const mixedConcatEffects = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Fixed(n:int64):[1]string{Mark(n);return [formatInteger(n)+"owned\0🐱-012345678901234567890"];}
function Dynamic(n:int64,empty:boolean):Array<string>{Mark(n);if(empty){return [];}return [formatInteger(n)+"owned\0🐱-012345678901234567890"];}
function Effects(empty:boolean):{values:Array<string>,trace:uint64}{Reset();const values=concat(Fixed(1),Dynamic(2,empty),Fixed(3),Dynamic(4,empty));return {values:values,trace:Trace()};}
function Mutate(owner:Box<int64>,digit:int64):int64{boxWrite(owner,boxRead(owner)*10+digit);return boxRead(owner);}
function OwnerFixed(owner:Box<int64>,digit:int64):[1]int64{return [Mutate(owner,digit)];}
function OwnerDynamic(owner:Box<int64>,digit:int64):Array<int64>{return [Mutate(owner,digit)];}
function Consume(owner:Box<int64>):[1]int64{let moved=owner;return [boxRead(moved)];}
function Owners():Array<int64>{let owner:Box<int64>=box(0);return concat(OwnerFixed(owner,1),OwnerDynamic(owner,2),OwnerFixed(owner,3),Consume(owner));}
function Discard():int64{let owner:Box<int64>=box(0);concat(OwnerFixed(owner,1),OwnerDynamic(owner,2),OwnerFixed(owner,3));return boxRead(owner);}
function FixedOnly():[3]int64{return concat([20],[21,22]);}
function Literal():Array<string>{return concat([], ["owned\0🐱-012345678901234567890"],[]);}
function result():int64{return 0;}
`

func testMixedConcatEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, mixedConcatEffects)
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	fmt.Fprintf(&h, "int main(){bool empty;while(std::cin>>empty){const auto r=%s(empty);WriteValues(r.F1);std::cout<<r.F0<<' ';WriteValues(%s());std::cout<<%s()<<' ';for(const auto v:%s())WriteValue(v);WriteValues(%s());std::cout<<'\\n';}}", symbols["Effects"], symbols["Owners"], symbols["Discard"], symbols["FixedOnly"], symbols["Literal"])
	for i := 0; i < 128; i++ {
		empty := i%2 == 0
		fmt.Fprintln(&input, boolDigit(empty))
		values := []collectionValue{}
		for n := 1; n <= 4; n++ {
			if !empty || n%2 == 1 {
				values = append(values, collectionToken(fmt.Sprint(n)+"owned\x00🐱-012345678901234567890"))
			}
		}
		writeCollection(&want, values)
		fmt.Fprint(&want, "1234 ")
		writeCollection(&want, []collectionValue{collectionToken(int64(1)), collectionToken(int64(12)), collectionToken(int64(123)), collectionToken(int64(123))})
		fmt.Fprint(&want, "123 20 21 22 ")
		writeCollection(&want, []collectionValue{collectionToken("owned\x00🐱-012345678901234567890")})
		want.WriteByte('\n')
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 empty/nonempty rows: complete string values, evaluation-once trace 1234, ordered owner mutations/consume, discarded results, fixed-only result preservation and contextual literals")
}
