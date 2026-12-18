package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendNumericWorkers(t *testing.T) {
	ok := t.Run("Inputs", testNumericWorkerInputs)
	for _, g := range []struct {
		name string
		run  func(*testing.T)
	}{{"TaskBoundary", TestCPPFrontendTasksRejections}, {"NativeBoundary", TestCPPFrontendTasksNativeWorkerBoundary}, {"ChannelBoundary", TestCPPFrontendChannelsRejections}, {"FloatingBoundary", testFloatingConcurrencyInputs}} {
		ok = t.Run(g.name, g.run) && ok
	}
	ok = t.Run("Matrix", testNumericWorkerMatrix) && ok
	ok = t.Run("Library", testNumericWorkerLibrary) && ok
	ok = t.Run("Allocation", testNumericWorkerAllocation) && ok
	ok = t.Run("Example", func(t *testing.T) {
		b, err := os.ReadFile("../../examples/numeric-workers.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(b)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"}, "-pthread", "-fsanitize=float-cast-overflow")
	}) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, numericWorkerCompilerCases(t)) })
	}
}
func testNumericWorkerMatrix(t *testing.T) {
	m := standardTextModule(t, numericWorkerFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("numeric worker transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Run" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("numeric adapter missing")
	}
	h := fmt.Sprintf(`
#include <iostream>
int main(){std::uint64_t a,x,y;std::uint32_t b;while(std::cin>>a>>b>>x>>y){for(auto v:%s(a,b,x,y)){std::cout<<v<<' ';}std::cout<<0<<'\n';}}`, symbol)
	input, want := numericWorkerVectors(false)
	checkMapNativeModes(t, append(cpp, []byte(h)...), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread", "-fsanitize=float-cast-overflow")
	t.Logf("%d inputs × %d complete numeric results plus four protocol checks; five float operations, both widths, every integer conversion pair and eight integer arithmetic families", len(numericWorkerInputs()), numericWorkerFields)
}
