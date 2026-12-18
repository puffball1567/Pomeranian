package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayMethodShapes() []string {
	return []string{
		`function result():int64{let a:Array<Box<int8>>=[];let b:Array<Box<float32>>=[];const p=a.push(box(20));const q=a.insert(0,box(22));const r=b.push(box(-0.0));const s=b.insert(0,box(1.0));const first=a.pop();const second=a.shift();return p&&q&&r&&s&&bitCast<uint32>(b.read(1).value)==uint32(2147483648)?int64(first.value)+int64(second.value):0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(20),box(22)];const w=xs.write(0,xs.read(0).value+2);const s=xs.swap(0,1);const m=xs.move(1,0);return w&&s&&m?xs.read(0).value+xs.read(1).value-2:0;}`,
		`function Capacity(xs:Array<Box<int64>>):int64{return xs.capacity();}function result():int64{let xs:Array<Box<int64>>=[];const r=xs.reserve(8);const n=Capacity(xs);const a=xs.push(box(20));const b=xs.insert(0,box(22));const p=xs.pop();const q=xs.shift();return r&&a&&b&&p.ok&&q.ok&&xs.capacity()==n?p.value+q.value:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(1)];}function Index(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 0;}function Payload(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 42;}function result():int64{let c=box(0);const ok=Input(c).write(Index(c),Payload(c));return ok&&boxRead(c)==123?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [];}function Index(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 0;}function Incoming(c:Box<int64>):Box<int64>{boxWrite(c,boxRead(c)*10+3);return box(42);}function result():int64{let c=box(0);const ok=Input(c).insert(Index(c),Incoming(c));return ok&&boxRead(c)==123?42:0;}`,
		`function write(this:Array<Box<int64>>,i:int64,v:int64):boolean{return arrayBoxWrite(this,i,v+1);}function result():int64{let xs:Array<Box<int64>>=[box(0)];const changed=xs.write(0,41);return changed?xs.read(0).value:0;}`,
		`type H={items:Array<Box<int64>>};function Clear(h:H):int64{return h.items.clear();}function result():int64{let h:H={items:[box(20),box(22)]};const ok=h.items.replace(0,box(22));const a=h.items.removeAt(0);const b=h.items.pop();const empty=Clear(h);return ok&&a.ok&&b.ok&&empty==0?a.value+b.value-2:0;}`,
		`type H={items:Array<Box<string>>};function Make():H{return {items:[box("long-owned-word-012345678901234567890")]};}function result():int64{const out=Make().items.pop();return out.ok&&out.value=="long-owned-word-012345678901234567890"?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[];let total:int64=0;for(let i=0;i<3;i++){const ok=xs.push(box(14));const out=xs.pop();total+=ok&&out.ok?out.value:0;}const cut=xs.truncate(0);return cut&&xs.clear()==0?total:0;}`,
		`function result():int64{let xs:Array<Box<uint8>>=[box(uint8(20)),box(uint8(22))];const s=xs.swap(uint64(0),uint8(1));const m=xs.move(int8(1),uint16(0));const w=xs.write(uint32(0),uint8(20));const p=xs.pop();const q=xs.shift();return s&&m&&w&&p.ok&&q.ok?int64(p.value)+int64(q.value):0;}`,
		`function result():int64{let xs:Array<Box<float64>>=[box(-0.0),box(bitCast<float64>(uint64(9221120237041090561)))];const s=xs.swap(0,1);const p=xs.pop();const q=xs.shift();return s&&bitCast<uint64>(p.value)==uint64(9223372036854775808)&&bitCast<uint64>(q.value)==uint64(9221120237041090561)?42:0;}`,
		`function result():int64{let values:Array<int64>=[20,22];const out=values.pop();return out.ok&&len(out.rest)==1?out.rest.read(0).value+out.value:0;}`,
	}
}
func ownedArrayMethodModules() map[string]string {
	return map[string]string{
		"api.kirsrc":  `export type Owners=Array<Box<int64>>;export function Add(xs:Owners,p:Box<int64>):boolean{return xs.push(p);}export function Take(xs:Owners):{ok:boolean;value:int64}{return xs.pop();}`,
		"main.kirsrc": `import {Owners,Add,Take} from "./api.kirsrc";function result():int64{let xs:Owners=[];const a=Add(xs,box(20));const b=Add(xs,box(22));const p=Take(xs);const q=Take(xs);return a&&b&&p.ok&&q.ok?p.value+q.value:0;}`,
	}
}
func ownedArrayMethodBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{let xs:Array<Box<uint8>>=[];const ok=xs.push(box(256));return ok?42:0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[box(1)];const ok=xs.write(0,42);return ok?42:0;}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];return xs.pop().value;}`, false},
		{`function Input(p:Box<int64>):Array<Box<int64>>{return [p];}function result():int64{const p=box(42);const ok=Input(p).write(0,boxRead(p));return ok?42:0;}`, false},
		{`function Change(xs:Array<Box<int64>>):int64{return xs.clear();}function result():int64{let xs:Array<Box<int64>>=[box(42)];const ok=xs.write(Change(xs),42);return ok?42:0;}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const p=box(42);const ok=xs.insert(-1,p);return boxRead(p);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const moved=xs;return xs.clear()+len(moved);}`, false},
		{`function result():int64{let xs:Array<Box<int64>>=[];const ok=xs.push(42);return ok?42:0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const ok=xs.write(0,uint64(42));return ok?42:0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const ok=xs.reserve(1.0);return ok?42:0;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return xs.pop(0).value;}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return xs.clear<int64>();}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];const f=xs.clear;return 0;}`, true},
		{`function write(this:int64,i:int64,v:int64):boolean{return true;}function result():int64{let xs:Array<Box<int64>>=[box(42)];const ok=xs.write(0,42);return ok?42:0;}`, true},
	}
}
func TestCPPFrontendOwnedArrayMethodsShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayMethodModules()}
	for _, s := range ownedArrayMethodShapes() {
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
func TestCPPFrontendOwnedArrayMethodsRejections(t *testing.T) {
	for i, c := range ownedArrayMethodBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid owner method accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayMethodsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayMethodFiles(false), false)
	add(ownedArrayMethodFiles(true), false)
	add(ownedArrayMethodModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayMethodAllocationSource}, false)
	for _, s := range ownedArrayMethodShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayMethodBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler inputs", len(cases))
}
