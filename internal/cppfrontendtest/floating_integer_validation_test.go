package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func floatingIntegerCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{floatingIntegerSource(), false}, {`function result():int64{return tryInteger<int64>(1).value;}`, false}}
	for _, expression := range []string{
		`tryInteger<boolean>(1.0)`, `tryInteger<float64>(1.0)`, `tryInteger<string>(1.0)`,
		`tryInteger<[2]int64>(1.0)`, `tryInteger<{value:int64}>(1.0)`,
		`tryInteger<int64>(null)`, `tryInteger<int64>(true)`, `tryInteger<int64>("1")`,
		`tryInteger<int64>([1.0])`, `tryInteger<int64>()`, `tryInteger<int64>(1.0,2.0)`,
		`tryInteger<int64,float64>(1.0)`, `int64("text")`,
	} {
		cases = append(cases, compilerMemoryCase{`function result():int64{const value=` + expression + `;return 0;}`, true})
	}
	return cases
}

func TestCPPFrontendFloatingIntegerCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, floatingIntegerCompilerCases())
}

func TestCPPFrontendFloatingIntegerRejectsInvalidBoundary(t *testing.T) {
	for _, source := range []string{
		`function Next(count:Box<int64>):float64{boxWrite(count,1);return 0.0;}
function result():int64{const count:Box<int64>=box(0);return tryInteger<int64>(Next(count)).value;}`,
		`function result():int64{return tryInteger<int64>(1.0);}`,
		`function result():int64{const value=tryInteger<uint8>(1.0);const text:string=value.value;return len(text);}`,
		`function result():int64{return int64("text");}`,
		`function Convert<T>(value:float64):boolean{return tryInteger<T>(value).ok;}
function result():int64{return Convert<int64>(1.0)?1:0;}`,
		`function Convert<T extends number>(value:float64):boolean{return tryInteger<T>(value).ok;}
function result():int64{return Convert<int64>(1.0)?1:0;}`,
	} {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid checked conversion/ownership boundary emitted an artifact", err)
		}
	}
}
