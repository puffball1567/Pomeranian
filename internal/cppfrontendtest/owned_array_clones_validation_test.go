package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayCloneShapes() []string {
	return []string{
		`function result():int64{const xs:Array<Box<int64>>=[];const a=xs.clone();const b=xs.cloneRange(-1);const c=xs.toValues();return len(xs)+len(a)+len(b)+len(c)==0?42:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(20),box(22)];let total:int64=0;for(let i=0;i<3;i++){const copy=xs.clone();total+=copy.read(0).value+copy.read(1).value;}return len(xs)==2?total/3:0;}`,
		`type H={items:Array<Box<int64>>};function Copy(h:H):Array<Box<int64>>{return h.items.clone();}function result():int64{let h:H={items:[box(20),box(22)]};const ys=Copy(h);const changed=arrayBoxWrite(h.items,0,1);return changed?ys.read(0).value+ys.read(1).value:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(20),box(22)];let ys=xs.clone();const changed=arrayBoxWrite(ys,0,2);return changed&&xs.read(0).value==20?xs.read(0).value+xs.read(1).value:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1),box(20),box(22)];const ys=xs.cloneRange(-2);return len(xs)==3?ys.read(0).value+ys.read(1).value:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{return {items:[box(20),box(22)]};}function result():int64{const copy=Make().items.clone();return copy.read(0).value+copy.read(1).value;}`,
		`function Total(xs:Array<Box<int64>>):int64{return xs.read(0).value+xs.read(1).value;}function result():int64{const xs:Array<Box<int64>>=[box(20),box(22)];return Total(xs.clone());}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(20),box(22)];xs=xs.clone();const ys=true?xs.cloneRange(0):xs.clone();return ys.read(0).value+ys.read(1).value;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(20),box(22)];}function Start(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 0;}function End(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 2;}function result():int64{let c=box(0);const ys=Input(c).cloneRange(Start(c),End(c));return boxRead(c)==123?ys.read(0).value+ys.read(1).value:0;}`,
		`function result():int64{let xs:Array<Box<string>>=[box("long-owned-word-012345678901234567890"),box("other-long-owned-word-012345678901234567890")];let copy=xs.clone();const values=xs.toValues();const a=arrayBoxWrite(copy,0,"changed-copy");const b=arrayBoxWrite(xs,1,"changed-source");return a&&b&&values.read(0).value=="long-owned-word-012345678901234567890"&&values.read(1).value=="other-long-owned-word-012345678901234567890"&&copy.read(1).value==values.read(1).value?42:0;}`,
		`function result():int64{const xs:Array<Box<float64>>=[box(-0.0),box(bitCast<float64>(uint64(9221120237041090561)))];const ys=xs.clone();const vs=xs.toValues();return bitCast<uint64>(ys.read(0).value)==uint64(9223372036854775808)&&bitCast<uint64>(vs.read(1).value)==uint64(9221120237041090561)?42:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(20),box(22)];const copy=xs.cloneRange(xs.read(0).value-20);return copy.read(0).value+copy.read(1).value;}`,
	}
}
func ownedArrayCloneModules() map[string]string {
	return map[string]string{
		"api.kirsrc":  `export type Owners=Array<Box<int64>>;export function Copy(xs:Owners):Owners{return xs.clone();}export function Snapshot(xs:Owners):Array<int64>{return xs.toValues();}`,
		"main.kirsrc": `import {Owners,Copy,Snapshot} from "./api.kirsrc";function result():int64{const xs:Owners=[box(20),box(22)];const copy=Copy(xs);const values=Snapshot(copy);return values.read(0).value+values.read(1).value;}`,
	}
}
func ownedArrayCloneBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const moved=xs;const copy=xs.clone();return len(copy)+len(moved);}`, false},
		{`function Change(xs:Array<Box<int64>>):int64{return xs.erase(0);}function result():int64{let xs:Array<Box<int64>>=[box(42)];const copy=xs.cloneRange(Change(xs));return len(copy);}`, false},
		{`function Consume(xs:Array<Box<int64>>):int64{const moved=xs;return len(moved);}function result():int64{let xs:Array<Box<int64>>=[box(42)];const copy=xs.cloneRange(Consume(xs));return len(copy);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const copy=xs.clone(0);return len(copy);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const copy=xs.cloneRange();return len(copy);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const copy=xs.cloneRange(uint64(0));return len(copy);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const copy=xs.toValues(0);return len(copy);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const copy=xs.clone<int64>();return len(copy);}`, true},
		{`function result():int64{const copy=arrayBoxClone([1,2]);return len(copy);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const copy:Array<Box<int64>>=xs.toValues();return len(copy);}`, true},
	}
}
func TestCPPFrontendOwnedArrayClonesShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayCloneModules()}
	for _, s := range ownedArrayCloneShapes() {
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
func TestCPPFrontendOwnedArrayClonesRejections(t *testing.T) {
	for i, c := range ownedArrayCloneBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid clone accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayClonesCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayCloneFiles(false), false)
	add(ownedArrayCloneFiles(true), false)
	add(ownedArrayCloneModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayCloneAllocationSource}, false)
	for _, s := range ownedArrayCloneShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayCloneBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler inputs", len(cases))
}
