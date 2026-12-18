package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendFloatingConcurrency(t *testing.T) {
	ok := t.Run("Inputs", testFloatingConcurrencyInputs)
	for _, g := range []struct {
		name string
		run  func(*testing.T)
	}{{"TasksRejections", TestCPPFrontendTasksRejections}, {"ChannelsRejections", TestCPPFrontendChannelsRejections}, {"NativeBoundary", TestCPPFrontendTasksNativeWorkerBoundary}, {"OwnerInputs", testFloatingOwnerInputs}} {
		ok = t.Run(g.name, g.run) && ok
	}
	ok = t.Run("Matrix", testFloatingConcurrencyMatrix) && ok
	ok = t.Run("Library", testFloatingConcurrencyLibrary) && ok
	ok = t.Run("Lifetime", testFloatingConcurrencyLifetime) && ok
	ok = t.Run("Allocation", testFloatingConcurrencyAllocation) && ok
	ok = t.Run("Profile", testFloatingConcurrencyProfile) && ok
	if ok {
		t.Run("CompilerMemory", func(t *testing.T) { checkFrontendModuleMemoryCases(t, floatingConcurrencyCompilerCases(t)) })
	}
}
func testFloatingConcurrencyMatrix(t *testing.T) {
	m := standardTextModule(t, floatingConcurrencyFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("communication transport", err)
	}
	symbols := map[string]string{}
	modes := map[string]kir.OwnershipMode{}
	for _, f := range kir.InferOwnership(m).Functions {
		symbols[f.Name] = f.Symbol
		for _, name := range []string{"Copy64", "Copy32", "Rebind64", "Rebind32"} {
			if strings.HasSuffix(f.Name, "_"+name) {
				modes[name] = f.Parameters[0].Ownership
			}
		}
	}
	if modes["Copy64"] != kir.OwnershipBorrow || modes["Copy32"] != kir.OwnershipBorrow || modes["Rebind64"] != kir.OwnershipValue || modes["Rebind32"] != kir.OwnershipValue {
		t.Fatal("task alias/rebinding modes", modes)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if symbols["Wide"] == "" || symbols["Narrow"] == "" {
		t.Fatal("missing matrix adapters")
	}
	h := fmt.Sprintf(`
#include <iostream>
int main(){std::uint64_t a,b;std::uint32_t x,y;std::int64_t n;bool flag;while(std::cin>>a>>b>>x>>y>>n>>flag){for(auto v:%s(a,b,n,flag)){std::cout<<v<<' ';}for(auto v:%s(x,y,n,flag)){std::cout<<v<<' ';}std::cout<<0<<'\n';}}`, symbols["Wide"], symbols["Narrow"])
	input, want := floatingConcurrencyVectors(false)
	checkMapNativeModes(t, append(cpp, []byte(h)...), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	t.Logf("%d inputs: 30 observations per float width, raw task/FIFO payloads and Go goroutine/channel results", len(floatingConcurrencyInputs()))
}
