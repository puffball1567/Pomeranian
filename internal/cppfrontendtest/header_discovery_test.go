package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendHeaderDiscovery(t *testing.T) {
	catalog := discoverHeaderCatalog(t)
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "kir"}, bytes.NewBufferString(headerDiscoverySource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate string
	count := 0
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
		if f.ForeignCPP != nil {
			count++
		}
	}
	if evaluate == "" || count != 16 {
		t.Fatal("missing discovered native functions", evaluate, count)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::uint64_t x,y;std::uint32_t a,b;while(std::cin>>x>>y>>a>>b){for(auto v:%s(x,y,a,b)){std::cout<<v<<' ';}std::cout<<0<<'\\n';}}", evaluate))...)
	input, want := headerDiscoveryVectors()
	checkMapNativeModes(t, cpp, input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 inputs × 16 observations match independent Go: discovered integer/bool/float calls, target aliases, const-reference input, overloaded calls, void and explicit C linkage")
}
