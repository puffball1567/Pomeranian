package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func stringOwnerShapes() []string {
	return []string{
		`function result():int64{let p:Box<string>=box("abc");const first=boxRead(p);boxWrite(p,"changed");return first=="abc"&&boxRead(p)=="changed"?42:0;}`,
		`function result():int64{let p=box("🐱\0long-independent-string-01234567890123456789");let seen="";{const r=boxRef(p);seen=refRead(r).value;}boxWrite(p,"different");return seen=="🐱\0long-independent-string-01234567890123456789"?42:0;}`,
		`function Make():Box<string>{return box("forty-two");}function Take(p:Box<string>):string{const local=p;return boxRead(local);}function result():int64{const p=Make();const text=Take(p);return text=="forty-two"?42:0;}`,
		`function result():int64{let xs:Array<Box<string>>=[];arrayBoxPush(xs,box("old"));arrayBoxInsert(xs,0,box("hello"));const suffix="!";const changed=arrayBoxTransform(xs,(v:string):string=>v+suffix);const matches=arrayBoxCountIf(xs,(v:string):boolean=>v=="hello!");const removed=arrayBoxRetain(xs,(v:string):boolean=>v=="hello!");return changed==2&&matches==1&&removed==1&&arrayBoxRead(xs,0).value=="hello!"?42:0;}`,
		`function result():int64{let a:Array<Box<string>>=[box("a")];let b:Array<Box<string>>=[box("b"),box("answer")];const moved=arrayBoxTransferRange(a,b,1,1);const shifted=arrayBoxShift(a);const popped=arrayBoxPop(a);return moved&&shifted.value=="a"&&popped.value=="answer"&&len(b)==1?42:0;}`,
		`type H={items:Array<Box<string>>;text:Box<string>};function Make():H{const xs:Array<Box<string>>=[box("answer")];return {items:xs,text:box("tag")};}function result():int64{const s=arrayBoxRead(Make().items,0).value;const t=boxRead(Make().text);return s=="answer"&&t=="tag"?42:0;}`,
	}
}

func stringOwnerModules() map[string]string {
	return map[string]string{
		"text.kirsrc": `export type Text=Box<string>;export type TextRef=Ref<string>;export type Texts=Array<Text>;export function Make(v:string):Text{return box(v);}export function Read(v:Text):string{return boxRead(v);}export function View(r:TextRef):string{return refRead(r).value;}export function Write(v:Text,text:string):void{boxWrite(v,text);}`,
		"api.kirsrc":  `export {Text,TextRef,Texts,Make,Read,View,Write} from "./text.kirsrc";`,
		"main.kirsrc": `import {Text,TextRef,Texts,Make,Read,View,Write} from "./api.kirsrc";function result():int64{let p:Text=Make("first");let snapshot="";{const r:TextRef=boxRef(p);snapshot=View(r);}Write(p,"second");let xs:Texts=[p];return snapshot=="first"&&arrayBoxRead(xs,0).value=="second"?42:0;}`,
	}
}

func stringOwnerBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const p=box("a");boxWrite(p,"b");return 0;}`, false},
		{`function result():int64{let p=box("a");const r=boxRef(p);boxWrite(p,"b");return len(refRead(r).value);}`, false},
		{`function Take(p:Box<string>):string{const q=p;return boxRead(q);}function result():int64{const p=box("a");const s=Take(p);return len(boxRead(p));}`, false},
		{`function Escape(p:Box<string>):Ref<string>{return boxRef(p);}function result():int64{return 0;}`, false},
		{`function result():int64{let xs:Array<Box<string>>=[box("a")];const moved=xs;return len(xs);}`, false},
		{`function result():int64{const xs:Array<Box<string>>=[];arrayBoxPush(xs,box("a"));return 0;}`, false},
		{`type Bad=BoundedBox<string>;function result():int64{return 0;}`, true},
		{`type Bad=SharedBox<string>;function result():int64{return 0;}`, true},
		{`type Bad=WeakBox<string>;function result():int64{return 0;}`, true},
		{`type Bad=Box<Array<string>>;function result():int64{return 0;}`, true},
		{`function result():int64{let p=box("a");boxWrite(p,1);return 0;}`, true},
		{`export type Escaping={view:Ref<string>};function result():int64{return 0;}`, true},
	}
}

func TestCPPFrontendStringOwnerShapes(t *testing.T) {
	graphs := []map[string]string{stringOwnerModules()}
	for _, s := range stringOwnerShapes() {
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

func TestCPPFrontendStringOwnerRejections(t *testing.T) {
	for i, c := range stringOwnerBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid string owner accepted", i, err)
		}
	}
}

func TestCPPFrontendStringOwnerCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": stringOwnerSource}, false)
	add(stringOwnerModules(), false)
	add(map[string]string{"main.kirsrc": stringOwnerAllocationSource}, false)
	for _, s := range stringOwnerShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range stringOwnerBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 9 valid, 6 downstream ownership rejections, 6 frontend type rejections", len(cases))
}
