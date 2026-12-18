package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testCheckedFixedFreestanding(t *testing.T) {
	const source = `function Probe(i:int64):{ok:boolean,value:[2]int64}{const input:[2]int64=[20,22];return arrayWrite(input,i,arrayRead(input,i).value+1);}function result():int64{const input:[2]int64=[20,22];return arrayRead(input,0).value+arrayRead(input,1).value;}`
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 4, FreestandingMaxRecordFields: 4}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory == kir.MemoryHosted {
		t.Fatal("fixed checked access acquired hosted policy")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"#include <vector>", "#include <memory>", ".reserve(", ".push_back("} {
		if strings.Contains(string(cpp), term) {
			t.Fatal("fixed scalar access acquired owning runtime", term)
		}
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Probe" {
			symbol = f.Symbol
		}
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t i;while(std::cin>>i){const auto r=%s(i);std::cout<<r.F0<<' '<<r.F1[0]<<' '<<r.F1[1]<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, i := range []int64{-1 << 63, -1, 0, 1, 2, 1<<63 - 1} {
		fmt.Fprintln(&input, i)
		xs := []int64{20, 22}
		ok, v := handwrittenCheckedFixedRead(xs, uint64(i))
		_, changed := handwrittenCheckedFixedWrite(xs, uint64(i), v+1)
		fmt.Fprintln(&want, boolDigit(ok), changed[0], changed[1])
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("freestanding scalar KIR retains fixed storage and no hosted/vector runtime; all boundary inputs return ordinary values")
}
