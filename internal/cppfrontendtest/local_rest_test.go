package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendLocalRest(t *testing.T) {
	m := standardTextModule(t, localRestFiles(), "main.kirsrc", sourcecompiler.Options{})
	b, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("local rest transport", err)
	}
	for _, tag := range []string{"local-function-ref", "rest-array", "argument-spread", "array-spread", "bound-capture"} {
		if bytes.Contains(b, []byte(tag)) {
			t.Fatal("frontend-only rest/capture marker escaped", tag)
		}
	}
	cpp, err := kir.EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range n.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x=0,y=0;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y);for(const auto& row:r.%s)WriteValues(row);for(auto v:r.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "metrics"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, v := range taskDataInputs() {
		fmt.Fprintln(&input, v.x, v.y)
		for _, f := range collectionFixtures() {
			localRestExpected(&want, f, v.x, v.y)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("64 input pairs × twelve families: twelve complete owning arrays and three metrics per family match handwritten Go; capture-free/captured local rest, one/two captures, omitted defaults, immediate/saved/aliased/optional calls, nested captures, shadowing and independent copies")
}
