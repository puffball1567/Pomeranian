package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendUnusedBindings(t *testing.T) {
	source := `function Tick(count:Box<int64>):int64{boxWrite(count,boxRead(count)+1);return boxRead(count);}
function result():int64{let count:Box<int64>=box(0);const first=Tick(count);const flag=true;const text="unused-owned-string-012345678901234567890123456789";const values:Array<string> = [text,text];{let unused=Tick(count);}return boxRead(count);}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	var count int64
	tick := func() int64 { count++; return count }
	_ = tick()
	_ = tick()
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", count), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
