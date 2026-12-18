package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendPhantomContainerPolicies(t *testing.T) {
	for _, c := range []struct{ name, source, header string }{
		{"string", `function Ghost<P>():int64{return 42;}function result():int64{return Ghost<string>();}`, "#include <string>"},
		{"array", `function Ghost<P>():int64{return 42;}function result():int64{return Ghost<Array<int64>>();}`, "#include <vector>"},
		{"map", `function Ghost<P>():int64{return 42;}function result():int64{return Ghost<Map<int64,int64>>();}`, "#include <unordered_map>"},
		{"record_map_reference", `function Ghost<P>():int64{return 42;}function result():int64{const fn:()=>int64=Ghost<{lookup:Map<int64,int64>}>;return fn();}`, "#include <unordered_map>"},
		{"nested_index", `function Ghost<P>():int64{return 0;}function result():int64{let grid:[1][1]int64=[[42]];grid[0][Ghost<Array<int64>>()]=42;return grid[0][0];}`, "#include <vector>"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := floatingClassificationModule(t, c.source)
			if m.Memory != kir.MemoryHosted {
				t.Fatal("phantom allocating type lost hosted policy", c.name)
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(cpp), c.header) {
				t.Fatal("phantom type lost native declaration", c.header)
			}
			h := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}", m.Entry)
			checkMapNativeModes(t, append(cpp, []byte(h)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
		})
	}
}
