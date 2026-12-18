package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func tupleSpreadShapes() []string {
	return []string{
		`type Empty=[];function EmptyValue():Empty{return [];}function result():int64{const empty:Empty=[...EmptyValue()];const [...tail]=empty;const full:[int64,]=[...tail,42];return full[0];}`,
		`function result():int64{const pair:[string,int64]=[...["answer",42]];return pair[1];}`,
		`function result():int64{let sum=0;for(const [key,...tail] of mapSet(new Map<string,int64>(),"answer",42)){sum+=tail[0];}return sum;}`,
		`function result():int64{const pair:[int64,boolean]=[42,true];let head=0;let tail:[boolean,]=[false];[head,...tail]=pair;return tail[0]?head:0;}`,
		`function result():int64{const pair:[int64,int64,int64]=[1,40,2];const [,...tail]=pair;return tail[0]+tail[1];}`,
		`function Add(a:int64,b:int64):int64{return a+b;}function result():int64{const pair:[Map<string,int64>,(a:int64,b:int64)=>int64]=[mapSet(new Map<string,int64>(),"a",40),Add];const [...copy]=pair;return copy[1](mapGet(copy[0],"a").value,2);}`,
		"type Wide=[" + strings.Repeat("int64,", 64) + "];function result():int64{const wide:Wide=[" + strings.TrimSuffix(strings.Repeat("1,", 64), ",") + "];const copy:Wide=[...wide];const [,...tail]=copy;return tail[0]+41;}",
	}
}
func tupleSpreadBadSources() []string {
	return []string{
		`const pair:[int64,boolean]=[1,true];const bad:[int64,]=[...pair];`,
		`const pair:[int64,boolean]=[1,true];const bad:[int64,int64]=[...pair];`,
		`const pair:[int64,boolean]=[1,true];const bad:[int64,boolean,int64]=[...pair];`,
		`const bad:[int64,]=[...42];`,
		`const xs:Array<int64>=[42];const bad:[int64,]=[...xs];`,
		`const row:{value:int64}={value:42};const bad:[int64,]=[...row];`,
		`const pair:[int64,boolean]=[1,true];const [a,b,c,...tail]=pair;`,
		`const empty:[]=[];const [a]=empty;`,
		`const pair:[int64,boolean]=[1,true];let tail:[int64,]=[0];const [head,...rest]=pair;tail=rest;`,
		`const empty:[]=[];const bad:[int64,]=[...empty];`,
		`const bad:[]=[...[1]];`,
	}
}
func tupleSpreadBadPrograms() []string {
	var programs []string
	for _, body := range tupleSpreadBadSources() {
		programs = append(programs, "function result():int64{"+body+"return 0;}")
	}
	programs = append(programs, `function Bad<T>(value:T):[T,]{return [...[value]];}function result():int64{return 0;}`)
	return programs
}
func TestCPPFrontendTupleSpreadShapes(t *testing.T) {
	for i, source := range tupleSpreadShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendTupleSpreadRejections(t *testing.T) {
	for i, source := range tupleSpreadBadPrograms() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid tuple spread accepted", i, err)
		}
	}
}
func TestCPPFrontendTupleSpreadCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(tupleSpreadFiles(), false)
	add(map[string]string{"main.kirsrc": tupleSpreadEffects}, false)
	add(map[string]string{"main.kirsrc": tupleSpreadFreestanding}, false)
	for _, source := range tupleSpreadShapes() {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, source := range tupleSpreadBadPrograms() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(tupleSpreadBadPrograms()))
}
