package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendSymbolicReferences(t *testing.T) {
	if !t.Run("Transport", testSymbolicReferenceTransport) {
		return
	}
	ok := t.Run("Matrix", testSymbolicReferenceMatrix)
	ok = t.Run("Effects", testSymbolicReferenceEffects) && ok
	if ok {
		t.Run("CompilerMemory", testSymbolicReferenceMemory)
	}
}
func testSymbolicReferenceTransport(t *testing.T) {
	m := standardTextModule(t, symbolicReferenceFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable callback transport/private tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}
func testSymbolicReferenceMatrix(t *testing.T) {
	m := standardTextModule(t, symbolicReferenceFiles(), "main.kirsrc", sourcecompiler.Options{})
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
	for i, f := range collectionFixtures() {
		fmt.Fprintf(&h, "for(auto v:%s(x,y,flag!=0))WriteValue(v);", functions["Run"+f.name].Symbol)
		if i < 8 {
			fmt.Fprintf(&h, "for(auto v:%s(x,y,flag!=0))WriteValue(v);", functions["Numeric"+f.name].Symbol)
		}
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := genericUpdateInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for j, f := range collectionFixtures() {
			want.WriteString(symbolicReferenceExpected(f, row[0], row[1], flag))
			if j < 8 {
				want.WriteString(symbolicReferenceNumericExpected(f, row[0], row[1], flag))
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve types: twenty-four complete values per type plus four arithmetic values for each of eight integer widths match handwritten Go across scoped references, signed/unsigned constraint forwarding, wrapping arithmetic, nested/fixed/dynamic callback slots, defaults, imports and independent copies", len(rows))
}
