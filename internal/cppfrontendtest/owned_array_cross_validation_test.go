package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayCrossShapes() []string {
	return []string{
		`function result():int64{let xs:Array<Box<int64>>=[box(7),box(42)];const a=arrayBoxTransfer(xs,xs,0);const b=arrayBoxTransferAll(xs,xs);const c=arrayBoxExchange(xs,xs,0,1);return !a&&!b&&c?arrayBoxRead(xs,0).value:0;}`,
		`type H={left:Array<Box<int64>>;right:Array<Box<int64>>};function Change(h:H):boolean{const x=arrayBoxExchange(h.left,h.right,0,0);const t=arrayBoxTransfer(h.left,h.right,0);return x&&t;}function result():int64{const a:Array<Box<int64>>=[box(42)];const b:Array<Box<int64>>=[box(7)];let h:H={left:a,right:b};const ok=Change(h);return ok&&len(h.left)==2&&len(h.right)==0?arrayBoxRead(h.left,1).value:0;}`,
		`type H={items:Array<Box<int64>>;tag:int64};function Make():H{const xs:Array<Box<int64>>=[box(42),box(7)];return {items:xs,tag:0};}function result():int64{let d:Array<Box<int64>>=[];const ok=arrayBoxTransfer(d,Make().items,0);return ok?arrayBoxRead(d,0).value:0;}`,
		`function Move(d:Array<Box<int64>>,s:Array<Box<int64>>):boolean{return arrayBoxTransferAll(d,s);}function Forward(d:Array<Box<int64>>,s:Array<Box<int64>>):boolean{return Move(d,s);}function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(42)];const ok=Forward(d,s);return ok&&len(s)==0?arrayBoxRead(d,0).value:0;}`,
		`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(42),box(7)];while(len(s)>0){arrayBoxTransfer(d,s,0);}return arrayBoxRead(d,0).value;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(42)];return arrayBoxCapacity(xs)>=len(xs)?arrayBoxRead(xs,0).value:0;}`,
		`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(7),box(42)];const r=arrayBoxReserve(d,uint8(4));const bad=arrayBoxTransfer(d,s,uint64(18446744073709551615));const ok=arrayBoxTransfer(d,s,len(s)-1);return r&&!bad&&ok?arrayBoxRead(d,0).value:0;}`,
	}
}

func ownedArrayCrossModules() map[string]string {
	return map[string]string{
		"owners.kirsrc": `export type Owners=Array<Box<int64>>;export function Transfer(d:Owners,s:Owners):boolean{return arrayBoxTransferAll(d,s);}export function Reserve(d:Owners):boolean{return arrayBoxReserve(d,8);}export function Capacity(d:Owners):int64{return arrayBoxCapacity(d);}`,
		"api.kirsrc":    `export {Owners,Transfer,Reserve,Capacity} from "./owners.kirsrc";`,
		"main.kirsrc":   `import {Owners,Transfer,Reserve,Capacity} from "./api.kirsrc";function result():int64{let d:Owners=[];let s:Owners=[box(42)];const r=Reserve(d);const n=Capacity(d);const t=Transfer(d,s);return r&&t&&Capacity(d)==n&&len(s)==0?arrayBoxRead(d,0).value:0;}`,
	}
}

type ownedArrayCrossBadSource struct {
	source         string
	frontendReject bool
}

func ownedArrayCrossBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(1)];arrayBoxTransfer(d,s,0);return 0;}`, false},
		{`function result():int64{let d:Array<Box<int64>>=[];const s:Array<Box<int64>>=[box(1)];arrayBoxTransfer(d,s,0);return 0;}`, false},
		{`function result():int64{const d:Array<Box<int64>>=[box(1)];arrayBoxReserve(d,8);return 0;}`, false},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(1)];const moved=s;arrayBoxTransfer(d,s,0);return 0;}`, false},
		{`function F(d:Array<Box<int64>>,s:Array<Box<int64>>):boolean{return arrayBoxTransferAll(d,s);}function result():int64{let d:Array<Box<int64>>=[box(1)];const ok=F(d,d);return 0;}`, false},
		{`function Index(s:Array<Box<int64>>):int64{return arrayBoxPop(s).value;}function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(0)];arrayBoxTransfer(d,s,Index(s));return 0;}`, false},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<boolean>>=[box(true)];arrayBoxTransferAll(d,s);return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(1)];arrayBoxExchange(d,s,0);return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(1)];arrayBoxTransfer(d,s,true);return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];arrayBoxReserve(d,float64(1));return 0;}`, true},
		{`function result():int64{let d:Array<int64>=[1];return arrayBoxCapacity(d);}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];arrayBoxCapacity(d,0);return 0;}`, true},
		{`function result():int64{let d:Array<Box<int64>>=[];let s:Array<Box<int64>>=[box(1)];arrayBoxTransfer<int64>(d,s,0);return 0;}`, true},
	}
}

func TestCPPFrontendOwnedArrayTransferShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayCrossModules()}
	for _, s := range ownedArrayCrossShapes() {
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

func TestCPPFrontendOwnedArrayTransferRejections(t *testing.T) {
	for i, c := range ownedArrayCrossBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid transfer accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayTransferCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayCrossFiles(), false)
	add(ownedArrayCrossModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayCrossAllocationSource}, false)
	for _, s := range ownedArrayCrossShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayCrossBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 10 valid programs, 6 downstream ownership rejections and 7 frontend type/syntax rejections", len(cases))
}
