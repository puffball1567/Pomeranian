package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendAggregateGenerics(t *testing.T) {
	if !t.Run("Syntax", testAggregateGenericSyntax) {
		return
	}
	if !t.Run("Transport", testAggregateGenericTransport) {
		return
	}
	ok := t.Run("Matrix", testAggregateGenericMatrix)
	ok = t.Run("Effects", testAggregateGenericEffects) && ok
	if ok {
		t.Run("CompilerMemory", testAggregateGenericMemory)
	}
}

func testAggregateGenericTransport(t *testing.T) {
	m := standardTextModule(t, aggregateGenericFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable aggregate/default transport or frontend tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}

func testAggregateGenericMatrix(t *testing.T) {
	m := standardTextModule(t, aggregateGenericFiles(), "main.kirsrc", sourcecompiler.Options{})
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
	h.WriteString("int main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,flag!=0);", fn.Symbol)
		for _, field := range []string{"values", "flags"} {
			slot, _, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal("missing aggregate result", field)
			}
			fmt.Fprintf(&h, "for(auto v:r.F%d)WriteValue(v);", slot)
		}
		h.WriteString("}")
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	rows := genericUpdateInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(aggregateGenericExpected(f, row[0], row[1], flag))
		}
		fmt.Fprintln(&want, 42)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve types: twenty-three full values and four equality flags per type match handwritten Go, including symbolic composite forwarding, chained record defaults, owning arrays, callbacks and independent copies", len(rows))
}
