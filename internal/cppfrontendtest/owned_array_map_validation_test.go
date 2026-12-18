package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayMapShapes() []string {
	return []string{
		`function Identity<T>(v:T):T{return v;}function Pair<T>(v:T):[2]T{return [v,v];}function result():int64{const xs:Array<Box<int64>>=[box(42)];const mapped=arrayBoxMap(xs,Identity);const flat=arrayBoxFlatMap(xs,Pair);return len(mapped)==1&&len(flat)==2&&arrayRead(mapped,0).value==42&&arrayRead(flat,1).value==42?42:0;}`,
		`function Convert(v:int64):string{return formatInteger(v);}function Convert(v:string):int64{return len(v);}function result():int64{const xs:Array<Box<int64>>=[box(42)];const out=arrayBoxMap(xs,Convert);return arrayRead(out,0).value=="42"?42:0;}`,
		`function Convert(this:string,v:int64):[1]string{return [this+formatInteger(v)];}function result():int64{const xs:Array<Box<int64>>=[box(42)];const prefix="tag";const out=arrayBoxFlatMap(xs,prefix.Convert);return arrayRead(out,0).value=="tag42"?42:0;}`,
		`type H={items:Array<Box<int64>>};function MapValues(h:H):Array<int64>{return arrayBoxMap(h.items,(v:int64):int64=>v+1);}function Forward(h:H):Array<int64>{return MapValues(h);}function result():int64{const xs:Array<Box<int64>>=[box(41)];const h:H={items:xs};const out=Forward(h);return arrayBoxRead(h.items,0).value==41?arrayRead(out,0).value:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(42)];return {items:xs};}function result():int64{const out=arrayBoxFlatMap(Make().items,(v:int64):[1]int64=>[v]);return arrayRead(out,0).value;}`,
		`function Identity(v:int64):int64{return v;}function MapValues(xs:Array<Box<int64>>,cb:(v:int64)=>int64):Array<int64>{return arrayBoxMap(xs,cb??Identity);}function result():int64{const xs:Array<Box<int64>>=[box(42)];const out=MapValues(xs,null);return arrayRead(out,0).value;}`,
		`type Item={value:int64;trail:Array<string>};function Values():Array<Item>{const xs:Array<Box<int64>>=[box(42)];return arrayBoxMap(xs,(v:int64):Item=>({value:v,trail:[formatInteger(v)]}));}function result():int64{const out=Values();const first=arrayRead(out,0).value;return first.value==42&&arrayRead(first.trail,0).value=="42"?42:0;}`,
		`function result():int64{const suffix="long-copy-capture\0雪-and-owned-text";const xs:Array<Box<string>>=[box("a"),box("b")];let out=arrayBoxMap(xs,(v:string):string=>v+suffix);const before=arrayRead(out,1).value;const changed=arrayWrite(out,0,"changed");out=changed.value;const flat=arrayBoxFlatMap(xs,(v:string):[2]string=>[v,suffix]);return changed.ok&&arrayRead(out,0).value=="changed"&&before=="b"+suffix&&arrayBoxRead(xs,0).value=="a"&&arrayRead(flat,2).value=="b"&&arrayRead(flat,3).value==suffix?42:0;}`,
		`function result():int64{const xs:Array<Box<boolean>>=[box(true),box(false),box(true)];const out=arrayBoxFlatMap(xs,(v:boolean):Array<boolean>=>v?[true,false]:[]);return len(out)==4&&arrayRead(out,0).value&&!arrayRead(out,1).value&&arrayRead(out,2).value&&!arrayRead(out,3).value?42:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(41)];const mapped=arrayBoxMap(xs,(v:int64):[2]int64=>[v,v+1]);const flat=arrayBoxFlatMap(xs,(v:int64):[1][2]int64=>[[v,v+1]]);return len(mapped)==1&&len(flat)==1&&arrayRead(mapped,0).value[1]==42&&arrayRead(flat,0).value[1]==42?42:0;}`,
		`function Fill<T extends comparable>(xs:Array<Box<int64>>,value:T):Array<T>{const seed=value;return arrayBoxFlatMap(xs,(v:int64):[2]T=>[seed,seed]);}function result():int64{const xs:Array<Box<int64>>=[box(1)];const out=Fill(xs,"value");return len(out)==2&&arrayRead(out,0).value=="value"&&arrayRead(out,1).value=="value"?42:0;}`,
	}
}

func ownedArrayMapModules() map[string]string {
	return map[string]string{
		"map.kirsrc":  `export type Owners=Array<Box<int64>>;function Identity(v:int64):int64{return v;}function Pair(v:int64):[2]int64{return [v,v];}export function MapValues(xs:Owners):Array<int64>{return arrayBoxMap(xs,Identity);}export function Flat(xs:Owners):Array<int64>{return arrayBoxFlatMap(xs,Pair);}`,
		"api.kirsrc":  `export {Owners,MapValues,Flat} from "./map.kirsrc";`,
		"main.kirsrc": `import {Owners,MapValues,Flat} from "./api.kirsrc";function result():int64{const xs:Owners=[box(42)];const mapped=MapValues(xs);const flat=Flat(xs);return len(mapped)==1&&len(flat)==2&&arrayRead(mapped,0).value==42&&arrayRead(flat,1).value==42&&arrayBoxRead(xs,0).value==42?42:0;}`,
	}
}

func ownedArrayMapBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[];const moved=xs;const out=arrayBoxMap(xs,(v:int64):int64=>v);return len(out);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];const cb:(v:int64)=>int64=null;const out=arrayBoxMap(xs,cb);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,(v:boolean):int64=>0);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,(v:int64,i:uint64):int64=>v);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,(v:int64):Box<int64>=>box(v));return len(out);}`, true},
		{`type Item={owner:Box<int64>};function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,(v:int64):Item=>({owner:box(v)}));return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxFlatMap(xs,(v:int64):int64=>v);return len(out);}`, true},
		{`function Owners(v:int64):Array<Box<int64>>{return [box(v)];}function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxFlatMap(xs,Owners);return len(out);}`, true},
		{`function Nothing(v:int64):void{}function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,Nothing);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const owner=box(1);const out=arrayBoxMap(xs,(v:int64):int64=>v+boxRead(owner));return len(out);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,(v:int64):int64=>arrayBoxPop(xs).value);return len(out);}`, true},
		{`function result():int64{const xs:Array<int64> = [];const out=arrayBoxMap(xs,(v:int64):int64=>v);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap<int64>(xs,(v:int64):int64=>v);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];let cb=(v:int64):int64=>v;const out=arrayBoxMap(xs,cb);return len(out);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const out=arrayBoxMap(xs,(v:int64,i:int64,j:int64):int64=>v);return len(out);}`, true},
	}
}

func TestCPPFrontendOwnedArrayMapShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayMapModules()}
	for _, s := range ownedArrayMapShapes() {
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

func TestCPPFrontendOwnedArrayMapRejections(t *testing.T) {
	for i, c := range ownedArrayMapBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid map accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayMapCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayMapFiles(), false)
	add(ownedArrayMapModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayMapAllocationSource}, false)
	for _, s := range ownedArrayMapShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayMapBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: fourteen valid, one downstream ownership rejection, fourteen frontend rejections", len(cases))
}
