package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayCallbackShapes() []string {
	return []string{
		`function Keep(v:int64):boolean{return v==42;}function result():int64{const xs:Array<Box<int64>>=[box(7),box(42)];return arrayBoxCountIf(xs,Keep)==1?arrayBoxRead(xs,1).value:0;}`,
		`function Identity<T>(v:T):T{return v;}function Keep<T>(v:T,i:int64):boolean{return i==1;}function result():int64{let xs:Array<Box<int64>>=[box(7),box(42),box(9)];const n=arrayBoxTransform(xs,Identity);const r=arrayBoxRetain(xs,Keep);return n==3&&r==2?arrayBoxRead(xs,0).value:0;}`,
		`function Keep(v:int64):boolean{return v==42;}function Keep(v:boolean):boolean{return v;}function result():int64{let xs:Array<Box<int64>>=[box(7),box(42)];const r=arrayBoxRetain(xs,Keep);return r==1?arrayBoxRead(xs,0).value:0;}`,
		`type H={items:Array<Box<int64>>;tag:int64};function Change(h:H):int64{return arrayBoxTransform(h.items,(v:int64):int64=>v+1);}function Forward(h:H):int64{return Change(h);}function result():int64{const xs:Array<Box<int64>>=[box(41)];let h:H={items:xs,tag:0};const n=Forward(h);return n==1?arrayBoxRead(h.items,0).value:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(42)];return {items:xs};}function result():int64{const n=arrayBoxCountIf(Make().items,(v:int64):boolean=>v==42);const r=arrayBoxRetain(Make().items,(v:int64):boolean=>false);return n==1&&r==1?42:0;}`,
		`function Keep(this:string,v:int64,i:int64):boolean{return len(this)==3&&i==1;}function result():int64{let xs:Array<Box<int64>>=[box(7),box(42)];const key="key";const n=arrayBoxRetain(xs,key.Keep);return n==1?arrayBoxRead(xs,0).value:0;}`,
		`function Keep(v:int64):boolean{return true;}function Count(xs:Array<Box<int64>>,cb:(v:int64)=>boolean):int64{return arrayBoxCountIf(xs,cb??Keep);}function result():int64{const xs:Array<Box<int64>>=[box(42)];return Count(xs,null)==1?arrayBoxRead(xs,0).value:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(40)];const n=arrayBoxCountIf(xs,(v:int64):boolean=>true);const bump=n+1;const adjust=(v:int64):int64=>v+bump;const r=arrayBoxTransform(xs,adjust);return r==1?arrayBoxRead(xs,0).value:0;}`,
	}
}

func ownedArrayCallbackModules() map[string]string {
	return map[string]string{
		"owners.kirsrc": `export type Owners=Array<Box<int64>>;function Step(v:int64):int64{return v+1;}function Keep(v:int64):boolean{return v==42;}export function Update(xs:Owners):int64{return arrayBoxTransform(xs,Step);}export function Retain(xs:Owners):int64{return arrayBoxRetain(xs,Keep);}export function Count(xs:Owners):int64{return arrayBoxCountIf(xs,Keep);}`,
		"api.kirsrc":    `export {Owners,Update,Retain,Count} from "./owners.kirsrc";`,
		"main.kirsrc":   `import {Owners,Update,Retain,Count} from "./api.kirsrc";function result():int64{let xs:Owners=[box(41),box(7)];const u=Update(xs);const r=Retain(xs);const n=Count(xs);return u==2&&r==1&&n==1?arrayBoxRead(xs,0).value:0;}`,
	}
}

func ownedArrayCallbackBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];return arrayBoxTransform(xs,(v:int64):int64=>v);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];return arrayBoxRetain(xs,(v:int64):boolean=>true);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];const moved=xs;return arrayBoxCountIf(xs,(v:int64):boolean=>true);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];const p=box(42);return arrayBoxRetain(xs,(v:int64):boolean=>boxRead(p)==v);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];return arrayBoxTransform(xs,(v:int64):int64=>arrayBoxPop(xs).value);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const cb:(v:int64)=>boolean=null;return arrayBoxRetain(xs,cb);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxRetain(xs,(v:boolean):boolean=>v);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxTransform(xs,(v:int64):boolean=>true);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxRetain(xs,(v:int64,i:uint64):boolean=>true);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxCountIf(xs);}`, true},
		{`function result():int64{let xs:Array<int64> = [];return arrayBoxRetain(xs,(v:int64):boolean=>true);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxTransform<int64>(xs,(v:int64):int64=>v);}`, true},
	}
}

func TestCPPFrontendOwnedArrayCallbackShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayCallbackModules()}
	for _, s := range ownedArrayCallbackShapes() {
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

func TestCPPFrontendOwnedArrayCallbackRejections(t *testing.T) {
	for i, c := range ownedArrayCallbackBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid callback accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayCallbackCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayCallbackFiles(), false)
	add(ownedArrayCallbackModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayCallbackAllocationSource}, false)
	for _, s := range ownedArrayCallbackShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayCallbackBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 11 valid programs, 3 downstream ownership rejections and 9 frontend rejections", len(cases))
}
