package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNestedStorage(t *testing.T) {
	if !t.Run("Transport", testNestedStorageTransport) {
		return
	}
	ok := t.Run("Matrix", testNestedStorageMatrix)
	ok = t.Run("Effects", testNestedStorageEffects) && ok
	if ok {
		t.Run("CompilerMemory", testNestedStorageMemory)
	}
}
func testNestedStorageTransport(t *testing.T) {
	m := standardTextModule(t, nestedStorageFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable nested-storage transport/private tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}
func testNestedStorageMatrix(t *testing.T) {
	m := standardTextModule(t, nestedStorageFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		fmt.Fprintf(&h, "{const auto result=%s(x,y,n,flag!=0);for(const auto& ps:result.%s){std::cout<<ps.size()<<' ';for(const auto& p:ps){WriteValues(p.%s);WriteValue(p.%s);}}", fn.Symbol, collectionResultSlot(t, fn.Result, "packets"), items, value)
		fmt.Fprintf(&h, "for(const auto& p:result.%s){WriteValues(p.%s);WriteValue(p.%s);}", collectionResultSlot(t, fn.Result, "extracted"), items, value)
		fmt.Fprintf(&h, "for(const auto& rows:result.%s){std::cout<<rows.size()<<' ';for(const auto& row:rows)WriteValues(row);}", collectionResultSlot(t, fn.Result, "rows"))
		fmt.Fprintf(&h, "for(const auto& values:result.%s)WriteValues(values);for(auto v:result.%s)WriteValue(v);for(const auto& values:result.%s)WriteValues(values);WriteValue(result.%s);", collectionResultSlot(t, fn.Result, "projects"), collectionResultSlot(t, fn.Result, "extractedProjects"), collectionResultSlot(t, fn.Result, "present"), collectionResultSlot(t, fn.Result, "callbackResult"))
		for _, name := range []string{"metrics", "valid"} {
			fmt.Fprintf(&h, "for(auto v:result.%s)WriteValue(v);", collectionResultSlot(t, fn.Result, name))
		}
		h.WriteByte('}')
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n, flag := uint32(i%4), i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], n, boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(nestedStorageExpected(f, row[0], row[1], n, flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve types: twelve complete record arrays, six extracted records, eight nested-array collections, all projected values and callback-presence flags, direct callback-array fallback, eight metrics and seven status flags match handwritten Go; exact float bits and full strings retained", len(rows))
}
