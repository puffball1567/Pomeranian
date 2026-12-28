package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedAlgorithmsShapes() []string {
	return []string{
		`function result():int64{const xs:Array<Box<int64>>=[box(4),box(2)];const out=map(xs,(v:int64):int64=>v);const flat=flatMap(xs,(v:int64):[1]int64=>[v]);const a=reduce(xs,(a:int64,v:int64):int64=>a*10+v,0);const b=reduceRight(xs,(a:int64,v:int64):int64=>a*10+v,0);return len(out)==2&&len(flat)==2&&a==42&&b==24&&arrayBoxRead(xs,0).value==4?42:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(42),box(7),box(42)];const target=42;const p=(v:int64):boolean=>v==target;return findIndex(xs,p)==0&&findLastIndex(xs,p)==2&&some(xs,p)&&!every(xs,p)&&countIf(xs,p)==2?42:0;}`,
		`type Context={offset:int64};function Input(counter:Box<int64>):Array<Box<int64>>{boxWrite(counter,boxRead(counter)*10+1);return [box(42)];}function ContextFor(counter:Box<int64>):Context{boxWrite(counter,boxRead(counter)*10+2);return {offset:0};}function Apply(this:Context,v:int64):int64{return v+this.offset;}function result():int64{let counter:Box<int64>=box(0);const out=map(Input(counter),ContextFor(counter).Apply);return boxRead(counter)==12?arrayRead(out,0).value:0;}`,
		`type Context={offset:int64};function Input(counter:Box<int64>):Array<int64>{boxWrite(counter,boxRead(counter)*10+1);return [42];}function ContextFor(counter:Box<int64>):Context{boxWrite(counter,boxRead(counter)*10+2);return {offset:0};}function Apply(this:Context,v:int64):int64{return v+this.offset;}function result():int64{let counter:Box<int64>=box(0);const out=map(Input(counter),ContextFor(counter).Apply);return boxRead(counter)==12?arrayRead(out,0).value:0;}`,
		`function Identity<T>(v:T):T{return v;}function Pair<T>(v:T):[2]T{return [v,v];}function result():int64{const xs:Array<Box<int64>>=[box(42)];const out=map(xs,Identity);const flat=flatMap(xs,Pair);return len(out)==1&&len(flat)==2&&arrayRead(out,0).value==42&&arrayRead(flat,1).value==42?42:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(42)];return {items:xs};}function Convert(h:H):Array<int64>{return map(h.items,(v:int64):int64=>v);}function result():int64{const h=Make();const first=Convert(h);const other=flatMap(Make().items,(v:int64):[1]int64=>[v]);return arrayRead(first,0).value==42&&arrayBoxRead(h.items,0).value==42?arrayRead(other,0).value:0;}`,
		`function Identity(v:int64):int64{return v;}function Convert(xs:Array<Box<int64>>,cb:(v:int64)=>int64):Array<int64>{return map(xs,cb??Identity);}function result():int64{const xs:Array<Box<int64>>=[box(42)];const out=Convert(xs,null);return arrayRead(out,0).value;}`,
		`function Fill<T extends comparable>(xs:Array<Box<int64>>,value:T):Array<T>{const seed=value;return flatMap(xs,(v:int64):[2]T=>[seed,seed]);}function result():int64{const xs:Array<Box<int64>>=[box(1)];const out=Fill(xs,"value");return len(out)==2&&arrayRead(out,1).value=="value"?42:0;}`,
		`function map(v:int64):int64{return v+1;}function forEach(v:int64):int64{return v+1;}function result():int64{return map(forEach(40));}`,
		`function Inspect(v:int64):void{formatInteger(v);}function Walk(xs:Array<Box<int64>>):void{const extra=1;forEach(xs,Inspect);arrayBoxForEach(xs,Inspect);forEach(xs,(v:int64,i:int64):void=>Inspect(v+extra+i));}function Make():Array<Box<int64>>{return [box(42)];}function result():int64{const xs=Make();Walk(xs);forEach(Make(),Inspect);return arrayBoxRead(xs,0).value;}`,
		`function Inspect(v:int64):void{}function result():int64{const empty:[0]int64=[];forEach(empty,Inspect);const input:int64[2]=[20,21];const out=map(input,(v:int64):int64=>v);return reduceRight(out,(a:int64,v:int64):int64=>a+v,1);}`,
	}
}

func ownedAlgorithmsModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;function Identity(v:int64):int64{return v;}export function Convert(xs:Owners):Array<int64>{return map(xs,Identity);}export function Sum(xs:Owners):int64{return reduce(xs,(a:int64,v:int64):int64=>a+v,0);}`,
		"api.kirsrc":    `export {Owners,Convert,Sum} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Convert,Sum} from "./api.kirsrc";function result():int64{const xs:Owners=[box(40),box(2)];const out=Convert(xs);return len(out)==2&&arrayRead(out,0).value==40&&arrayBoxRead(xs,0).value==40?Sum(xs):0;}`,
	}
}

func ownedAlgorithmsBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function Inspect(v:int64):void{}function result():int64{const xs:Array<Box<int64>>=[];const moved=xs;forEach(xs,Inspect);return 0;}`, false},
		{`function Inspect(v:int64):void{}function result():int64{const xs:Array<Box<int64>>=[];const n=forEach(xs,Inspect);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];forEach(xs,(v:int64):boolean=>true);return 0;}`, true},
		{`function Wrong(v:int64,i:uint64):void{}function result():int64{const xs:Array<Box<int64>>=[];forEach(xs,Wrong);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const owner=box(1);forEach(xs,(v:int64):void=>boxWrite(owner,v));return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const cb:(v:int64)=>void=null;forEach(xs,cb);return 0;}`, true},
		{`function Inspect(v:int64):void{}function result():int64{const xs:Array<Box<int64>>=[];let cb=Inspect;forEach(xs,cb);return 0;}`, true},
		{`function result():int64{const out=map(42,(v:int64):int64=>v);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=map<int64>(xs,(v:int64):int64=>v);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=filter(xs,(v:int64):boolean=>true);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=toSorted(xs);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return reduce(xs,(a:int64,v:int64):int64=>a+v);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=map(xs,(v:int64):Box<int64>=>box(v));return len(out);}`, true},
	}
}

func TestCPPFrontendOwnedAlgorithmsShapes(t *testing.T) {
	graphs := []map[string]string{ownedAlgorithmsModules()}
	for _, s := range ownedAlgorithmsShapes() {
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

func TestCPPFrontendOwnedAlgorithmsRejections(t *testing.T) {
	for i, c := range ownedAlgorithmsBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid owner algorithm accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedAlgorithmsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedAlgorithmAliases(ownedArrayMapFiles()), false)
	add(ownedAlgorithmAliases(ownedArrayFoldFiles()), false)
	add(ownedAlgorithmAliases(ownedArrayQueryFiles()), false)
	add(ownedForEachFiles(), false)
	add(ownedAlgorithmsModules(), false)
	add(map[string]string{"main.kirsrc": ownedForEachAllocationSource}, false)
	for _, s := range ownedAlgorithmsShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedAlgorithmsBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: seventeen valid programs, one downstream ownership rejection and twelve frontend rejections", len(cases))
}
