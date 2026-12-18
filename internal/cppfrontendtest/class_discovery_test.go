package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendClassDiscovery(t *testing.T) {
	catalog := classDiscoveryCatalog(t)
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir"}, bytes.NewBufferString(classDiscoverySource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate string
	operations := map[string]int{}
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
		if f.ForeignCPP != nil {
			operations[f.ForeignCPP.ObjectOperation]++
		}
	}
	if evaluate == "" || operations["constructor"] != 2 || operations["const-method"] != 2 || operations["method"] != 3 || operations[""] != 5 {
		t.Fatal("missing class operations", operations)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){for(auto v:%s(x,y)){std::cout<<v<<' ';}std::cout<<0<<'\\n';}}", evaluate))...)
	input, want := classDiscoveryVectors()
	checkMapNativeModes(t, cpp, input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 inputs × 16 observations: constructors, exact const/mutable overloads, copied scalar arguments, ownership transfers/replacements and balanced automatic native resource cleanup")
}
