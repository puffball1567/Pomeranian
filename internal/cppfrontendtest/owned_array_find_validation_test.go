package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func ownedArrayFindShapes() []string {
	sources := []string{
		`function result():int64{const xs:Array<Box<int64>>=[box(4),box(2)];const a=find(xs,(v:int64):boolean=>v==2);const b=findLast(xs,(v:int64):boolean=>true);const c=findOr(xs,(v:int64):boolean=>false,42);const d=findLastOr(xs,(v:int64):boolean=>true,0);return a.ok&&a.value==2&&b.ok&&b.value==2&&c==42&&d==2&&arrayBoxRead(xs,0).value==4?42:0;}`,
		`function Same<T>(v:T):boolean{return true;}function result():int64{const xs:Array<Box<string>>=[box("first"),box("last")];const a=find(xs,Same);const b=findLastOr(xs,Same,"none");return a.ok&&a.value=="first"&&b=="last"&&arrayBoxRead(xs,0).value=="first"?42:0;}`,
		`type Choice={index:int64};function PickAt(this:Choice,v:int64,i:int64):boolean{return i==this.index;}function Pick(v:int64):boolean{return v==42;}function Pick(v:boolean):boolean{return v;}function result():int64{const xs:Array<Box<int64>>=[box(42),box(9)];const c:Choice={index:0};const a=find(xs,Pick);return a.ok&&a.value==42?findLastOr(xs,c.PickAt,0):0;}`,
		`type H={items:Array<Box<string>>};function Make():H{const xs:Array<Box<string>>=[box("result")];return {items:xs};}function Get(h:H):{ok:boolean;value:string}{return find(h.items,(v:string):boolean=>true);}function result():int64{const h=Make();let found=Get(h);found.value="changed";const other=findLast(Make().items,(v:string):boolean=>true);return other.ok&&other.value=="result"&&arrayBoxRead(h.items,0).value=="result"?42:0;}`,
		`function Yes(v:int64):boolean{return true;}function Get(xs:Array<Box<int64>>,cb:(v:int64)=>boolean):int64{return findLastOr(xs,cb??Yes,0);}function result():int64{const xs:Array<Box<int64>>=[box(42)];return Get(xs,null);}`,
		`function find(v:int64):int64{return v+1;}function findOr(v:int64):int64{return v+1;}function result():int64{return find(findOr(40));}`,
		`function result():int64{const xs:Array<Box<uint8>>=[box(uint8(7))];const a=findOr(xs,(v:uint8):boolean=>false,255);const b=findLastOr(xs,(v:uint8):boolean=>true,0);return a==255&&b==7?42:0;}`,
	}
	for _, input := range []struct{ typ, filled, empty string }{
		{"Array<Box<int64>>", "[box(42)]", "[]"}, {"Array<int64>", "[42]", "[]"},
	} {
		for _, empty := range []bool{false, true} {
			values := input.filled
			if empty {
				values = input.empty
			}
			sources = append(sources, strings.NewReplacer("$TYPE", input.typ, "$VALUES", values).Replace(`type Context={index:int64};function Input(c:Box<int64>):$TYPE{boxWrite(c,boxRead(c)*10+1);return $VALUES;}function Predicate(c:Box<int64>):Context{boxWrite(c,boxRead(c)*10+2);return {index:0};}function Fallback(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 42;}function Pick(this:Context,v:int64,i:int64):boolean{return i==this.index;}function result():int64{let c=box(0);const a=findOr(Input(c),Predicate(c).Pick,Fallback(c));return boxRead(c)==123?a:0;}`))
		}
	}
	return sources
}

func ownedArrayFindModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export function Pick(xs:Owners):{ok:boolean;value:int64}{return find(xs,(v:int64):boolean=>true);}export function Last(xs:Owners):int64{return findLastOr(xs,(v:int64):boolean=>true,0);}`,
		"api.kirsrc":    `export {Owners,Pick,Last} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Pick,Last} from "./api.kirsrc";function result():int64{const xs:Owners=[box(42)];const p=Pick(xs);return p.ok&&p.value==42&&arrayBoxRead(xs,0).value==42?Last(xs):0;}`,
	}
}

func ownedArrayFindBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function Mutate(xs:Array<Box<int64>>):int64{arrayBoxWrite(xs,0,9);return 0;}function result():int64{const xs:Array<Box<int64>>=[box(42)];return findOr(xs,(v:int64):boolean=>true,Mutate(xs));}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];const moved=xs;return findOr(xs,(v:int64):boolean=>true,0);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=find(xs,(v:int64):int64=>v);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=find(xs,(v:boolean):boolean=>v);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=find(xs,(v:int64,i:uint64):boolean=>true);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=find(xs,null);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=findOr(xs,(v:int64):boolean=>true);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return findLastOr(xs,(v:int64):boolean=>true,uint64(0));}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const owner=box(0);const r=find(xs,(v:int64):boolean=>v==boxRead(owner));return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=find<int64>(xs,(v:int64):boolean=>true);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r:Box<int64> =findOr(xs,(v:int64):boolean=>true,box(0));return 0;}`, true},
		{`function result():int64{const r=findLast(42,(v:int64):boolean=>true);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=find(xs,(v:int64):boolean=>true,0);return 0;}`, true},
	}
}

func TestCPPFrontendOwnedArrayFindShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayFindModules()}
	for _, s := range ownedArrayFindShapes() {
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

func TestCPPFrontendOwnedArrayFindRejections(t *testing.T) {
	for i, c := range ownedArrayFindBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid find accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayFindCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayFindFiles(), false)
	add(ownedArrayFindAliases(ownedArrayFindFiles()), false)
	add(ownedArrayFindModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayFindAllocationSource}, false)
	for _, s := range ownedArrayFindShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayFindBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: fifteen valid programs, two downstream ownership rejections and eleven frontend rejections", len(cases))
}
