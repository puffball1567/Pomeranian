package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMixedConcat(t *testing.T) {
	m := standardTextModule(t, mixedConcatFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable mixed concat transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Matrix", func(t *testing.T) { testMixedConcatMatrix(t, m, cpp) })
	t.Run("Effects", testMixedConcatEffects)
	t.Run("Rejections", func(t *testing.T) {
		for _, source := range mixedConcatOwnershipRejections() {
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
			if err == nil || len(out) != 0 {
				t.Fatal("mixed concat hid conflicting owner use", err)
			}
		}
	})
	t.Run("Freestanding", func(t *testing.T) {
		for _, f := range collectionFixtures() {
			source := `function result():int64{const fixed:[0]` + f.name + `=[];const values:Array<` + f.name + `>=[];return len(concat(fixed,values));}`
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
			if err == nil || len(out) != 0 {
				t.Fatal("owning result escaped freestanding profile", f.name, err)
			}
		}
	})
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := mixedConcatCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d accepted/rejected raw frontend inputs", len(cases))
	})
}
func testMixedConcatMatrix(t *testing.T, m kir.Module, cpp []byte) {
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto result=%s(x,y);for(const auto& row:result.%s)WriteValues(row);std::cout<<result.%s.size()<<' ';for(const auto& row:result.%s)WriteValues(row);std::cout<<result.%s.size()<<' ';for(const auto& p:result.%s){WriteValues(p.F0);WriteValue(p.F1);}}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "nested"), collectionResultSlot(t, fn.Result, "nested"), collectionResultSlot(t, fn.Result, "packets"), collectionResultSlot(t, fn.Result, "packets"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			want.WriteString(mixedConcatExpected(f, row[0], row[1]))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve types: eleven complete arrays, four nested arrays and three owning records match handwritten Go; floating payload/string bytes and independent copies retained", len(rows))
}
