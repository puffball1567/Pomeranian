package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayInsertShapes() []string {
	return []string{
		`function result():int64{let xs:Array<Box<int64>>=[];for(let i:int64=0;i<42;i++){arrayBoxPush(xs,box(i));}return len(xs);}`,
		`function Add(xs:Array<Box<int64>>,p:Box<int64>):boolean{return arrayBoxInsert(xs,len(xs),p);}function Forward(xs:Array<Box<int64>>,p:Box<int64>):boolean{return Add(xs,p);}function result():int64{let xs:Array<Box<int64>>=[];const p:Box<int64>=box(42);const ok=Forward(xs,p);return ok?arrayBoxRead(xs,0).value:0;}`,
		`type H={a:Array<Box<int64>>;b:Array<Box<int64>>};function Change(h:H):boolean{const i=arrayBoxInsert(h.a,len(h.a),box(7));const t=arrayBoxTransferRange(h.a,h.b,0,len(h.b));return i&&t;}function result():int64{const a:Array<Box<int64>>=[];const b:Array<Box<int64>>=[box(42)];let h:H={a:a,b:b};const ok=Change(h);return ok&&len(h.b)==0?arrayBoxRead(h.a,1).value:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(42)];return {items:xs};}function result():int64{let d:Array<Box<int64>>=[];const ok=arrayBoxTransferRange(d,Make().items,0,1);return ok?arrayBoxRead(d,0).value:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[];return {items:xs};}function result():int64{const a=arrayBoxPush(Make().items,box(7));const b=arrayBoxInsert(Make().items,0,box(9));return a&&b?42:0;}`,
		`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(7),box(42),box(9)];const a=arrayBoxTransferRange(d,s,uint8(1),uint8(1));const b=arrayBoxInsert(d,uint8(1),box(7));const c=arrayBoxTransferRange(d,s,0,uint64(18446744073709551615));return a&&b&&!c&&len(s)==2?arrayBoxRead(d,0).value:0;}`,
		`function result():int64{let a:Array<Box<int64>>=[];let b:Array<Box<int64>>=[];const x=arrayBoxTransferRange(a,b,0,0);const y=arrayBoxTransferRange(a,a,0,0);const z=arrayBoxTransferRange(a,b,1,0);return x&&!y&&!z?42:0;}`,
	}
}

func ownedArrayInsertModules() map[string]string {
	return map[string]string{
		"owners.kirsrc": `export type Owners=Array<Box<int64>>;export function Push(xs:Owners,p:Box<int64>):boolean{return arrayBoxPush(xs,p);}export function Insert(xs:Owners,p:Box<int64>):boolean{return arrayBoxInsert(xs,0,p);}export function Range(d:Owners,s:Owners):boolean{return arrayBoxTransferRange(d,s,0,len(s));}`,
		"api.kirsrc":    `export {Owners,Push,Insert,Range} from "./owners.kirsrc";`,
		"main.kirsrc":   `import {Owners,Push,Insert,Range} from "./api.kirsrc";function result():int64{let d:Owners=[];let s:Owners=[];const p=Push(s,box(42));const i=Insert(d,box(7));const r=Range(d,s);return p&&i&&r&&len(s)==0?arrayBoxRead(d,1).value:0;}`,
	}
}

func ownedArrayInsertBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[];arrayBoxPush(xs,box(1));return 0;}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];arrayBoxInsert(xs,0,box(1));return 0;}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p:Box<int64>=box(42);const ok=arrayBoxInsert(xs,-1,p);return boxRead(p);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p:Box<int64>=box(42);arrayBoxPush(xs,p);arrayBoxPush(xs,p);return 0;}`, false},
		{`function result():int64{const d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[];arrayBoxTransferRange(d,s,0,0);return 0;}`, false},
		{`function Index(s:Array<Box<int64>>):int64{return arrayBoxPop(s).value;}function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(1)];arrayBoxTransferRange(d,s,0,Index(s));return 0;}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];arrayBoxPush(xs,box(true));return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];arrayBoxInsert(xs,true,box(1));return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];arrayBoxPush(xs);return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];arrayBoxInsert<int64>(xs,0,box(1));return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<boolean>>=[];arrayBoxTransferRange(d,s,0,0);return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[];arrayBoxTransferRange(d,s,0);return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[];arrayBoxTransferRange(d,s,0,float64(1));return 0;}`, true},
		{`function result():int64{let xs:Array<int64> = [];arrayBoxInsert(xs,0,box(1));return 0;}`, true},
	}
}

func TestCPPFrontendOwnedArrayInsertionShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayInsertModules()}
	for _, s := range ownedArrayInsertShapes() {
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

func TestCPPFrontendOwnedArrayInsertionRejections(t *testing.T) {
	for i, c := range ownedArrayInsertBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid insertion accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayInsertionCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayInsertFiles(), false)
	add(ownedArrayInsertModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayInsertionAllocationSource}, false)
	for _, s := range ownedArrayInsertShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayInsertBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 10 valid, 6 downstream ownership rejection and 8 frontend rejection programs", len(cases))
}
