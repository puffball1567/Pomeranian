package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendPartialTypes(t *testing.T) {
	m := standardTextModule(t, partialTypesFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("partial type inference KIR transport", err)
	}
	for _, tag := range []string{"rest-array", "argument-spread", "checked-value"} {
		if bytes.Contains(b, []byte(tag)) {
			t.Fatal("frontend-only fixed rest marker escaped", tag)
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
		fmt.Fprintf(&h, "{const auto r=%s(x,y);for(const auto& row:r.%s)WriteValues(row);for(const auto& v:r.%s)WriteValue(v);for(auto v:r.%s)WriteValue(v);}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "metrics"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, v := range taskDataInputs() {
		fmt.Fprintln(&input, v.x, v.y)
		for _, f := range collectionFixtures() {
			partialTypesExpected(&want, f, v.x, v.y)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("64 pairs × twelve families: six complete arrays, eight values and two metrics match handwritten partial-generic Go functions; direct/rest/static/instance/arrow calls, typed/bound references, contextual callbacks, source diamonds, forwarding and preserved complete defaults")
}
