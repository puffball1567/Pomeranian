package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendModuleArrows(t *testing.T) {
	m := standardTextModule(t, moduleArrowFiles(), "main.kirsrc", sourcecompiler.Options{})
	encoded, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("module arrow KIR roundtrip", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, ok := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	if !ok {
		t.Fatal("missing value writer")
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x=0,y=0;int flag=0;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,flag!=0);for(const auto& row:r.%s)WriteValues(row);for(const auto& v:r.%s)WriteValue(v);WriteValue(r.%s);}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "scalars"), collectionResultSlot(t, fn.Result, "equal"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for i, pair := range taskDataInputs() {
		flag := i%2 == 0
		fmt.Fprintln(&input, pair.x, pair.y, boolDigit(flag))
		for _, f := range collectionFixtures() {
			moduleArrowExpected(&want, f, pair.x, pair.y, flag)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("64 input pairs × twelve scalar families: four complete owning arrays, twelve complete scalar values and equality per family match handwritten Go; module generic arrows, default exports, recursive calls, defaults, function references, captures and snapshot isolation")
}
