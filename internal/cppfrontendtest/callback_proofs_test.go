package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendCallbackProofs(t *testing.T) {
	m := standardTextModule(t, callbackProofFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable callback-proof transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Matrix", func(t *testing.T) { testCallbackProofMatrix(t, m, cpp) })
	t.Run("Effects", testCallbackProofEffects)
	t.Run("Rejections", testCallbackProofRejections)
	t.Run("CompilerMemory", testCallbackProofCompilerMemory)
}

func testCallbackProofMatrix(t *testing.T, m kir.Module, cpp []byte) {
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
		fmt.Fprintf(&h, "{const auto result=%s(x,y,flag!=0);if(result.%s!=result.%s)return 3;for(const auto& row:result.%s)WriteValues(row);for(const auto& v:result.%s)WriteValue(v);for(const auto v:result.%s)std::cout<<v<<' ';}", fn.Symbol, collectionResultSlot(t, fn.Result, "original"), collectionResultSlot(t, fn.Result, "copied"), collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "metrics"))
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(callbackProofExpected(f, row[0], row[1], flag))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	if !t.Failed() {
		t.Logf("%d pairs × twelve types: eleven complete arrays, six scalar values and five metrics match handwritten Go across immutable aliases, conditional/coalesced pointers, nested captures and collection algorithms; exact floating/string representations and original/copied pointer identity retained", len(rows))
	}
}
