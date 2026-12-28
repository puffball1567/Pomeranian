package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const staticAssertionsSource = `type Packet={a:uint8,count:int64};
function Evaluate(x:int64):int64{
 staticAssert(sizeOf<int64>()==8);
 staticAssert(sizeOf<[4]uint16>()==8 && alignOf<Packet>()>=alignOf<int64>());
 staticAssert(offsetOf<Packet>(count)>=sizeOf<uint8>());
 staticAssert(uint8(255)+uint8(1)==256);
 staticAssert(uint8(uint8(255)+uint8(1))==uint8(0));
 staticAssert(!false && (3*4-2)==10);
 const valid=staticAssert(sizeOf<Packet>()>=sizeOf<int64>());
 return x+(valid?1:0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStaticAssertionsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, staticAssertionsSource, func(x int64) int64 { return x + 1 })
}

func TestCPPFrontendStaticAssertionsRejections(t *testing.T) {
	for _, body := range []string{`staticAssert(1);`, `staticAssert();`, `staticAssert(true,false);`, `const v=true;staticAssert(v);`, `staticAssert(Check());`, `staticAssert(4/2==2);`, `staticAssert((1<<2)==4);`} {
		out, d, e := invoke(t, buildFrontend(t), `function Check():boolean{return true;}function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid compile-time assertion: %s", body)
		}
	}
}

func TestCPPFrontendStaticAssertionsCompileFailure(t *testing.T) {
	for _, source := range []string{
		`function result():int64{staticAssert(sizeOf<int64>()==1);return 0;}`,
		`function result():int64{if(false){staticAssert(false);}return 0;}`,
		`function Unused():void{staticAssert(false);}function result():int64{return 0;}`,
	} {
		data, d, e := invoke(t, buildFrontend(t), source)
		if e != nil {
			t.Fatalf("frontend: %v %s", e, d)
		}
		m, e := kir.Decode(data)
		if e != nil {
			t.Fatal(e)
		}
		cpp, e := kir.EmitExecutable(m, kir.BackendCPP)
		if e != nil {
			t.Fatal(e)
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "assertion.cpp")
		if e := os.WriteFile(path, cpp, 0600); e != nil {
			t.Fatal(e)
		}
		out, e := exec.Command("clang++", "-std=c++20", "-c", path, "-o", filepath.Join(dir, "assertion.o")).CombinedOutput()
		if e == nil || !strings.Contains(string(out), "KIR static assertion failed") {
			t.Fatalf("missing target compile failure: %v %s", e, out)
		}
	}
}
