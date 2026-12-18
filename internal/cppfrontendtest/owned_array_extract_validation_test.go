package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayExtractionShapes() []string {
	return []string{
		`function Make():Array<Box<int64>>{return [box(42)];}function result():int64{return arrayBoxPop(Make()).value;}`,
		`type H={items:Array<Box<int64>>;tag:int64};function Take(h:H):int64{return arrayBoxShift(h.items).value;}function result():int64{const xs:Array<Box<int64>>=[box(42),box(7)];let h:H={items:xs,tag:0};const n=Take(h);return n+len(h.items)-1;}`,
		`function Pop(xs:Array<Box<int64>>):{ok:boolean;value:int64}{return arrayBoxPop(xs);}function Forward(xs:Array<Box<int64>>):int64{return Pop(xs).value;}function result():int64{let xs:Array<Box<int64>>=[box(1),box(42)];const n=Forward(xs);return len(xs)==1?n:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(10),box(20),box(12)];let n=0;while(len(xs)>0){n+=arrayBoxShift(xs).value;}return n;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(7),box(42)];return arrayBoxRemove(xs,len(xs)-1).value;}`,
	}
}

func ownedArrayExtractionModules() map[string]string {
	return map[string]string{
		"owners.kirsrc": `export type Owners=Array<Box<int64>>;export function Take(xs:Owners):{ok:boolean;value:int64}{return arrayBoxPop(xs);}`,
		"api.kirsrc":    `export {Owners,Take} from "./owners.kirsrc";`,
		"main.kirsrc":   `import {Owners,Take} from "./api.kirsrc";function result():int64{let xs:Owners=[box(7),box(42)];const n=Take(xs);return n.ok&&len(xs)==1?n.value:0;}`,
	}
}

type ownedArrayExtractionBadSource struct {
	source         string
	frontendReject bool
}

func ownedArrayExtractionBadSources() []ownedArrayExtractionBadSource {
	return []ownedArrayExtractionBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];return arrayBoxPop(xs).value;}`, false},
		{`function Take(xs:Array<Box<int64>>):int64{return arrayBoxShift(xs).value;}function result():int64{const xs:Array<Box<int64>>=[box(1)];return Take(xs);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];const ys=xs;return arrayBoxRemove(xs,0).value;}`, false},
		{`function F(a:Array<Box<int64>>,b:Array<Box<int64>>):int64{return arrayBoxPop(a).value+len(b);}function result():int64{let xs:Array<Box<int64>>=[box(1)];return F(xs,xs);}`, false},
		{`function result():int64{let xs:Array<int64>=[1];return arrayBoxPop(xs).value;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];return arrayBoxShift(xs,0).value;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];return arrayBoxRemove(xs,true).value;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];return arrayBoxRemove(xs,float64(0)).value;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];const b:Box<int64>=arrayBoxPop(xs).value;return boxRead(b);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];return arrayBoxPop<int64>(xs).value;}`, true},
	}
}

func TestCPPFrontendOwnedArrayExtractionShapes(t *testing.T) {
	files := []map[string]string{ownedArrayExtractionModules()}
	for _, s := range ownedArrayExtractionShapes() {
		files = append(files, map[string]string{"main.kirsrc": s})
	}
	for i, f := range files {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, f)
			cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}

func TestCPPFrontendOwnedArrayExtractionRejections(t *testing.T) {
	for i, s := range ownedArrayExtractionBadSources() {
		out, err := generateCPPImport(t, s.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid extraction accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayExtractionCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayExtractionFiles(), false)
	add(ownedArrayExtractionModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayExtractionAllocationSource}, false)
	for _, s := range ownedArrayExtractionShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, s := range ownedArrayExtractionBadSources() {
		add(map[string]string{"main.kirsrc": s.source}, s.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 8 valid programs, 4 downstream rejections and 6 frontend rejections", len(cases))
}
