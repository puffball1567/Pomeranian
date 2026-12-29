package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const checkedFixedEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Input():[2]string{Mark(1);return ["first\0🐱-owned-012345678901234567890","last-owned-012345678901234567890"];}
function Empty():[0]string{Mark(1);return [];}
function Index(i:int64):int64{Mark(2);return i;}
function Replacement():string{Mark(3);return "replacement\0🐱-owned-012345678901234567890";}
function Read(i:int64):{ok:boolean,trace:uint64,value:string}{Reset();const item=arrayRead(Input(),Index(i));return {ok:item.ok,trace:Trace(),value:item.value};}
function Write(i:int64):{ok:boolean,trace:uint64,value:[2]string}{Reset();const item=arrayWrite(Input(),Index(i),Replacement());return {ok:item.ok,trace:Trace(),value:item.value};}
function EmptyRead(i:int64):{ok:boolean,trace:uint64,value:string}{Reset();const item=arrayRead(Empty(),Index(i));return {ok:item.ok,trace:Trace(),value:item.value};}
function EmptyWrite(i:int64):{ok:boolean,trace:uint64,value:[0]string}{Reset();const item=arrayWrite(Empty(),Index(i),Replacement());return {ok:item.ok,trace:Trace(),value:item.value};}
function Mutate(owner:Box<int64>,digit:int64):int64{boxWrite(owner,boxRead(owner)*10+digit);return boxRead(owner);}
function OwnerInput(owner:Box<int64>):[2]int64{return [Mutate(owner,1),7];}
function OwnerIndex(owner:Box<int64>):int64{Mutate(owner,2);return 0;}
function OwnerReplacement(owner:Box<int64>):int64{return Mutate(owner,3);}
function ConsumeIndex(owner:Box<int64>):int64{let moved=owner;return boxRead(moved)-1;}
function Owners():[3]int64{let owner:Box<int64>=box(0);const item=arrayWrite(OwnerInput(owner),OwnerIndex(owner),OwnerReplacement(owner));return [item.value[0],item.value[1],boxRead(owner)];}
function ConsumeOnce():int64{let owner:Box<int64>=box(0);return arrayRead(OwnerInput(owner),ConsumeIndex(owner)).value;}
function Context():int64{const read:{ok:boolean,value:uint8}=arrayRead([20,22],1);const write:{ok:boolean,value:[2]uint8}=arrayWrite([20,22],99,7);const empty:{ok:boolean,value:string}=arrayRead([],0);const dynamic:{ok:boolean,value:Array<uint8>}=arrayWrite([1,2],0,3);return int64(read.value)+int64(write.value[0])+len(empty.value)+dynamic.value.length-2;}
function Discard(i:int64):int64{arrayRead(Input(),i);arrayWrite(Input(),i,Replacement());const empty:[0]string=[];arrayWrite(empty,i,Replacement());return 42;}
function result():int64{return 0;}
`

func testCheckedFixedEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, checkedFixedEffects)
	writer := checkedFixedWriterCPP()
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::int64_t i;while(std::cin>>i){")
	for _, name := range []string{"Read", "Write", "EmptyRead", "EmptyWrite"} {
		fmt.Fprintf(&h, "{const auto r=%s(i);std::cout<<r.F0<<' '<<r.F1<<' ';", symbols[name])
		if name == "Read" || name == "EmptyRead" {
			h.WriteString("WriteValue(r.F2);")
		} else {
			h.WriteString("WriteValues(r.F2);")
		}
		h.WriteString("}")
	}
	fmt.Fprintf(&h, "for(const auto v:%s())WriteValue(v);std::cout<<%s()<<' '<<%s()<<' '<<%s(i)<<'\\n';}}", symbols["Owners"], symbols["ConsumeOnce"], symbols["Context"], symbols["Discard"])
	indices := []int64{-1 << 63, -1, 0, 1, 2, 127, 1 << 32, 1<<63 - 1}
	for n := 0; n < 128; n++ {
		i := indices[n%len(indices)]
		fmt.Fprintln(&input, i)
		values := []string{"first\x00🐱-owned-012345678901234567890", "last-owned-012345678901234567890"}
		ok, read := handwrittenCheckedFixedRead(values, uint64(i))
		written, changed := handwrittenCheckedFixedWrite(values, uint64(i), "replacement\x00🐱-owned-012345678901234567890")
		fmt.Fprint(&want, boolDigit(ok), " 12 ", collectionToken(read).token, " ", boolDigit(written), " 123 ")
		var tokens []collectionValue
		for _, v := range changed {
			tokens = append(tokens, collectionToken(v))
		}
		writeCollection(&want, tokens)
		fmt.Fprint(&want, "0 12 ", collectionToken("").token, " 0 123 0 123 7 123 1 42 42\n")
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 boundary rows: full strings, input/index/replacement traces 12/123 even on misses and zero extents, once-only owner mutation/consume, contextual fixed/dynamic literals and discarded result cleanup")
}
