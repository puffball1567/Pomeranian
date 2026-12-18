package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArraySortShapes() []string {
	return []string{
		`function Compare<T extends integer>(a:T,b:T):int32{return a<b?-1:(a>b?1:0);}function Identity<T>(v:T):T{return v;}function result():int64{let xs:Array<Box<int64>>=[box(43),box(42)];const a=arrayBoxSort(xs,Compare);const b=arrayBoxSortBy(xs,Identity);return a==2&&b==2?arrayBoxRead(xs,0).value:0;}`,
		`function Compare(a:int64,b:int64):int8{return a<b?-1:(a>b?1:0);}function Compare(a:string,b:string):int8{return a<b?-1:(a>b?1:0);}function result():int64{let xs:Array<Box<int64>>=[box(43),box(42)];const n=arrayBoxSort(xs,Compare);return n==2?arrayBoxRead(xs,0).value:0;}`,
		`function Compare(this:string,a:int64,b:int64):int64{return len(this)==3?(a<b?-1:(a>b?1:0)):0;}function result():int64{let xs:Array<Box<int64>>=[box(43),box(42)];const tag="tag";const n=arrayBoxSort(xs,tag.Compare);return n==2?arrayBoxRead(xs,0).value:0;}`,
		`type H={items:Array<Box<int64>>;tag:int64};function Sort(h:H):int64{return arrayBoxSortBy(h.items,(v:int64):int64=>v);}function Forward(h:H):int64{return Sort(h);}function result():int64{const xs:Array<Box<int64>>=[box(43),box(42)];let h:H={items:xs,tag:0};const n=Forward(h);return n==2?arrayBoxRead(h.items,0).value:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(43),box(42)];return {items:xs};}function result():int64{const n=arrayBoxSortBy(Make().items,(v:int64):int64=>v);return n==2?42:0;}`,
		`function Compare(a:int64,b:int64):int64{return a<b?-1:(a>b?1:0);}function Sort(xs:Array<Box<int64>>,cb:(a:int64,b:int64)=>int64):int64{return arrayBoxSort(xs,cb??Compare);}function result():int64{let xs:Array<Box<int64>>=[box(43),box(42)];const n=Sort(xs,null);return n==2?arrayBoxRead(xs,0).value:0;}`,
		`function result():int64{let xs:Array<Box<string>>=[box("same-a"),box("same-b"),box("same-c")];const n=arrayBoxSortBy(xs,(v:string,i:int64):boolean=>i==1);return n==3&&arrayBoxRead(xs,0).value=="same-a"&&arrayBoxRead(xs,1).value=="same-c"&&arrayBoxRead(xs,2).value=="same-b"?42:0;}`,
		`function result():int64{let a:Array<Box<int64>>=[box(7),box(42),box(9)];let b:Array<Box<int64>>=[box(42),box(7),box(9)];const n=arrayBoxSort(a,(x:int64,y:int64):int64=>1);const m=arrayBoxSort(b,(x:int64,y:int64):int64=>-1);const tie=arrayBoxSort(b,(x:int64,y:int64):int64=>0);return n==3&&m==3&&tie==3&&arrayBoxRead(a,0).value==9&&arrayBoxRead(a,2).value==7&&arrayBoxRead(b,0).value==42?42:0;}`,
	}
}

func ownedArraySortModules() map[string]string {
	return map[string]string{
		"sort.kirsrc": `export type Owners=Array<Box<int64>>;function Compare(a:int64,b:int64):int64{return a<b?-1:(a>b?1:0);}export function Sort(xs:Owners):int64{return arrayBoxSort(xs,Compare);}export function Key(xs:Owners):int64{return arrayBoxSortBy(xs,(v:int64):int64=>v);}`,
		"api.kirsrc":  `export {Owners,Sort,Key} from "./sort.kirsrc";`,
		"main.kirsrc": `import {Owners,Sort,Key} from "./api.kirsrc";function result():int64{let xs:Owners=[box(43),box(42)];const a=Sort(xs);const b=Key(xs);return a==2&&b==2?arrayBoxRead(xs,0).value:0;}`,
	}
}

func ownedArraySortBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxSortBy(xs,(v:int64):int64=>v);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxSort(xs,(a:int64,b:int64):int64=>0);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const moved=xs;return arrayBoxSortBy(xs,(v:int64):int64=>v);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const cb:(a:int64,b:int64)=>int64=null;return arrayBoxSort(xs,cb);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSort(xs,(v:int64):int64=>v);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSort(xs,(a:int64,b:int64):uint64=>0);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSort(xs,(a:int64,b:int64):boolean=>true);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSortBy(xs,(v:int64):float64=>float64(v));}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSortBy(xs,(v:int64,i:uint64):int64=>v);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p=box(1);return arrayBoxSortBy(xs,(v:int64):int64=>boxRead(p));}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSortBy(xs,(v:int64):int64=>arrayBoxPop(xs).value);}`, true},
		{`function result():int64{let xs:Array<int64> = [];return arrayBoxSortBy(xs,(v:int64):int64=>v);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxSortBy<int64>(xs,(v:int64):int64=>v);}`, true},
	}
}

func TestCPPFrontendOwnedArraySortShapes(t *testing.T) {
	graphs := []map[string]string{ownedArraySortModules()}
	for _, s := range ownedArraySortShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, files)
			cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}

func TestCPPFrontendOwnedArraySortRejections(t *testing.T) {
	for i, c := range ownedArraySortBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid sort accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArraySortCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArraySortFiles(), false)
	add(ownedArraySortModules(), false)
	add(map[string]string{"main.kirsrc": ownedArraySortAllocationSource}, false)
	for _, s := range ownedArraySortShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArraySortBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: eleven valid programs, three downstream ownership rejections and ten frontend rejections", len(cases))
}
