package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func tupleSpreadFiles() map[string]string {
	var source strings.Builder
	source.WriteString(`function Copy<T extends comparable>(left:T,right:T):[T,T]{const one:[T,]=[left];return [...one,right];}`)
	for _, fixture := range collectionFixtures() {
		typ := fixture.name
		a := strings.ReplaceAll(fixture.items[0], "seed", "x")
		b := strings.ReplaceAll(fixture.items[0], "seed", "y")
		fmt.Fprintf(&source, `
function Run%s(x:uint64,y:uint64):[%s,%s,%s,%s,%s,%s]{
 const a:%s=%s;const b:%s=%s;
 const pair:[%s,%s]=Copy(a,b);
 const [first,...tail]=pair;
 const [...copy]=pair;
 const [ignoredA,ignoredB,...empty]=pair;
 const fixed:[2]%s=[a,b];
 const full:[%s,%s,%s,%s,%s,%s]=[...empty,first,...tail,...copy,...fixed];
 return full;
}
`, typ, typ, typ, typ, typ, typ, typ, typ, a, typ, b, typ, typ, typ, typ, typ, typ, typ, typ, typ)
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// The reference assembles and slices ordinary Go values independently of KIR.
func tupleSpreadOracle(a, b collectionValue) []collectionValue {
	pair := []collectionValue{a, b}
	first, tail := pair[0], append([]collectionValue(nil), pair[1:]...)
	copied := append([]collectionValue(nil), pair...)
	empty := pair[len(pair):]
	result := append([]collectionValue(nil), empty...)
	result = append(result, first)
	result = append(result, tail...)
	result = append(result, copied...)
	return append(result, a, b)
}

func TestCPPFrontendTupleSpread(t *testing.T) {
	module := standardTextModule(t, tupleSpreadFiles(), "main.kirsrc", sourcecompiler.Options{})
	encoded, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("unstable tuple transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, fn := range module.Functions {
		functions[fn.Name] = fn
	}
	var harness strings.Builder
	harness.WriteString(checkedFixedWriterCPP())
	harness.WriteString("\nint main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y){")
	for _, fixture := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto r=%s(x,y);", functions["Run"+fixture.name].Symbol)
		for i := 0; i < 6; i++ {
			fmt.Fprintf(&harness, "WriteValue(r.F%d);", i)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}")
	var input, want strings.Builder
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, fixture := range collectionFixtures() {
			for _, value := range tupleSpreadOracle(fixture.values(row[0])[0], fixture.values(row[1])[0]) {
				fmt.Fprint(&want, value.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve scalar families; full six-element tuple outputs", len(rows))
}

const tupleSpreadEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Pair(n:int64):[int64,int64]{Mark(2);return [n,n+1];}
function Empty():[]{Mark(4);return [];}
function Observe(n:int64):[8]int64{
 Reset();
 const all:[int64,int64,int64,int64]=[Mark(1),...Pair(n),Mark(3),...Empty()];
 const [first,...tail]=all;
 let source:[Array<int64>,int64]=[[n],n+1];
 const copy:[Array<int64>,int64]=[...source];
 const [...rest]=source;
 source=[append(source[0],7),99];
 const [last,third,fourth,...empty]=tail;
 const singleton:[int64,]=[...empty,42];
 return [int64(Trace()),first,tail[0],copy[1],len(rest[0]),len(source[0]),source[1],singleton[0]];
}
function result():int64{return 42;}
`

func TestCPPFrontendTupleSpreadEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, tupleSpreadEffects)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n=0;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", names["Observe"])
	var input, want strings.Builder
	for n := int64(-8); n <= 8; n++ {
		fmt.Fprintln(&input, n)
		fmt.Fprintf(&want, "1234 1 %d %d 1 2 99 42 \n", n, n+1)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

const tupleSpreadFreestanding = `
type Empty=[];
function Evaluate(n:int64):int64{
 const fixed:[2]int64=[n,1];
 const full:[int64,int64]=[...fixed];
 const [head,...tail]=full;
 const [last,...empty]=tail;
 const result:[int64,int64]=[...empty,head,last];
 return result[0]+result[1];
}
function result():int64{return Evaluate(41);}
`

func TestCPPFrontendTupleSpreadFreestanding(t *testing.T) {
	for _, limit := range []uint64{0, 1} {
		cpp, err := generateCPPImport(t, tupleSpreadFreestanding, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: limit})
		if err == nil || len(cpp) != 0 {
			t.Fatal("tuple spread escaped record field budget", limit)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": tupleSpreadFreestanding}, "main.kirsrc", sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 2})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" || module.Memory != "" {
		t.Fatal("invalid freestanding tuple profile")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(n int64) int64 { return n + 1 })
}
