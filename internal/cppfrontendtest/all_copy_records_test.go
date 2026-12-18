package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendCopyRecords(t *testing.T) {
	if !t.Run("Transport", testCopyRecordTransport) {
		return
	}
	ok := t.Run("Matrix", testCopyRecordMatrix)
	ok = t.Run("Effects", testCopyRecordEffects) && ok
	if ok {
		t.Run("CompilerMemory", testCopyRecordMemory)
	}
}
func testCopyRecordTransport(t *testing.T) {
	m := standardTextModule(t, copyRecordFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable copy-record transport/private tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}
func testCopyRecordMatrix(t *testing.T) {
	m := standardTextModule(t, copyRecordFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		_, array, _ := kir.RecordFieldInfo(fn.Result, "packets")
		_, packet, _ := kir.ArrayInfo(array)
		items, value := collectionResultSlot(t, packet, "items"), collectionResultSlot(t, packet, "value")
		fmt.Fprintf(&h, "{const auto result=%s(x,y,n,flag!=0);for(const auto& p:result.%s){WriteValues(p.%s);WriteValue(p.%s);}", fn.Symbol, collectionResultSlot(t, fn.Result, "packets"), items, value)
		for _, name := range []string{"projected", "present"} {
			fmt.Fprintf(&h, "for(auto v:result.%s)WriteValue(v);", collectionResultSlot(t, fn.Result, name))
		}
		h.WriteByte('}')
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := genericUpdateInputs()
	for i, row := range rows {
		n, flag := uint32(i%4), i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], n, boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(copyRecordExpected(f, row[0], row[1], n, flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve types: fourteen full packet arrays, twenty-eight payload/projected values and fourteen callback-presence flags per type match handwritten Go across generic copies, defaults, nesting, loops, folds, references and independent mutation", len(rows))
}
