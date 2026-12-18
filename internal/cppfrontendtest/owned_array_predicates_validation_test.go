package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayPredicateShapes() []string {
	return []string{
		`function result():int64{let xs:Array<Box<int64>>=[box(20),box(7),box(22),box(9)];const selected=xs.extractIf((v:int64,i:int64):boolean=>i%2==0);const gone=xs.removeIf((v:int64):boolean=>v<8);return gone==1&&len(xs)==1&&xs.read(0).value==9?selected.read(0).value+selected.read(1).value:0;}`,
		`type Context={lower:int64};function ContextOf(lower:int64):Context{return {lower:lower};}function Above(this:Context,value:int64):boolean{return value>this.lower;}function result():int64{let xs:Array<Box<int64>>=[box(1),box(20),box(22)];const picked=arrayBoxExtractIf(xs,ContextOf(xs.read(0).value).Above);return len(xs)==1&&xs.read(0).value==1?picked.read(0).value+picked.read(1).value:0;}`,
		`type H={items:Array<Box<string>>};function Make():H{return {items:[box("long-owned-string-012345678901234567890"),box("short")]};}function result():int64{const picked=Make().items.extractIf((v:string):boolean=>len(v)>10);return len(picked)==1&&picked.read(0).value=="long-owned-string-012345678901234567890"?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(20),box(22)];}type Context={lower:int64};function Capture(c:Box<int64>):Context{boxWrite(c,boxRead(c)*10+2);return {lower:0};}function Above(this:Context,v:int64):boolean{return v>this.lower;}function result():int64{let c=box(0);const picked=arrayBoxExtractIf(Input(c),Capture(c).Above);return boxRead(c)==12?picked.read(0).value+picked.read(1).value:0;}`,
		`function Keep(v:int64):boolean{return v>=20;}function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(20),box(22)];}function Init(c:Box<int64>):(v:int64)=>boolean{boxWrite(c,boxRead(c)*10+2);return Keep;}function result():int64{let c=box(0);let xs=Input(c);const cb=Init(c);const picked=xs.extractIf(cb??Keep);return boxRead(c)==12?picked.read(0).value+picked.read(1).value:0;}`,
		`function Pick<T extends integer>(v:T,i:int64):boolean{return i%2==0;}function result():int64{let xs:Array<Box<int64>>=[box(20),box(7),box(22)];const picked=xs.extractIf(Pick);return len(xs)==1&&xs.read(0).value==7?picked.read(0).value+picked.read(1).value:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(10),box(12),box(20)];let total:int64=0;for(let i=0;i<3;i++){const picked=xs.extractIf((v:int64,index:int64):boolean=>index==0);total+=picked.read(0).value;}return len(xs)==0?total:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(20),box(7),box(22)];xs=xs.extractIf((v:int64):boolean=>v>=20);return len(xs)==2?xs.read(0).value+xs.read(1).value:0;}`,
		`function Keep(v:int64):boolean{return v>=20;}function result():int64{let xs:Array<Box<int64>>=[box(20),box(7),box(22)];let cb:(v:int64)=>boolean=null;const out=xs.extractIf(cb??Keep);return len(xs)==1?out.read(0).value+out.read(1).value:0;}`,
		`function result():int64{let xs:Array<Box<float64>>=[box(-0.0),box(bitCast<float64>(uint64(9221120237041090561))),box(0.0)];const out=xs.extractIf((v:float64):boolean=>v!=v);const removed=xs.removeIf((v:float64,i:int64):boolean=>i==1);return removed==1&&bitCast<uint64>(out.read(0).value)==uint64(9221120237041090561)&&bitCast<uint64>(xs.read(0).value)==uint64(9223372036854775808)?42:0;}`,
		`type H={items:Array<Box<int64>>};function Take(h:H):Array<Box<int64>>{return h.items.extractIf((v:int64):boolean=>v>=20);}function Drop(h:H):int64{return h.items.removeIf((v:int64):boolean=>true);}function result():int64{let h:H={items:[box(20),box(7),box(22)]};const out=Take(h);const gone=Drop(h);return gone==1&&len(h.items)==0?out.read(0).value+out.read(1).value:0;}`,
		`function Sum(xs:Array<Box<int64>>):int64{return xs.read(0).value+xs.read(1).value;}function result():int64{let xs:Array<Box<int64>>=[box(20),box(7),box(22)];return Sum(xs.extractIf((v:int64):boolean=>v>=20));}`,
	}
}
func ownedArrayPredicateModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export function Take(xs:Owners):Owners{return xs.extractIf((v:int64):boolean=>v>=20);}export function Drop(xs:Owners):int64{return xs.removeIf((v:int64):boolean=>true);}`,
		"api.kirsrc":    `export {Owners,Take,Drop} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Take,Drop} from "./api.kirsrc";function result():int64{let xs:Owners=[box(20),box(7),box(22)];const out=Take(xs);const removed=Drop(xs);return removed==1&&len(xs)==0?out.read(0).value+out.read(1).value:0;}`,
	}
}
func ownedArrayPredicateBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const out=xs.extractIf((v:int64):boolean=>true);return len(out);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];return xs.removeIf((v:int64):boolean=>true);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const moved=xs;const out=xs.extractIf((v:int64):boolean=>true);return len(out)+len(moved);}`, false},
		{`function Change(xs:Array<Box<int64>>):int64{return xs.erase(0);}type Context={n:int64};function Bind(n:int64):Context{return {n:n};}function Pick(this:Context,v:int64):boolean{return true;}function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=arrayBoxExtractIf(xs,Bind(Change(xs)).Pick);return len(out);}`, false},
		{`function Make(p:Box<int64>):Array<Box<int64>>{return [p];}type Context={n:int64};function Bind(n:int64):Context{return {n:n};}function Pick(this:Context,v:int64):boolean{return true;}function result():int64{const p=box(42);const out=arrayBoxExtractIf(Make(p),Bind(boxRead(p)).Pick);return len(out);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=xs.extractIf((v:int64):boolean=>len(xs)>0);return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];let cb:(v:int64)=>boolean=null;const out=xs.extractIf(cb);return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=xs.extractIf((v:uint64):boolean=>true);return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];return xs.removeIf((v:int64):int64=>v);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=xs.extractIf((v:int64,i:uint64):boolean=>true);return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=xs.extractIf<int64>((v:int64):boolean=>true);return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=xs.extractIf();return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const fn=xs.extractIf;return 0;}`, true},
		{`function result():int64{const out=arrayBoxExtractIf([1,2],(v:int64):boolean=>true);return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const n:int64=xs.extractIf((v:int64):boolean=>true);return n;}`, true},
	}
}
func TestCPPFrontendOwnedArrayPredicatesShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayPredicateModules()}
	for _, s := range ownedArrayPredicateShapes() {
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
func TestCPPFrontendOwnedArrayPredicatesRejections(t *testing.T) {
	for i, c := range ownedArrayPredicateBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid predicate operation accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayPredicatesCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayPredicateFiles(false), false)
	add(ownedArrayPredicateFiles(true), false)
	add(ownedArrayPredicateModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayPredicateAllocationSource}, false)
	for _, s := range ownedArrayPredicateShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayPredicateBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: accepted programs, downstream ownership violations and frontend rejections", len(cases))
}
