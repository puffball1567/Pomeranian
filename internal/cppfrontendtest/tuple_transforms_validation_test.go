package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func tupleTransformsShapes() []string {
	return []string{
		`function result():int64{const pair:[int64,boolean,string]=[42,true,"tag"];const reversed=pair.toReversed();const all=reversed.slice();return all[0]=="tag"&&all[1]?all[2]:0;}`,
		`function result():int64{const pair:[int64,boolean,string]=[1,true,"answer"];const tail=pair.slice(-2,99);return tail[0]&&tail[1]=="answer"?42:0;}`,
		`function result():int64{const pair:[int64,int64,int64]=[20,22,99];const first=pair.slice(0,-1);return first[0]+first[1];}`,
		`function result():int64{const pair:[int64,boolean]=[42,true];const empty=pair.slice(9,-9);const again=pair.concat(empty);const reverse=empty.toReversed();return again[0]+len(reverse);}`,
		`const END:uint64=18446744073709551615;function result():int64{const pair:[int64,boolean]=[42,true];const all=pair.slice(-9223372036854775808,END);return all[1]?all[0]:0;}`,
		`function result():int64{const one:[int8,]=[1];const changed=one.withElement(-1,42);return int64(changed[0]);}`,
		`function result():int64{const empty:[]=[];const values=empty.concat([40,2]);return values[0]+values[1];}`,
		`function slice(this:[int64,int64]):int64{return 42;}function result():int64{const pair:[int64,int64]=[1,2];return pair.slice();}`,
		`function result():int64{const packet:[Array<string>,Map<string,int64>]=[["old"],mapSet(new Map<string,int64>(),"answer",40)];const clipped=packet.slice(0,1);let clone=packet.toReversed();clone[1]=append(clone[1],"new");const changed=packet.withElement(1,mapSet(packet[1],"answer",42));return len(packet[0])==1&&len(clipped[0])==1&&len(clone[1])==2?mapGet(changed[1],"answer").value:0;}`,
		`function Plus(n:int64):int64{return n+1;}function result():int64{const packet:[(n:int64)=>int64,string]=[Plus,"tag"];const reversed=packet.toReversed();const tail=reversed.slice(-1).withElement(0,Plus);return tail[0](41);}`,
		`function result():int64{const pair:[int64,boolean]=[42,true];const copy=pair.concat();const empty=copy.slice(0,-0);return copy[1]?copy[0]+len(empty):0;}`,
		"type Wide=[" + strings.Repeat("int64,", 64) + "];function result():int64{const wide:Wide=[" + strings.TrimSuffix(strings.Repeat("0,", 64), ",") + "];const changed=wide.toReversed().slice(63).withElement(0,42);return changed[0];}",
	}
}
func tupleTransformsBadSources() []string {
	bodies := []string{
		`const pair:[int64,boolean]=[1,true];let i=0;const p=pair.slice(i);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.slice(true);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.slice(0.0);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.slice(0,1,2);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.withElement(2,42);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.withElement(-3,42);`,
		`const empty:[]=[];const p=empty.withElement(0,42);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.withElement(1,42);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.withElement(0);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.toReversed(1);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.concat<int64>();`,
		`const pair:[int64,boolean]=[1,true];const p=pair.slice<int64>();`,
		`const pair:[int64,boolean]=[1,true];const values:Array<int64>=[1];const p=pair.concat(values);`,
		`const pair:[int64,boolean]=[1,true];const p=pair.concat(42);`,
		`const pair:[int64,boolean]=[1,true];const method=pair.toReversed;`,
		`const pair:[Box<int64>,]=[box(1)];const p=pair.toReversed();`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, "function result():int64{"+body+"return 0;}")
	}
	sources = append(sources, `function Bad<T>(value:T):[T,]{const pair:[T,]=[value];return pair.toReversed();}function result():int64{return 0;}`)
	sources = append(sources, "type Wide=["+strings.Repeat("int64,", 64)+"];function result():int64{const wide:Wide=["+strings.TrimSuffix(strings.Repeat("0,", 64), ",")+"];const p=wide.concat([1]);return 0;}")
	return sources
}
func TestCPPFrontendTupleTransformsShapes(t *testing.T) {
	for i, source := range tupleTransformsShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendTupleTransformsRejections(t *testing.T) {
	for i, source := range tupleTransformsBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid tuple transform accepted", i, err)
		}
	}
}
func TestCPPFrontendTupleTransformsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(tupleTransformsFiles(), false)
	add(map[string]string{"main.kirsrc": tupleTransformsEffects}, false)
	add(map[string]string{"main.kirsrc": tupleTransformsFreestanding}, false)
	for _, source := range tupleTransformsShapes() {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, source := range tupleTransformsBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(tupleTransformsBadSources()))
}
