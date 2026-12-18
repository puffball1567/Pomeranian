package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendArrayReads(t *testing.T) {
	m := standardTextModule(t, arrayReadFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	t.Run("Matrix", func(t *testing.T) {
		writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
		var h, input, want strings.Builder
		h.WriteString(writer)
		h.WriteString("int main(){std::uint64_t x,y;std::uint32_t n;int flag;while(std::cin>>x>>y>>n>>flag){")
		for _, f := range collectionFixtures() {
			fn := functions["Run"+f.name]
			fmt.Fprintf(&h, "{const auto result=%s(x,y,n,flag!=0);for(const auto& row:result.%s)for(auto v:row)WriteValue(v);for(const auto& values:result.%s)WriteValues(values);}", fn.Symbol, collectionResultSlot(t, fn.Result, "fixed"), collectionResultSlot(t, fn.Result, "dynamic"))
		}
		h.WriteString("std::cout<<'\\n';}}")
		rows := nestedStorageInputs()
		for i, row := range rows {
			n, flag := uint32(i%4), i%2 == 0
			fmt.Fprintln(&input, row[0], row[1], n, boolDigit(flag))
			for _, f := range collectionFixtures() {
				want.WriteString(arrayReadExpected(f, row[0], row[1], n, flag))
			}
			want.WriteByte('\n')
		}
		checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
		t.Logf("%d pairs × twelve types: eight complete fixed arrays and six full owning arrays match handwritten Go across stable paths, calls, temporary record fields, checked indices, conditional roots, loops and exact floating/string representations", len(rows))
	})
	t.Run("Effects", testArrayReadEffects)
	t.Run("Allocations", testArrayReadAllocations)
}
