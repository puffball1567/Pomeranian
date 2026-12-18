package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendCheckedFixedAccess(t *testing.T) {
	m := standardTextModule(t, checkedFixedFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("checked fixed transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Matrix", func(t *testing.T) { testCheckedFixedMatrix(t, m, cpp) })
	t.Run("Effects", testCheckedFixedEffects)
	t.Run("Freestanding", testCheckedFixedFreestanding)
	t.Run("Rejections", testCheckedFixedOwnershipRejections)
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := checkedFixedCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d raw frontend inputs: valid checked results and normal status-1 rejections", len(cases))
	})
}
func testCheckedFixedMatrix(t *testing.T, m kir.Module, cpp []byte) {
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer := checkedFixedWriterCPP()
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y;std::int64_t index;int flag;while(std::cin>>x>>y>>index>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,index,flag!=0);for(const auto& a:r.%s)WriteValues(a);for(const auto& v:r.%s)WriteValue(v);for(const auto v:r.%s)std::cout<<v<<' ';for(const auto& p:r.%s){WriteValues(p.F0);WriteValue(p.F2);std::cout<<(p.F1!=nullptr)<<' ';}for(const auto v:r.%s)std::cout<<v<<' ';}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "flags"), collectionResultSlot(t, fn.Result, "packets"), collectionResultSlot(t, fn.Result, "packetFlags"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	boundaries := []int64{-1 << 63, -65537, -32769, -129, -128, -1, 0, 1, 2, 3, 127, 128, 255, 256, 257, 258, 65535, 65536, 65537, 1<<31 - 1, 1 << 31, 1 << 32, 1<<32 + 1, 1<<63 - 1}
	rows := nestedStorageInputs()
	for i, row := range rows {
		index, flag := boundaries[i%len(boundaries)], i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], index, boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(checkedFixedExpected(f, row[0], row[1], index, flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve element types × eight index widths: ten complete fixed arrays, nine exact values, eighteen flags, five complete owning records and four record flags match handwritten Go; negative/maximum/wrapping indices, zero extents, defaults and independent snapshots", len(rows))
}
