package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendFloatingMathCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{floatingMathSource, false}}
	for _, expr := range []string{
		`abs(1)`, `floor({value:1})`, `ceil("1")`, `trunc([1.0])`, `round()`, `round(1.0,2.0)`,
		`abs<float64>(1.0)`, `min<float64>(1.0)`, `max<int64>(1)`,
		`min(float32(1.0),float64(2.0))`, `max(int64(1),1.0)`, `min(true,false)`,
		`min()`, `max()`, `min(float32(1.0),1e39)`, `max(float64(1.0),1e-999)`,
	} {
		cases = append(cases, compilerMemoryCase{`function result():int64{const value=` + expr + `;return 0;}`, true})
	}
	cases = append(cases, compilerMemoryCase{`const X:float64=min(1.0,2.0);function result():float64{return X;}`, false},
		compilerMemoryCase{`const X:float64=round(1.5);function result():float64{return X;}`, false})
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected compiler inputs", len(cases))
}

func TestCPPFrontendFloatingMathBindingAndRejections(t *testing.T) {
	source := `function abs(value:int64):int64{return value+1;}
function result():int64{const floor=(x:int64):int64=>x+2;return abs(3)+floor(3);}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "9\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	for _, source := range []string{
		`function Tick(count:Box<int64>):float64{boxWrite(count,1);return 1.0;}
function result():float64{const count:Box<int64>=box(0);return floor(Tick(count));}`,
		`function Tick(count:Box<int64>):float64{boxWrite(count,1);return 1.0;}
function result():float64{const count:Box<int64>=box(0);return min(0.0,Tick(count));}`,
		`function result():string{return round(float64(1.0));}`,
		`function result():int64{const value:string=min(1.0,2.0);return len(value);}`,
	} {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid math type/ownership emitted an artifact", err)
		}
	}
}
