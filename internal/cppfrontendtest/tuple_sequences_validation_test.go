package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func tupleSequencesShapes() []string {
	return []string{
		`function result():int64{const empty:[]=[];const zero=empty.toArray<int64>();let score=42;for(const item of zero){score+=item;}return score+len(empty)+empty.length+len(zero);}`,
		`function result():int64{const pair:[int64,string,boolean]=[40,"answer",true];return len(pair)+pair.length+36;}`,
		`function result():int64{const pair:[string,string]=["left","right"];const array=pair.toArray<string>();return array.at(-1).ok&&array.at(-1).value=="right"?42:0;}`,
		`function result():int64{const nested:[Array<int64>,Array<int64>]=[[40],[2]];let total=0;for(const values of nested){total+=arrayRead(values,0).value;}return total;}`,
		`function Add(a:int64,b:int64):int64{return a+b;}function result():int64{const pair:[(a:int64,b:int64)=>int64,(a:int64,b:int64)=>int64]=[Add,Add];const items=pair.toArray();return items[0](40,2);}`,
		`function toArray(this:[int64,int64]):int64{return 42;}function result():int64{const pair:[int64,int64]=[1,2];return pair.toArray();}`,
		`function result():int64{const pair:[int64,]=[42];const array=pair.toArray();const back:[int64,]=[...array];return back[0];}`,
		`function result():int64{const pair:[int64,int64]=[40,2];let total=0;for(const n of pair){if(n==40){total+=n;continue;}total+=n;break;}return total;}`,
		`function result():int64{const pair:[Map<string,int64>,Map<string,int64>]=[mapSet(new Map<string,int64>(),"a",40),mapSet(new Map<string,int64>(),"a",2)];let total=0;for(const table of pair){total+=mapGet(table,"a").value;}return total;}`,
		"type Wide=[" + strings.Repeat("int64,", 64) + "];function result():int64{const tuple:Wide=[" + strings.TrimSuffix(strings.Repeat("1,", 64), ",") + "];const values=tuple.toArray();return len(tuple)+len(values)-86;}",
	}
}
func tupleSequencesBadSources() []string {
	bodies := []string{
		`const pair:[int64,string]=[1,"x"];const xs=pair.toArray();`,
		`const empty:[]=[];const xs=empty.toArray();`,
		`const pair:[int64,int64]=[1,2];const xs=pair.toArray(1);`,
		`const pair:[int64,int64]=[1,2];const xs=pair.toArray<string>();`,
		`const pair:[int64,int64]=[1,2];const xs=pair.toArray<int64,string>();`,
		`const empty:[]=[];const xs=empty.toArray<void>();`,
		`const pair:[int64,string]=[1,"x"];for(const x of pair){}`,
		`const empty:[]=[];for(const x of empty){}`,
		`const pair:[int64,int64]=[1,2];const method=pair.toArray;`,
		`const pair:[int64,int64]=[1,2];pair.length=4;`,
		`const pair:[int64,int64]=[1,2];const n=pair.length();`,
		`const pair:[int64,int64]=[1,2];const xs=pair.toArray().at(true);`,
		`const pair:[int64,int64]=[1,2];const xs=pair.toArray(1,2);`,
	}
	var out []string
	for _, body := range bodies {
		out = append(out, "function result():int64{"+body+"return 0;}")
	}
	out = append(out, `function Bad<T>(value:T):[1]T{const pair:[T,]=[value];return pair.toArray();}function result():int64{return 0;}`)
	return out
}
func TestCPPFrontendTupleSequencesShapes(t *testing.T) {
	for i, source := range tupleSequencesShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendTupleSequencesRejections(t *testing.T) {
	for i, source := range tupleSequencesBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid tuple sequence accepted", i, err)
		}
	}
}
func TestCPPFrontendTupleSequencesCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(tupleSequencesFiles(), false)
	add(map[string]string{"main.kirsrc": tupleSequencesEffects}, false)
	add(map[string]string{"main.kirsrc": tupleSequencesFreestanding}, false)
	for _, source := range tupleSequencesShapes() {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, source := range tupleSequencesBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(tupleSequencesBadSources()))
}
