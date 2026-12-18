package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericCollections(t *testing.T) {
	if !t.Run("Transport", testGenericCollectionTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericCollectionMatrix)
	ok = t.Run("Effects", testGenericCollectionEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericCollectionMemory)
	}
}
func testGenericCollectionTransport(t *testing.T) {
	m := standardTextModule(t, genericCollectionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable collection transport/private tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}
func collectionResultSlot(t *testing.T, typ kir.Type, name string) string {
	t.Helper()
	i, _, ok := kir.RecordFieldInfo(typ, name)
	if !ok {
		t.Fatal("missing collection result field", name)
	}
	return fmt.Sprintf("F%d", i)
}
func testGenericCollectionMatrix(t *testing.T) {
	m := standardTextModule(t, genericCollectionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
	for i, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,n,flag!=0);", fn.Symbol)
		for _, name := range genericCollectionArrays {
			fmt.Fprintf(&h, "WriteValues(r.%s);", collectionResultSlot(t, fn.Result, name))
		}
		for _, name := range []string{"scalars", "pair", "metrics"} {
			fmt.Fprintf(&h, "for(auto v:r.%s)WriteValue(v);", collectionResultSlot(t, fn.Result, name))
		}
		fmt.Fprintf(&h, "for(auto v:%s(x,y,n))WriteValue(v);", functions["Find"+f.name].Symbol)
		if i < 8 {
			fmt.Fprintf(&h, "WriteValues(%s(x,y,n));for(auto v:%s(x,y))WriteValue(v);", functions["Keys"+f.name].Symbol, functions["FixedKeys"+f.name].Symbol)
		}
		if i < 4 {
			fmt.Fprintf(&h, "WriteValues(%s(x,y,n));for(auto v:%s(x,y))WriteValue(v);", functions["Sorted"+f.name].Symbol, functions["FixedSorted"+f.name].Symbol)
		}
		h.WriteByte('}')
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := genericUpdateInputs()
	for i, row := range rows {
		n, flag := i%5, i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], n, boolDigit(flag))
		for j, f := range collectionFixtures() {
			want.WriteString(genericCollectionExpected(f, row[0], row[1], n, flag))
			if j < 8 {
				want.WriteString(genericCollectionSortExpected(f, row[0], row[1], n))
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve types and lengths 0..4: seven complete arrays, twelve copied/fold/find values and eight metrics per type match handwritten Go; eight integer key sorts and four signed comparator sorts check fixed/dynamic outputs", len(rows))
}
