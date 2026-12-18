package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const mapValueEffects = `
type Payload={items:Array<string>,name:string};
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Input():Map<string,Payload>{Mark(1);return mapSet(new Map<string,Payload>(),"entry",{items:["first\0🐱-012345678901234567890","tail"],name:"original"});}
function Key(miss:boolean):string{Mark(2);return miss?"missing":"entry";}
function Replacement():Payload{Mark(3);return {items:["replacement\0🐱-012345678901234567890"],name:"changed"};}
function Read(miss:boolean):{items:Array<string>,name:string,ok:boolean,trace:uint64}{Reset();const item=mapGet(Input(),Key(miss));return {items:item.value.items,name:item.value.name,ok:item.ok,trace:Trace()};}
function Write(miss:boolean):{found:Payload,other:Payload,size:int64,trace:uint64}{Reset();const table=mapSet(Input(),Key(miss),Replacement());return {found:mapGet(table,"entry").value,other:mapGet(table,"missing").value,size:len(table),trace:Trace()};}
function Discard():int64{const table=Input();mapGet(table,"missing");mapValues(table);mapEntries(table);mapSet(table,"entry",Replacement());mapDelete(table,"entry");return len(table);}
function result():int64{return 0;}
`

func testMapValueEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, mapValueEffects)
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	fmt.Fprintf(&h, "int main(){bool miss;while(std::cin>>miss){const auto a=%s(miss);WriteValues(a.F0);WriteValue(a.F1);std::cout<<a.F2<<' '<<a.F3<<' ';const auto b=%s(miss);WriteValues(b.F0.F0);WriteValue(b.F0.F1);WriteValues(b.F1.F0);WriteValue(b.F1.F1);std::cout<<b.F2<<' '<<b.F3<<' '<<%s()<<'\\n';}}", symbols["Read"], symbols["Write"], symbols["Discard"])
	original := []collectionValue{collectionToken("first\x00🐱-012345678901234567890"), collectionToken("tail")}
	changed := []collectionValue{collectionToken("replacement\x00🐱-012345678901234567890")}
	for i := 0; i < 128; i++ {
		miss := i%2 == 0
		fmt.Fprintln(&input, boolDigit(miss))
		if miss {
			writeCollection(&want, nil)
			fmt.Fprint(&want, collectionToken("").token, " 0 12 ")
		} else {
			writeCollection(&want, original)
			fmt.Fprint(&want, collectionToken("original").token, " 1 12 ")
		}
		if miss {
			writeCollection(&want, original)
			fmt.Fprint(&want, collectionToken("original").token, " ")
			writeCollection(&want, changed)
			fmt.Fprint(&want, collectionToken("changed").token, " 2 123 1\n")
		} else {
			writeCollection(&want, changed)
			fmt.Fprint(&want, collectionToken("changed").token, " ")
			writeCollection(&want, nil)
			fmt.Fprint(&want, collectionToken("").token, " 1 123 1\n")
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 complete payload rows: receiver/key/replacement evaluate once in order, misses preserve defaults, replacement/insertion and discarded owning results retain independent cleanup")
}
func testMapValueDependencies(t *testing.T) {
	const source = `type Deep={words:Array<[2]string>,callback:(x:float32)=>[2]float64};function Unused(table:Map<string,Deep>):void{}function result():int64{return 42;}`
	m := floatingClassificationModule(t, source)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"#include <vector>", "#include <array>", "#include <string>", "KIR requires IEEE binary32/binary64", "kir_records::"} {
		if !strings.Contains(string(cpp), term) {
			t.Fatal("Map signature lost nested dependency", term)
		}
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}", m.Entry)
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
