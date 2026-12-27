package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func floatingConstantShapes() []string {
	return []string{
		`const A:[2]float64=[-0.0,0.0];const B:[2]float64=[0.0,-0.0];const OK:boolean=A==B;function result():int64{return OK?42:0;}`,
		`const N:float64=0.0/0.0;const A:{x:float64}={x:N};const OK:boolean=A==A;function result():int64{return !OK&&isNaN(A.x)?42:0;}`,
		`const P:[float32,boolean,float64]=[1.25,true,-0.0];const R:[float64,boolean,float32]=P.toReversed();const V:[1]float32=P.slice(0,1).toArray();function result():int64{return R[1]&&signBit(R[0])&&V[0]==float32(1.25)?42:0;}`,
		`const A:[2]float32=[1.0,2.0];const B:[2]float32=withElement(toReversed(A),0,float32(40));function result():int64{let copy=B;copy[1]=float32(99);return B[0]==float32(40)&&B[1]==float32(1)?42:0;}`,
		`const V:float64=1.25;function Read(x:float64=V):float64{return x;}function result():int64{return Read()==V?42:0;}`,
		`const A:float32=16777216.0;const B:float32=A+float32(1);const C:float32=B-A;const D:float64=9007199254740992.0;const E:float64=(D+1.0)-D;function result():int64{return C==float32(0)&&E==0.0?42:0;}`,
		`const A:float64=true?42.0:1.0/0.0;const B:boolean=true||isNaN(0.0/0.0);function result():int64{return A==42.0&&B?42:0;}`,
		`const N:float64=0.0/0.0;const A:[3]float64=[N,0.0,-0.0];const HAS:boolean=includes(A,0.0);const INDEX:int64=indexOf(A,N);function result():int64{return HAS&&INDEX==-1?42:0;}`,
	}
}
func floatingConstantBadSources() []string {
	return []string{
		`const A:float32=1e100;`,
		`const A:float64=1e999;`,
		`const A:float32=1e-100;`,
		`const A:float64=1e-999;`,
		`const A:float32=float64(1.0);`,
		`const A:float64=float32(1.0)+float64(1.0);`,
		`const A:int64=int64(1.5);`,
		`const A:float64=F();function F():float64{return 1.0;}`,
		`const A:float64=false?F():1.0;function F():float64{return 2.0;}`,
		`const A:boolean=isFinite(1.0);function isFinite(v:float64):boolean{return true;}`,
		`const A:float64=tgamma(4.0);`,
		`const A:float32=B;const B:float32=A;`,
		`const A:[1]float32=[float64(1.0)];`,
		`const A:[1]float64=toSorted([0.0]);`,
		`const A:float32=bitCast<float32>(uint64(0));`,
		`const A:float64=bitCast<float64>([0,0,0,0,0,0,0,0]);`,
	}
}
func TestCPPFrontendFloatingConstantShapes(t *testing.T) {
	for i, source := range floatingConstantShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendFloatingConstantRejections(t *testing.T) {
	for i, source := range floatingConstantBadSources() {
		out, err := generateCPPImport(t, source+`function result():int64{return 0;}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid floating constant accepted", i, err)
		}
	}
}
func TestCPPFrontendFloatingConstantsModules(t *testing.T) {
	files := map[string]string{"settings.kirsrc": `export const P:float32=0.25;export const NEG:float64=-0.0;export const ROW:[2]float32=[P,P*float32(2)];`, "api.kirsrc": `export * from "./settings.kirsrc";`, "main.kirsrc": `import * as config from "./api.kirsrc";const HALF:float32=config.ROW[1];function result():int64{const values=config.ROW;return values[0]==float32(0.25)&&HALF==float32(0.5)&&signBit(config.NEG)?42:0;}`}
	dir := writeSourceModules(t, files)
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendFloatingConstantsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	source, _ := floatingConstantsProgram()
	add(source, false)
	add(floatingConstantsCore, false)
	for _, s := range floatingConstantShapes() {
		add(s, false)
	}
	for _, s := range floatingConstantBadSources() {
		add(s+`function result():int64{return 0;}`, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: %d accepted, %d normal rejections", len(cases), len(cases)-len(floatingConstantBadSources()), len(floatingConstantBadSources()))
}

func TestCPPFrontendFloatingConstantScalarBoundary(t *testing.T) {
	source := `const BYTES:[8]uint8=[0,0,0,0,0,0,0,0];const VALUE:float64=bitCast<float64>(BYTES);function result():int64{return 0;}`
	out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "constant bitCast requires fixed integer or floating scalar values") {
		t.Fatal("byte-array constant cast bypassed scalar folding boundary", err)
	}
}
func TestCPPFrontendConstantBitCastNative(t *testing.T) {
	var source, condition strings.Builder
	for i, typ := range []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"} {
		value := "1"
		if strings.HasPrefix(typ, "int") {
			value = "-1"
		}
		width := 1 << uint(i/2)
		fmt.Fprintf(&source, "const C%d:%s=%s;", i, typ, value)
		if i != 0 {
			condition.WriteString("&&")
		}
		fmt.Fprintf(&condition, "bitCast<%s>(bitCast<[%d]uint8>(C%d))==C%d", typ, width, i, i)
	}
	source.WriteString("function result():int64{return " + condition.String() + "?42:0;}")
	cpp, err := generateCPPImport(t, source.String(), sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
