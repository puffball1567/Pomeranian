package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayQueryShapes() []string {
	return []string{
		`function Yes<T>(v:T):boolean{return true;}function result():int64{const xs:Array<Box<int64>>=[box(7),box(42)];return arrayBoxEvery(xs,Yes)&&arrayBoxSome(xs,Yes)&&arrayBoxFindIndex(xs,Yes)==0&&arrayBoxFindLastIndex(xs,Yes)==1?42:0;}`,
		`function Match(v:int64):boolean{return v==42;}function Match(v:string):boolean{return v=="ok";}function result():int64{const xs:Array<Box<int64>>=[box(7),box(42)];return arrayBoxFindIndex(xs,Match)==1&&arrayBoxSome(xs,Match)&&!arrayBoxEvery(xs,Match)?42:0;}`,
		`function Match(this:string,v:int64):boolean{return len(this)==3&&v==42;}function result():int64{const xs:Array<Box<int64>>=[box(7),box(42)];const tag="tag";return arrayBoxFindLastIndex(xs,tag.Match)==1&&arrayBoxSome(xs,tag.Match)?42:0;}`,
		`type H={items:Array<Box<int64>>;tag:int64};function Find(h:H):int64{return arrayBoxFindLastIndex(h.items,(v:int64):boolean=>v==42);}function Forward(h:H):int64{return Find(h);}function result():int64{const xs:Array<Box<int64>>=[box(42),box(7),box(42)];const h:H={items:xs,tag:0};return Forward(h)==2&&arrayBoxRead(h.items,1).value==7?42:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(7),box(42)];return {items:xs};}function result():int64{return arrayBoxEvery(Make().items,(v:int64):boolean=>v>0)&&arrayBoxFindIndex(Make().items,(v:int64):boolean=>v==42)==1?42:0;}`,
		`function Match(v:int64):boolean{return v==42;}function Find(xs:Array<Box<int64>>,cb:(v:int64)=>boolean):int64{return arrayBoxFindIndex(xs,cb??Match);}function result():int64{const xs:Array<Box<int64>>=[box(7),box(42)];return Find(xs,null)==1?42:0;}`,
		`function result():int64{const target="long-key-for-owning-string-query-\0-雪";const xs:Array<Box<string>>=[box("other"),box(target),box(target)];const p=(v:string):boolean=>v==target;return arrayBoxFindIndex(xs,p)==1&&arrayBoxFindLastIndex(xs,p)==2&&arrayBoxSome(xs,p)&&!arrayBoxEvery(xs,p)?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(43),box(42),box(7)];const before=arrayBoxFindIndex(xs,(v:int64):boolean=>v==42);const n=arrayBoxSortBy(xs,(v:int64):int64=>v);const after=arrayBoxFindLastIndex(xs,(v:int64):boolean=>v==42);return before==1&&after==1&&n==3&&arrayBoxEvery(xs,(v:int64):boolean=>v>0)&&arrayBoxRead(xs,0).value==7?42:0;}`,
	}
}

func ownedArrayQueryModules() map[string]string {
	return map[string]string{
		"query.kirsrc": `export type Owners=Array<Box<int64>>;function Match(v:int64):boolean{return v==42;}export function First(xs:Owners):int64{return arrayBoxFindIndex(xs,Match);}export function Last(xs:Owners):int64{return arrayBoxFindLastIndex(xs,Match);}export function Some(xs:Owners):boolean{return arrayBoxSome(xs,Match);}export function Every(xs:Owners):boolean{return arrayBoxEvery(xs,Match);}`,
		"api.kirsrc":   `export {Owners,First,Last,Some,Every} from "./query.kirsrc";`,
		"main.kirsrc":  `import {Owners,First,Last,Some,Every} from "./api.kirsrc";function result():int64{const xs:Owners=[box(42),box(7),box(42)];return First(xs)==0&&Last(xs)==2&&Some(xs)&&!Every(xs)&&len(xs)==3?42:0;}`,
	}
}

func ownedArrayQueryBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[];const moved=xs;return arrayBoxFindIndex(xs,(v:int64):boolean=>true);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];const cb:(v:int64)=>boolean=null;return arrayBoxFindIndex(xs,cb);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxFindIndex(xs,(v:int64):int64=>v);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxEvery(xs,(v:int64):int64=>v)?42:0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxFindLastIndex(xs,(v:string):boolean=>true);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxSome(xs,(v:int64,i:uint64):boolean=>true)?42:0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxFindIndex(xs,(v:int64,i:int64,j:int64):boolean=>true);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const owner=box(42);return arrayBoxFindIndex(xs,(v:int64):boolean=>v==boxRead(owner));}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxFindIndex(xs,(v:int64):boolean=>arrayBoxPop(xs).ok);}`, true},
		{`function result():int64{const xs:Array<int64> = [];return arrayBoxFindIndex(xs,(v:int64):boolean=>true);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxFindIndex<int64>(xs,(v:int64):boolean=>true);}`, true},
	}
}

func TestCPPFrontendOwnedArrayQueryShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayQueryModules()}
	for _, s := range ownedArrayQueryShapes() {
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

func TestCPPFrontendOwnedArrayQueryRejections(t *testing.T) {
	for i, c := range ownedArrayQueryBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid owner query accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayQueryCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayQueryFiles(), false)
	add(ownedArrayQueryModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayQueryAllocationSource}, false)
	for _, s := range ownedArrayQueryShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayQueryBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: eleven valid programs, one downstream ownership rejection and ten frontend rejections", len(cases))
}
