package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNestedMaps(t *testing.T) {
	m := standardTextModule(t, nestedMapFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("nested Map transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Values", func(t *testing.T) { testNestedMapValues(t, m, cpp) })
	t.Run("Effects", testNestedMapEffects)
	t.Run("Dependencies", testNestedMapDependencies)
	t.Run("Rejections", testNestedMapRejections)
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := nestedMapCompilerInputs()
		checkFrontendCompilerMemoryCases(t, cases)
		t.Logf("%d raw frontend inputs", len(cases))
	})
}
func testNestedMapValues(t *testing.T, m kir.Module, cpp []byte) {
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString(nestedMapWriterCPP)
	h.WriteString("int main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,flag!=0);std::cout<<r.%s.size()<<' ';for(const auto& p:r.%s)WritePacket(p);for(const auto& rows:r.%s){std::cout<<rows.size()<<' ';for(const auto& row:rows)WriteLeaf(row);}for(const auto& row:r.%s)WriteLeaf(row);for(const auto& tree:r.%s)WriteTree(tree);for(const auto v:r.%s)std::cout<<v<<' ';}", fn.Symbol, collectionResultSlot(t, fn.Result, "packets"), collectionResultSlot(t, fn.Result, "packets"), collectionResultSlot(t, fn.Result, "rows"), collectionResultSlot(t, fn.Result, "leaves"), collectionResultSlot(t, fn.Result, "trees"), collectionResultSlot(t, fn.Result, "flags"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(nestedMapExpected(f, row[0], row[1], flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × twelve value families: five complete Map-owning records, seven full arrays of Maps, nine leaf Maps, two nested Maps and six flags match handwritten Go; generic copies/captures/checked returns, missing defaults, fixed checked access, flatten/filter/map/flatMap/fold/sort, Map-returning callbacks and independent updates", len(rows))
}
