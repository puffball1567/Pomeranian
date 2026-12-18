package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArraySpliceShapes() []string {
	return []string{
		`function result():int64{let xs:Array<Box<int64>>=[box(7),box(9)];const p=box(20);const q=box(22);let out=xs.splice(0,2,p,q);const r=out.removed.rotateAt(1);return out.ok&&r==2&&out.removed.read(0).value==9&&xs.read(0).value+xs.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<uint8>>=[box(uint8(1))];const out=xs.splice(0,1,box(20),box(22));return out.ok&&len(out.removed)==1&&out.removed.read(0).value==uint8(1)&&int64(xs.read(0).value)+int64(xs.read(1).value)==42?42:0;}`,
		`function result():int64{let xs:Array<Box<float64>>=[box(-0.0)];const out=xs.splice(0,1,box(bitCast<float64>(uint64(9221120237041090561))));return out.ok&&bitCast<uint64>(out.removed.read(0).value)==uint64(9223372036854775808)&&bitCast<uint64>(xs.read(0).value)==uint64(9221120237041090561)?42:0;}`,
		`type H={items:Array<Box<string>>};function Make():H{return {items:[box("long-owned-string-012345678901234567890")]};}function result():int64{let out=Make().items.splice(0,1,box("new"));const n=out.removed.rotateAt(0);return out.ok&&n==1&&out.removed.read(0).value=="long-owned-string-012345678901234567890"?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(7)];}function Start(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 0;}function Count(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 1;}function First(c:Box<int64>):Box<int64>{boxWrite(c,boxRead(c)*10+4);return box(20);}function Last(c:Box<int64>):Box<int64>{boxWrite(c,boxRead(c)*10+5);return box(22);}function result():int64{let c=box(0);const out=Input(c).splice(Start(c),Count(c),First(c),Last(c));return out.ok&&boxRead(c)==12345&&out.removed.read(0).value==7?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(1),box(20),box(22)];const out=xs.splice(xs.read(0).value);return out.ok&&len(xs)==1&&out.removed.read(0).value+out.removed.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(1),box(7)];let out=xs.splice(0,2,box(20),box(22));const removed=out.removed.extract(0);const restored=concat(removed,[box(9)]);return out.ok&&len(out.removed)==0&&len(restored)==3&&xs.read(0).value+xs.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(10),box(12),box(20)];let total:int64=0;for(let i=0;i<3;i++){const out=xs.splice(0,1);total+=out.removed.read(0).value;}return len(xs)==0?total:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(20),box(22)];const removed=xs.splice(0).removed;return len(xs)==0?removed.read(0).value+removed.read(1).value:0;}`,
		`type H={items:Array<Box<int64>>};function Replace(h:H):{ok:boolean;removed:Array<Box<int64>>}{return h.items.splice(0,2,box(20),box(22));}function result():int64{let h:H={items:[box(1),box(2)]};const out=Replace(h);return out.ok&&len(out.removed)==2&&h.items.read(0).value+h.items.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[];const p=box(21);const out=xs.splice(0,0,box(boxRead(p)),p);return out.ok&&len(xs)==2&&xs.read(0).value+xs.read(1).value==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice(0,0,box(10),box(12),box(8),box(12));return out.ok&&len(xs)==4&&len(out.removed)==0?xs.read(0).value+xs.read(1).value+xs.read(2).value+xs.read(3).value:0;}`,
		`type Owners=Array<Box<int64>>;function Choose(xs:Owners,flag:boolean):{ok:boolean;removed:Owners}{return flag?xs.splice(0,1,box(42)):xs.splice(1);}function result():int64{let xs:Owners=[box(20),box(22)];const out=Choose(xs,false);let ys:Owners=[box(7)];const other=Choose(ys,true);return out.ok&&other.ok&&other.removed.read(0).value==7&&ys.read(0).value==42?xs.read(0).value+out.removed.read(0).value:0;}`,
	}
}
func ownedArraySpliceModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export type Edit={ok:boolean;removed:Owners};export function Replace(a:Owners,p:Box<int64>,q:Box<int64>):Edit{return a.splice(0,2,p,q);}`,
		"api.kirsrc":    `export {Owners,Edit,Replace} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Edit,Replace} from "./api.kirsrc";function result():int64{let a:Owners=[box(1),box(2)];const edit:Edit=Replace(a,box(20),box(22));return edit.ok&&len(edit.removed)==2&&a.read(0).value+a.read(1).value==42?42:0;}`,
	}
}
func ownedArraySpliceBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];const out=xs.splice(0);return len(out.removed);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(1)];const moved=xs;const out=xs.splice(0);return len(out.removed)+len(moved);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p=box(42);const out=xs.splice(0,0,p,p);return len(out.removed);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p=box(42);const out=xs.splice(0,0,p);return out.ok?boxRead(p):0;}`, false},
		{`function Change(xs:Array<Box<int64>>):int64{return xs.erase(0);}function result():int64{let xs:Array<Box<int64>>=[box(1)];const out=xs.splice(Change(xs));return len(out.removed);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p=box(42);const out=xs.splice(0,0,p,box(boxRead(p)));return len(out.removed);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[box(42)];const out=xs.splice(0);const removed=out.removed;return len(removed);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice(uint64(0));return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice(0,1.0);return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice(0,0,box("bad"));return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice(0,0,42);return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice();return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out=xs.splice<int64>(0);return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const f=xs.splice;return 0;}`, true},
		{`function result():int64{const out=arrayBoxSplice([1,2],0);return len(out.removed);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const out:Array<Box<int64>>=xs.splice(0);return len(out);}`, true},
	}
}
func TestCPPFrontendOwnedArraySpliceShapes(t *testing.T) {
	graphs := []map[string]string{ownedArraySpliceModules()}
	for _, s := range ownedArraySpliceShapes() {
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
func TestCPPFrontendOwnedArraySpliceRejections(t *testing.T) {
	for i, c := range ownedArraySpliceBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid splice accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArraySpliceCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArraySpliceFiles(false), false)
	add(ownedArraySpliceFiles(true), false)
	add(ownedArraySpliceModules(), false)
	add(map[string]string{"main.kirsrc": ownedArraySpliceAllocationSource}, false)
	for _, s := range ownedArraySpliceShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArraySpliceBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: accepted programs, downstream ownership violations and frontend rejections", len(cases))
}
