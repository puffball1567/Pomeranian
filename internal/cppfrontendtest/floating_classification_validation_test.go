package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendFloatingClassificationBindingAndRejections(t *testing.T) {
	// Builtin recognition must not override normal function/local resolution.
	source := `function isFinite(x:int64):int64{return x+1;}
function result():int64{const isNaN=(x:int64):int64=>x+2;return isFinite(3)+isNaN(3);}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "9\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	for _, bad := range []string{
		`function result():boolean{return isFinite<float64>(1.0);}`,
		`function result():boolean{return isNaN<int64>(1.0);}`,
		`function result():string{return isFinite(1.0);}`,
		// Predicate lowering must not hide a mutable borrow of a const owner.
		`function Tick(count:Box<int64>):float64{boxWrite(count,1);return 0.0;}
function result():boolean{const count:Box<int64>=box(0);return isFinite(Tick(count));}`,
	} {
		out, err := generateCPPImport(t, bad, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid classification/source ownership emitted an artifact", err)
		}
	}
}
