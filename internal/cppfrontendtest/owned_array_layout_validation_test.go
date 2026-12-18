package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayLayoutShapes() []string {
	return []string{
		`function Make():Array<Box<int64>>{return [box(42)];}function result():int64{return arrayBoxClear(Make())+41;}`,
		`type H={items:Array<Box<int64>>;tag:int64};function Change(h:H):void{arrayBoxSwap(h.items,0,1);arrayBoxMove(h.items,2,1);arrayBoxTruncate(h.items,1);}function result():int64{const xs:Array<Box<int64>>=[box(7),box(42),box(9)];let h:H={items:xs,tag:0};Change(h);return arrayBoxRead(h.items,0).value;}`,
		`function Clear(xs:Array<Box<int64>>):int64{return arrayBoxClear(xs);}function Forward(xs:Array<Box<int64>>):int64{return Clear(xs);}function result():int64{let xs:Array<Box<int64>>=[box(1),box(2),box(3)];const count=Forward(xs);xs=append(xs,box(42));return count==3?arrayBoxPop(xs).value:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(42),box(7)];const s=arrayBoxSwap(xs,0,len(xs)-1);const m=arrayBoxMove(xs,len(xs)-1,0);const t=arrayBoxTruncate(xs,1);return s&&m&&t?arrayBoxRead(xs,0).value:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(42),box(7)];for(let i=0;i<42;i++){arrayBoxSwap(xs,0,1);arrayBoxMove(xs,0,0);}return arrayBoxRead(xs,0).value;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(42)];const s=arrayBoxSwap(xs,uint64(18446744073709551615),uint8(0));const m=arrayBoxMove(xs,uint8(0),uint64(18446744073709551615));const t=arrayBoxTruncate(xs,uint64(18446744073709551615));const z=arrayBoxTruncate(xs,uint8(1));return !s&&!m&&!t&&z?arrayBoxRead(xs,0).value:0;}`,
	}
}

func ownedArrayLayoutModules() map[string]string {
	return map[string]string{
		"owners.kirsrc": `export type Owners=Array<Box<int64>>;export function Swap(xs:Owners):boolean{return arrayBoxSwap(xs,0,1);}export function Move(xs:Owners):boolean{return arrayBoxMove(xs,1,0);}export function Cut(xs:Owners):boolean{return arrayBoxTruncate(xs,1);}export function Clear(xs:Owners):int64{return arrayBoxClear(xs);}`,
		"api.kirsrc":    `export * from "./owners.kirsrc";`,
		"main.kirsrc":   `import {Owners,Swap,Move,Cut,Clear} from "./api.kirsrc";function result():int64{let xs:Owners=[box(42),box(7)];const s=Swap(xs);const m=Move(xs);const c=Cut(xs);const value=arrayBoxRead(xs,0).value;const n=Clear(xs);return s&&m&&c&&n==1&&len(xs)==0?value:0;}`,
	}
}

type ownedArrayLayoutBadSource struct {
	source         string
	frontendReject bool
}

func ownedArrayLayoutBadSources() []ownedArrayLayoutBadSource {
	return []ownedArrayLayoutBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];arrayBoxSwap(xs,0,0);return 0;}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];return arrayBoxClear(xs);}`, false},
		{`function Cut(xs:Array<Box<int64>>):boolean{return arrayBoxTruncate(xs,0);}function result():int64{const xs:Array<Box<int64>>=[box(1)];const ok=Cut(xs);return 0;}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];const ys=xs;arrayBoxMove(xs,0,0);return 0;}`, false},
		{`function F(a:Array<Box<int64>>,b:Array<Box<int64>>):int64{return arrayBoxClear(a)+len(b);}function result():int64{let xs:Array<Box<int64>>=[box(1)];return F(xs,xs);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxSwap(xs,0);return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxClear(xs,0);return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxMove(xs,float64(0),0);return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxTruncate(xs,true);return 0;}`, true},
		{`function result():int64{let xs:Array<int64>=[1];arrayBoxClear(xs);return 0;}`, true},
		{`function result():int64{let x=box(1);arrayBoxClear(x);return 0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxSwap<int64>(xs,0,0);return 0;}`, true},
	}
}

func TestCPPFrontendOwnedArrayLayoutShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayLayoutModules()}
	for _, s := range ownedArrayLayoutShapes() {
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

func TestCPPFrontendOwnedArrayLayoutRejections(t *testing.T) {
	for i, c := range ownedArrayLayoutBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid layout operation accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayLayoutCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayLayoutFiles(), false)
	add(ownedArrayLayoutModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayLayoutAllocationSource}, false)
	for _, s := range ownedArrayLayoutShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayLayoutBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 9 valid programs, 5 downstream ownership rejections, 7 frontend type/syntax rejections", len(cases))
}
