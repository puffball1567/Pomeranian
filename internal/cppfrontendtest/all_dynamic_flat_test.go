package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicFlat(t *testing.T) {
	if !t.Run("Transport", testDynamicFlatTransport) {
		return
	}
	ok := t.Run("Matrix", testDynamicFlatMatrix)
	ok = t.Run("Effects", testDynamicFlatEffects) && ok
	if ok {
		t.Run("CompilerMemory", testDynamicFlatMemory)
	}
}
func testDynamicFlatTransport(t *testing.T) {
	m := standardTextModule(t, dynamicFlatFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-comparable:")) {
		t.Fatal("unstable flattening transport/private tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}
func testDynamicFlatMatrix(t *testing.T) {
	m := standardTextModule(t, dynamicFlatFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y;std::uint32_t n;int flag;while(std::cin>>x>>y>>n>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		_, fixed, _ := kir.RecordFieldInfo(fn.Result, "packets")
		_, array, _ := kir.ArrayInfo(fixed)
		packet, _ := kir.DynamicArrayInfo(array)
		items, value := collectionResultSlot(t, packet, "items"), collectionResultSlot(t, packet, "value")
		fmt.Fprintf(&h, "{const auto result=%s(x,y,n,flag!=0);for(const auto& v:result.%s)WriteValues(v);for(const auto& ps:result.%s){std::cout<<ps.size()<<' ';for(const auto& p:ps){WriteValues(p.%s);WriteValue(p.%s);}}", fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "packets"), items, value)
		for _, name := range []string{"projects", "present"} {
			fmt.Fprintf(&h, "for(const auto& v:result.%s)WriteValues(v);", collectionResultSlot(t, fn.Result, name))
		}
		fmt.Fprintf(&h, "WriteValue(result.%s);WriteValues(result.%s);}", collectionResultSlot(t, fn.Result, "callbackResult"), collectionResultSlot(t, fn.Result, "callbackPresent"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n, flag := uint32(i%4), i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], n, boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(dynamicFlatExpected(f, row[0], row[1], n, flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve types: sixteen full scalar/string arrays, two complete record arrays with projected values/presence flags, flattened nullable callbacks and safe fallback match handwritten Go; ragged/mixed/depth-seven shapes, zero extents, fixed/dynamic flatMap, independent updates and exact floating/string representations covered", len(rows))
}
