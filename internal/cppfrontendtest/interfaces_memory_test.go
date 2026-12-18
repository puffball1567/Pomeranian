package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendInterfacesResourceCleanup(t *testing.T) {
	source := `interface Operation{run(n:int64):int64;}
function First(n:int64):int64{const p=box(n);const shared=sharedBox(boxRead(p)+1);const w=weakBox(shared);return weakRead(w).value;}
function Second(n:int64):int64{let p=sharedBox(n);const w=weakBox(p);p=null;return n*2+(weakRead(w).ok?99:0);}
function Apply(value:Operation,n:int64):int64{return value.run(n);}
function result():int64{const first:Operation={run:First};const second:Operation={run:Second};return Apply(first,5)+Apply(second,5);}`
	m := interfaceModule(t, source)
	if m.Memory != kir.MemoryHosted {
		t.Fatal("resources in an indirect implementation lost their hosted profile")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<128;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("16\n", 128), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
