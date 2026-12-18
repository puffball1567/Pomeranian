package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendChannelData(t *testing.T) {
	ok := t.Run("Inputs", testChannelDataInputs)
	for _, g := range []struct {
		name string
		run  func(*testing.T)
	}{
		{"Matrix", testChannelDataMatrix}, {"Library", testChannelDataLibrary},
		{"Allocation", testChannelDataAllocation}, {"Profile", testChannelDataProfile},
		{"CloseWaiters", testChannelDataWaiters}, {"EmptyShapes", testChannelDataEmptyShapes},
		{"ChannelBoundary", TestCPPFrontendChannelsRejections},
		{"WorkerBoundary", TestCPPFrontendChannelsWorkerBoundary},
		{"TaskBoundary", testTaskDataInputs},
		{"FloatingBoundary", testFloatingConcurrencyInputs},
		{"NumericBoundary", testNumericWorkerInputs},
	} {
		ok = t.Run(g.name, g.run) && ok
	}
	ok = t.Run("Example", func(t *testing.T) {
		b, err := os.ReadFile("../../examples/channel-data.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(b)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-pthread")
	}) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, channelDataCompilerCases(t)) })
	}
}

func testChannelDataMatrix(t *testing.T) {
	m := standardTextModule(t, channelDataFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("channel data transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h bytes.Buffer
	h.WriteString("\n#include <iostream>\nint main(){std::uint64_t x,y;std::uint32_t a,b;while(std::cin>>x>>y>>a>>b){\n")
	for i := 0; i < 11; i++ {
		name := fmt.Sprintf("Family%d", i)
		if symbols[name] == "" {
			t.Fatal("missing family", name)
		}
		args := "x,y"
		if i == 9 {
			args = "a,b"
		}
		fmt.Fprintf(&h, "for(auto v:%s(%s)){std::cout<<v<<' ';}\n", symbols[name], args)
	}
	h.WriteString("std::cout<<0<<'\\n';}}")
	input, want := channelDataVectors()
	checkMapNativeModes(t, append(cpp, h.Bytes()...), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	t.Logf("%d inputs × 11 scalar leaf families × 32 observations: FIFO arrays/records, ring wrap, copied send/result values, alias lifetime, close/drain and empty defaults", len(taskDataInputs()))
}
