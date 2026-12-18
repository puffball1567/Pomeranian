package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArraySegmentShapes() []string {
	return []string{
		`function result():int64{let xs:Array<Box<int64>>=[box(1),box(20),box(22)];const out=xs.extract(xs.read(0).value);const rotated=xs.rotateAt(0);const erased=xs.erase(0);return len(out)==2&&out.read(0).value+out.read(1).value==42&&rotated==1&&erased==1&&len(xs)==0?42:0;}`,
		`function result():int64{let xs:Array<Box<float64>>=[box(bitCast<float64>(uint64(9221120237041090561))),box(-0.0),box(0.0)];const n=xs.rotateAt(1);const out=xs.extract(1,3);const bits=bitCast<uint64>(xs.read(0).value);const erased=xs.erase(0);return n==3&&bits==uint64(9223372036854775808)&&erased==1&&bitCast<uint64>(out.read(0).value)==uint64(0)&&bitCast<uint64>(out.read(1).value)==uint64(9221120237041090561)?42:0;}`,
		`type H={items:Array<Box<string>>};function Make():H{return {items:[box("first-long-owned-string-012345678901234567890"),box("second")]};}function result():int64{let out=Make().items.extract(0);const n=out.rotateAt(-1);const erased=out.erase(0,1);return n==2&&erased==1&&out.read(0).value=="first-long-owned-string-012345678901234567890"?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(1),box(20),box(22)];}function Start(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 1;}function End(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 3;}function result():int64{let c=box(0);const out=Input(c).extract(Start(c),End(c));const before=boxRead(c);const rotated=Input(c).rotateAt(0);return before==123&&boxRead(c)==1231&&rotated==3&&out.read(0).value+out.read(1).value==42?42:0;}`,
		`type H={items:Array<Box<int64>>};function Take(h:H):Array<Box<int64>>{return h.items.extract(0,2);}function result():int64{let h:H={items:[box(20),box(22),box(7)]};const out=Take(h);return len(h.items)==1&&h.items.read(0).value==7&&out.read(0).value+out.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(20),box(22),box(7)];const first=xs.extract(0,2);const last=xs.extract(0);const restored=concat(first,last);return len(xs)==0&&len(restored)==3&&restored.read(0).value+restored.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(10),box(12),box(20)];let total:int64=0;for(let i=0;i<3;i++){const part=xs.extract(0,1);total+=part.read(0).value;}return len(xs)==0?total:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(7),box(20),box(22)];xs=xs.extract(1);return len(xs)==2?xs.read(0).value+xs.read(1).value:0;}`,
	}
}
func ownedArraySegmentModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export function Take(a:Owners):Owners{return a.extract(0,2);}export function Erase(a:Owners):int64{return a.erase(0);}export function Rotate(a:Owners):int64{return a.rotateAt(-1);}`,
		"api.kirsrc":    `export {Owners,Take,Erase,Rotate} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Take,Erase,Rotate} from "./api.kirsrc";function result():int64{let a:Owners=[box(20),box(22),box(7)];let b=Take(a);const r=Rotate(b);const n=Erase(a);return r==2&&n==1&&len(a)==0&&b.read(0).value+b.read(1).value==42?42:0;}`,
	}
}
func ownedArraySegmentBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const a:Array<Box<int64>>=[box(1)];const b=a.extract(0);return len(b);}`, false},
		{`function result():int64{const a:Array<Box<int64>>=[box(1)];return a.erase(0);}`, false},
		{`function result():int64{const a:Array<Box<int64>>=[box(1)];return a.rotateAt(0);}`, false},
		{`function result():int64{let a:Array<Box<int64>>=[box(1)];const b=a;const c=a.extract(0);return len(b)+len(c);}`, false},
		{`function Change(a:Array<Box<int64>>):int64{return a.erase(0);}function result():int64{let a:Array<Box<int64>>=[box(1)];const b=a.extract(Change(a));return len(b);}`, false},
		{`function result():int64{let a:Array<Box<int64>>=[];const b=a.extract(uint64(0));return len(b);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.erase(0,1.0);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.rotateAt(0,1);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];const b=a.extract();return len(b);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];const b=a.extract<int64>(0);return len(b);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];const f=a.extract;return 0;}`, true},
		{`function result():int64{return arrayBoxEraseRange([1,2],0);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];const n:int64=a.extract(0);return n;}`, true},
	}
}
func TestCPPFrontendOwnedArraySegmentsShapes(t *testing.T) {
	graphs := []map[string]string{ownedArraySegmentModules()}
	for _, s := range ownedArraySegmentShapes() {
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
func TestCPPFrontendOwnedArraySegmentsRejections(t *testing.T) {
	for i, c := range ownedArraySegmentBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid segment accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArraySegmentsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArraySegmentFiles(false), false)
	add(ownedArraySegmentFiles(true), false)
	add(ownedArraySegmentModules(), false)
	add(map[string]string{"main.kirsrc": ownedArraySegmentAllocationSource}, false)
	for _, s := range ownedArraySegmentShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArraySegmentBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: accepted source programs, downstream ownership rejections and frontend rejections", len(cases))
}
