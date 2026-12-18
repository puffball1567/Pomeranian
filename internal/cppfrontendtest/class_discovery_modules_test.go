package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendClassDiscoveryModules(t *testing.T) {
	catalog := classDiscoveryCatalog(t)
	files := map[string]string{
		"worker.kirsrc": strings.Replace(classDiscoverySource, "function Evaluate", "export function Evaluate", 1),
		"main.kirsrc":   `import {Evaluate as Work} from "./worker.kirsrc";function Evaluate(x:uint64,y:uint64):[16]uint64{return Work(x,y);}function result():int64{return int64(Evaluate(20,21)[1])+1;}`,
	}
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" {
		t.Fatal("missing module evaluator")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::uint64_t x,y;while(std::cin>>x>>y){for(auto v:%s(x,y)){std::cout<<v<<' ';}std::cout<<0<<'\\n';}}", evaluate))...)
	input, want := classDiscoveryVectors()
	checkMapNativeModes(t, cpp, input, want, []string{"O2", "asan", "valgrind"}, "-Itestdata")
}
