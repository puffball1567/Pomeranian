package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const nestedMapEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
type Node={table:Map<string,Array<string>>,label:string};
function Input():Array<Node>{Mark(1);return [{table:mapSet(new Map<string,Array<string>>(),"row",["first\0🐱-012345678901234567890","tail"]),label:"original"}];}
function Index(index:int64):int64{Mark(2);return index;}
function Replacement():Node{Mark(3);return {table:mapSet(new Map<string,Array<string>>(),"row",["changed\0🐱-012345678901234567890"]),label:"changed"};}
function Read(index:int64):{ok:boolean,rows:Array<string>,label:string,trace:uint64}{Reset();const item=arrayRead(Input(),Index(index));return {ok:item.ok,rows:mapGet(item.value.table,"row").value,label:item.value.label,trace:Trace()};}
function Write(index:int64):{ok:boolean,rows:Array<string>,label:string,trace:uint64}{Reset();const item=arrayWrite(Input(),Index(index),Replacement());const node=arrayRead(item.value,0).value;return {ok:item.ok,rows:mapGet(node.table,"row").value,label:node.label,trace:Trace()};}
function Discard(index:int64):uint64{Reset();const input=Input();arrayRead(input,index);arrayWrite(input,index,Replacement());map(input,(v:Node):Node=>v);filter(input,(v:Node):boolean=>len(v.table)>0);const tables:Array<Map<string,Array<string>>>=[arrayRead(input,0).value.table];flat([tables]);return Trace();}
function result():int64{return 0;}
`

func testNestedMapEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, nestedMapEffects)
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	fmt.Fprintf(&h, "int main(){std::int64_t index;while(std::cin>>index){const auto a=%s(index);WriteValue(a.F0);std::cout<<a.F1<<' ';WriteValues(a.F2);std::cout<<a.F3<<' ';const auto b=%s(index);WriteValue(b.F0);std::cout<<b.F1<<' ';WriteValues(b.F2);std::cout<<b.F3<<' '<<%s(index)<<'\\n';}}", symbols["Read"], symbols["Write"], symbols["Discard"])
	original := []collectionValue{collectionToken("first\x00🐱-012345678901234567890"), collectionToken("tail")}
	changed := []collectionValue{collectionToken("changed\x00🐱-012345678901234567890")}
	indices := []int64{-1 << 63, -1, 0, 1, 1<<63 - 1}
	for i := 0; i < 128; i++ {
		index := indices[i%len(indices)]
		fmt.Fprintln(&input, index)
		ok := index == 0
		if ok {
			fmt.Fprint(&want, collectionToken("original").token, " 1 ")
			writeCollection(&want, original)
		} else {
			fmt.Fprint(&want, collectionToken("").token, " 0 ")
			writeCollection(&want, nil)
		}
		fmt.Fprint(&want, "12 ")
		if ok {
			fmt.Fprint(&want, collectionToken("changed").token, " 1 ")
			writeCollection(&want, changed)
		} else {
			fmt.Fprint(&want, collectionToken("original").token, " 0 ")
			writeCollection(&want, original)
		}
		fmt.Fprint(&want, "123 13\n")
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 signed-boundary rows: complete Map-bearing record payloads, read/write traces 12/123, nested defaults, input snapshots, discarded maps/filters/flattening and ordered cleanup")
}
func testNestedMapDependencies(t *testing.T) {
	const source = `type Row={words:Array<[2]string>,run:()=>Map<boolean,Array<float64>>};function Unused(rows:Array<Map<string,Row>>):void{}function result():int64{return 42;}`
	m := floatingClassificationModule(t, source)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"#include <unordered_map>", "#include <vector>", "#include <array>", "#include <string>", "KIR requires IEEE binary32/binary64", "kir_records::"} {
		if !strings.Contains(string(cpp), term) {
			t.Fatal("nested Map dependency missing", term)
		}
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}", m.Entry)
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
