package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendTaskData(t *testing.T) {
	ok := t.Run("Inputs", testTaskDataInputs)
	for _, g := range []struct {
		name string
		run  func(*testing.T)
	}{{"TasksBoundary", TestCPPFrontendTasksRejections}, {"NativeBoundary", TestCPPFrontendTasksNativeWorkerBoundary}, {"ChannelsBoundary", TestCPPFrontendChannelsRejections}, {"NumericBoundary", testNumericWorkerInputs}, {"FloatingBoundary", testFloatingConcurrencyInputs}} {
		ok = t.Run(g.name, g.run) && ok
	}
	ok = t.Run("Matrix", testTaskDataMatrix) && ok
	ok = t.Run("Library", testTaskDataLibrary) && ok
	ok = t.Run("Lifetime", testTaskDataLifetime) && ok
	ok = t.Run("Allocation", testTaskDataAllocation) && ok
	ok = t.Run("Profile", testTaskDataProfile) && ok
	ok = t.Run("Example", func(t *testing.T) {
		b, err := os.ReadFile("../../examples/task-data.kirsrc")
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
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, taskDataCompilerCases(t)) })
	}
}
func testTaskDataMatrix(t *testing.T) {
	m := standardTextModule(t, taskDataFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("task data transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	modes := 0
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		if len(f.Parameters) == 2 && f.Parameters[0].Type == kir.TaskType(f.Parameters[1].Type) {
			if f.Parameters[0].Ownership != kir.OwnershipValue {
				t.Fatal("task data rebinding mode", f.Name)
			}
			modes++
		}
	}
	if modes != 11 {
		t.Fatal("task data rebinding coverage", modes)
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
	input, want := taskDataVectors()
	checkMapNativeModes(t, append(cpp, h.Bytes()...), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	t.Logf("%d inputs × 11 scalar leaf families × 32 observations: array/record arguments/results, snapshots, repeated joins, copy isolation, rebinding, selection and empty handles", len(taskDataInputs()))
}
