package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayRangeShapes() []string {
	return []string{
		`function result():int64{let xs:Array<Box<int64>>=[box(1),box(2),box(3),box(4)];const a=xs.copyWithin(1,0,3);const b=xs.copyWithin(0,1);const c=xs.reverse();const d=xs.fill(xs.read(0).value,1,3);return a==3&&b==3&&c==4&&d==2&&xs.read(0).value==3&&xs.read(1).value==3&&xs.read(2).value==3&&xs.read(3).value==1?42:0;}`,
		`function result():int64{let xs:Array<Box<uint8>>=[box(uint8(1)),box(uint8(2))];const n=xs.fill(255);return n==2&&xs.read(0).value==uint8(255)&&xs.read(1).value==uint8(255)?42:0;}`,
		`function result():int64{let xs:Array<Box<float64>>=[box(0.0),box(1.0)];const n=xs.fill(bitCast<float64>(uint64(9221120237041090561)));const k=xs.copyWithin(1,0);const r=xs.reverse();return n==2&&k==1&&r==2&&bitCast<uint64>(xs.read(0).value)==uint64(9221120237041090561)&&bitCast<uint64>(xs.read(1).value)==uint64(9221120237041090561)?42:0;}`,
		`function result():int64{let xs:Array<Box<string>>=[box("long-first-owned-string-012345678901234567890"),box("second"),box("third")];const n=xs.fill(xs.read(0).value);const k=xs.copyWithin(1,0,2);arrayBoxWrite(xs,0,"changed");const r=xs.reverse();return n==3&&k==2&&r==3&&xs.read(0).value=="long-first-owned-string-012345678901234567890"&&xs.read(1).value=="long-first-owned-string-012345678901234567890"&&xs.read(2).value=="changed"?42:0;}`,
		`type H={items:Array<Box<int64>>};function Make():H{return {items:[box(1),box(2)]};}function Fill(h:H):int64{return h.items.fill(21);}function result():int64{let h=Make();const n=Fill(h);const r=Make().items.reverse();return n==2&&r==2&&h.items.read(0).value==21&&h.items.read(1).value==21?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(3),box(4)];}function Value(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 42;}function Start(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 0;}function End(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+4);return 1;}function result():int64{let c=box(0);const n=Input(c).fill(Value(c),Start(c),End(c));return n==1&&boxRead(c)==1234?42:0;}`,
		`function result():int64{let a:Array<Box<int64>>=[];let b:Array<Box<int64>>=[box(42)];const n=a.fill(1);const k=a.copyWithin(0,0);const r=a.reverse();const s=b.reverse();return n==0&&k==0&&r==0&&s==1&&b.read(0).value==42?42:0;}`,
	}
}
func ownedArrayRangeModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export function Fill(a:Owners,v:int64):int64{return a.fill(v);}export function Copy(a:Owners):int64{return a.copyWithin(1,0);}export function Reverse(a:Owners):int64{return a.reverse();}`,
		"api.kirsrc":    `export {Owners,Fill,Copy,Reverse} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Fill,Copy,Reverse} from "./api.kirsrc";function result():int64{let a:Owners=[box(1),box(2)];const n=Fill(a,21);const k=Copy(a);const r=Reverse(a);return n==2&&k==1&&r==2&&a.read(0).value+a.read(1).value==42?42:0;}`,
	}
}
func ownedArrayRangeBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const a:Array<Box<int64>>=[box(1)];return a.fill(42);}`, false},
		{`function result():int64{let a:Array<Box<int64>>=[box(1)];const b=a;return a.reverse();}`, false},
		{`function Change(a:Array<Box<int64>>):int64{arrayBoxWrite(a,0,9);return 0;}function result():int64{let a:Array<Box<int64>>=[box(1)];return a.fill(42,Change(a));}`, false},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.fill("bad");}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.copyWithin(uint64(0),0);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.fill(42,0.0);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.reverse(0);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.copyWithin(0);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];return a.fill<int64>(42);}`, true},
		{`function result():int64{let a:Array<Box<int64>>=[];const f=a.reverse;return 0;}`, true},
		{`function result():int64{return arrayBoxReverse([1,2]);}`, true},
	}
}
func TestCPPFrontendOwnedArrayRangesShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayRangeModules()}
	for _, s := range ownedArrayRangeShapes() {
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
func TestCPPFrontendOwnedArrayRangesRejections(t *testing.T) {
	for i, c := range ownedArrayRangeBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid range accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayRangesCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayRangeFiles(false), false)
	add(ownedArrayRangeFiles(true), false)
	add(ownedArrayRangeModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayRangeAllocationSource}, false)
	for _, s := range ownedArrayRangeShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayRangeBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: accepted programs, downstream ownership rejections and frontend type/shape rejections", len(cases))
}
