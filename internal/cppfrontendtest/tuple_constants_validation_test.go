package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func tupleConstantShapes() []string {
	return []string{
		`const A:[int64,boolean]=[42,true];const B:[boolean,int64]=A.toReversed();const N:int64=len(B);function result():int64{return B[N-1];}`,
		`const E:[]=[];const A:[0]int64=E.toArray<int64>();const N:int64=E.length+len(A);function result():int64{return 42+N;}`,
		`const A:[int64,int64]=[20,22];const V:[2]int64=A.toArray();const B:[int64,int64]=[...V];function result():int64{return B[0+0]+B[1+0];}`,
		`const A:[int64,boolean]=[42,true];const B:[]=(false?A:A).slice(9,-9);function result():int64{return len(B)+42;}`,
		`const A:[int64,boolean]=[40,true];const B:[int64,boolean]=A.withElement(1-1,42);function result():int64{return B[1]?B[0]:0;}`,
		`const A:[int64,int64]=[40,2];const B:[int64,int64]=true?A.toReversed():[1,2];type Row=[len(B)]int64;function result():int64{const values:Row=[B[0],B[1]];return values[0]+values[1];}`,
		`const A:[string,[2]int64]=["a\0\xff",[20,22]];const B:[[2]int64,string]=A.toReversed();function result():int64{return B[0][0]+B[0][1];}`,
		`const N:uint8=255;function result():int64{let pair:[int64,boolean]=[40,true];pair[int64(uint8(N+1))]=42;return pair[false?(1/0):0];}`,
	}
}
func tupleConstantBadSources() []string {
	return []string{
		`const INPUT:[int64,int64]=[1,2];function slice(this:[int64,int64],start:int64,end:int64):[int64,int64]{return this;}type Buffer=[len(INPUT.slice(0,1))]int64;function result():int64{const data:Buffer=[42];return data[0];}`,
		`const INPUT:[int64,int64]=[1,2];function slice(this:[int64,int64],start:int64,end:int64):[int64,int64]{return this;}type Buffer=[true?1:len(INPUT.slice(0,1))]int64;function result():int64{const data:Buffer=[42];return data[0];}`,
		`function F():int64{return 0;}function result():int64{const p:[int64,]=[42];return p[true?0:F()];}`,
		`function result(i:int64=0):int64{const p:[int64,]=[42];return p[0+i];}`,
		`function result():int64{const i=0;const p:[int64,]=[42];return p[i];}`,
		`function result():int64{const p:[int64,]=[42];return p[1/0];}`,
		`function result():int64{const p:[int64,]=[42];return p[1+1];}`,
		`function result():int64{const p:[int64,]=[42];const q=p.slice(1/0);return 0;}`,
		`function F():int64{return 0;}function result():int64{const p:[int64,]=[42];const q=p.withElement(false?F():0,1);return 0;}`,
		`function F():int64{return 0;}const A:[int64,]=[F()];function result():int64{return 0;}`,
		`function toReversed(this:[int64,]):[int64,]{return this;}const BASE:[int64,]=[42];const A:[int64,]=BASE.toReversed();function result():int64{return 0;}`,
		`const A:[int64,]=B.toReversed();const B:[int64,]=A;function result():int64{return 0;}`,
		`const A:[int64,]=[1];const B:[int64,]=A.slice(0,0);function result():int64{return 0;}`,
		`const A:[int64,]=[1];const B:[int64,]=A.withElement(1-1,true);function result():int64{return 0;}`,
	}
}
func tupleConstantBudgetPrograms() []string {
	return []string{
		`const S:string="` + strings.Repeat("s", 32768) + `";const A:[string,]=[S];const B:[string,string]=A.concat(A);function result():int64{return len(B[0])+len(B[1])-65494;}`,
		`const S:string="` + strings.Repeat("s", 32769) + `";const A:[string,]=[S];const B:[string,string]=A.concat(A);function result():int64{return 0;}`,
		`const S:string="` + strings.Repeat("s", 32769) + `";const A:[string,]=[S];const B:[string,]=A.concat(A).slice(0,1);function result():int64{return 0;}`,
	}
}
func TestCPPFrontendTupleConstantShapes(t *testing.T) {
	for i, source := range tupleConstantShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendTupleConstantRejections(t *testing.T) {
	for i, source := range tupleConstantBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid tuple constant accepted", i, err)
		}
	}
}
func TestCPPFrontendTupleConstantBudgets(t *testing.T) {
	for i, source := range tupleConstantBudgetPrograms() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
		if i == 0 {
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O2", "asan", "valgrind"})
		} else if err == nil || len(cpp) != 0 || !strings.Contains(err.Error(), "65536") {
			t.Fatal("tuple constant bypassed byte budget", i, err)
		}
	}
}
func TestCPPFrontendTupleConstantsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(tupleConstantsFiles(), false)
	add(map[string]string{"main.kirsrc": tupleConstantBounds}, false)
	for _, source := range tupleConstantShapes() {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, source := range tupleConstantBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	for i, source := range tupleConstantBudgetPrograms() {
		add(map[string]string{"main.kirsrc": source}, i != 0)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(tupleConstantBadSources())+2)
}
