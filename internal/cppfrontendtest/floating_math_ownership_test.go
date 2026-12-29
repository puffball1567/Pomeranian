package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

const floatingMathOwnerHelpers = `
function Tick(value:Box<int64>):float64{boxWrite(value,boxRead(value)+1);return float64(boxRead(value));}
function Drop(value:Box<int64>):float64{let taken=value;return float64(boxRead(taken));}
function Pair(left:Box<int64>,right:Box<int64>):float64{boxWrite(left,1);return float64(boxRead(right));}
`

func TestCPPFrontendFloatingMathOwnershipSequencing(t *testing.T) {
	source := floatingMathOwnerHelpers + `
function Last():float64{let owner:Box<int64>=box(9);return min(float64(boxRead(owner)),Drop(owner));}
function First():float64{let owner:Box<int64>=box(9);return max(Drop(owner),2.0);}
function Nested():float64{let owner:Box<int64>=box(0);return min(min(Tick(owner),Tick(owner)),Tick(owner));}
function result():int64{return tryInteger<int64>(Last()+First()+Nested()).value;}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	var owner float64
	tick := func() float64 { owner++; return owner }
	last, first := min(float64(9), 9), max(float64(9), 2)
	nested := min(min(tick(), tick()), tick())
	checkMapNativeModes(t, cpp, "", fmt.Sprintln(int64(last+first+nested)), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	for _, body := range []string{
		`let owner:Box<int64>=box(9);return min(Drop(owner),float64(boxRead(owner)));`,
		`let owner:Box<int64>=box(9);return max(Drop(owner),Drop(owner));`,
		`let owner:Box<int64>=box(9);return min(Pair(owner,owner),0.0);`,
		`let owner:Box<int64>=box(9);return min(Tick(owner),Tick(owner))+Tick(owner);`,
		`let owner:Box<int64>=box(9);const view=boxRef(owner);return min(Tick(owner),0.0);`,
		`const owner:Box<int64>=box(9);return min(Tick(owner),Tick(owner));`,
	} {
		out, err := generateCPPImport(t, floatingMathOwnerHelpers+`function result():float64{`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid ownership escaped staged extrema", body, err)
		}
	}
}
