package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayComparisonShapes() []string {
	return []string{
		`function result():int64{const xs:Array<Box<int64>>=[box(4),box(2),box(4)];const copy:Array<Box<int64>>=[box(4),box(2),box(4)];return xs.sameValues(copy)&&sameValues(xs,xs)&&xs.startsWith([box(4),box(2)])&&endsWith(xs,[box(2),box(4)])&&!xs.endsWith([box(4),box(2)])&&xs.read(0).value==4?42:0;}`,
		`function result():int64{const xs:Array<Box<float64>>=[box(bitCast<float64>(uint64(9221120237041090561)))];const a:Array<Box<float64>>=[box(-0.0)];const b:Array<Box<float64>>=[box(0.0)];const empty:Array<Box<float64>>=[];return !xs.sameValues(xs)&&!xs.startsWith(xs)&&!xs.endsWith(xs)&&a.sameValues(b)&&a.startsWith(b)&&a.endsWith(b)&&xs.startsWith(empty)&&xs.endsWith(empty)?42:0;}`,
		`type H={items:Array<Box<string>>};function Make():H{const xs:Array<Box<string>>=[box("a"),box("b")];return {items:xs};}function Same(a:H,b:H):boolean{return a.items.sameValues(b.items);}function result():int64{const a=Make();const b=Make();return Same(a,b)&&a.items.startsWith(Make().items)&&Make().items.endsWith(b.items)&&a.items.read(1).value=="b"?42:0;}`,
		`function sameValues(x:int64):int64{return x+1;}function startsWith(x:int64):int64{return x+1;}function result():int64{return sameValues(startsWith(40));}`,
		`function Same(xs:Array<Box<int64>>,ys:Array<Box<int64>>):boolean{return xs.sameValues(ys);}function Same(xs:Array<Box<string>>,ys:Array<Box<string>>):boolean{return xs.sameValues(ys);}function result():int64{const a:Array<Box<int64>>=[box(42)];const b:Array<Box<string>>=[box("x")];return Same(a,a)&&Same(b,b)?42:0;}`,
		`function Left(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(42)];}function Right(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+2);return [box(42)];}function result():int64{let c:Box<int64>=box(0);const ok=Left(c).sameValues(Right(c));return ok&&boxRead(c)==12?42:0;}`,
		`function Left(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [];}function Right(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+2);return [box(42)];}function result():int64{let c:Box<int64>=box(0);const ok=endsWith(Left(c),Right(c));return !ok&&boxRead(c)==12?42:0;}`,
		`function result():int64{const empty:Array<Box<string>>=[];const a:Array<Box<string>>=[box("long-owned-string-012345678901234567890123456789")];return empty.sameValues(empty)&&empty.startsWith(empty)&&empty.endsWith(empty)&&a.startsWith(empty)&&a.endsWith(empty)&&!empty.startsWith(a)&&!empty.endsWith(a)&&!a.sameValues(empty)?42:0;}`,
		`function result():int64{const a:Array<Box<string>>=[box("a\0🐱"),box("b")];const b:Array<Box<string>>=[box("a\0🐱"),box("b")];const c:Array<Box<string>>=[box("a\0🐱x"),box("b")];return sameValues(a,b)&&!sameValues(a,c)&&startsWith(a,[box("a\0🐱")])&&endsWith(a,[box("b")])?42:0;}`,
	}
}
func ownedArrayComparisonModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export function Same(a:Owners,b:Owners):boolean{return a.sameValues(b);}export function Prefix(a:Owners,b:Owners):boolean{return a.startsWith(b);}export function Suffix(a:Owners,b:Owners):boolean{return a.endsWith(b);}`,
		"api.kirsrc":    `export {Owners,Same,Prefix,Suffix} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Same,Prefix,Suffix} from "./api.kirsrc";function result():int64{const a:Owners=[box(42)];const b:Owners=[box(42)];return Same(a,b)&&Prefix(a,b)&&Suffix(a,b)&&a.read(0).value==42&&b.read(0).value==42?42:0;}`,
	}
}
func ownedArrayComparisonBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const a:Array<Box<int64>>=[];const b=a;return a.sameValues(b)?42:0;}`, false},
		{`function Change(a:Array<Box<int64>>):Array<Box<int64>>{arrayBoxWrite(a,0,9);return [box(9)];}function result():int64{const a:Array<Box<int64>>=[box(42)];return a.sameValues(Change(a))?42:0;}`, false},
		{`function result():int64{const a:Array<Box<int64>>=[];const b:Array<Box<uint64>>=[];return a.sameValues(b)?42:0;}`, true},
		{`function result():int64{const a:Array<Box<int64>>=[];return a.startsWith(42)?42:0;}`, true},
		{`function result():int64{const a:Array<Box<int64>>=[];return a.endsWith(a,0)?42:0;}`, true},
		{`function result():int64{const a:Array<Box<int64>>=[];return a.sameValues<int64>(a)?42:0;}`, true},
		{`function result():int64{const a:Array<Box<int64>>=[];const f=a.sameValues;return 0;}`, true},
		{`function result():int64{const a:Array<Box<int64>>=[];const x:string=a.sameValues(a);return len(x);}`, true},
		{`function result():int64{return arrayBoxEqual([42],[42])?42:0;}`, true},
		{`function result():int64{const a:Array<Box<int64>>=[];return arrayBoxStartsWith(a)?42:0;}`, true},
	}
}
func TestCPPFrontendOwnedArrayComparisonShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayComparisonModules()}
	for _, s := range ownedArrayComparisonShapes() {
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
func TestCPPFrontendOwnedArrayComparisonRejections(t *testing.T) {
	for i, c := range ownedArrayComparisonBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid comparison accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayComparisonCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayComparisonFiles(false), false)
	add(ownedArrayComparisonFiles(true), false)
	add(ownedArrayComparisonModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayComparisonAllocationSource}, false)
	for _, s := range ownedArrayComparisonShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayComparisonBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: thirteen valid programs, two downstream ownership rejections and eight frontend rejections", len(cases))
}
