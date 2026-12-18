package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayValueAccessShapes() []string {
	return []string{
		`function result():int64{const xs:Array<Box<int64>>=[box(4),box(2),box(4)];return indexOf(xs,4)==0&&lastIndexOf(xs,4)==2&&includes(xs,2)&&xs.indexOf(4,-1)==2&&xs.lastIndexOf(4,-2)==0&&xs.at(-1).value==4&&!xs.read(-1).ok&&xs.read(1).value==2?42:0;}`,
		`type H={items:Array<Box<string>>};function Make():H{const xs:Array<Box<string>>=[box("first"),box("last")];return {items:xs};}function Last(h:H):{ok:boolean;value:string}{return h.items.at(-1);}function result():int64{const h=Make();let last=Last(h);last.value="changed";const other=Make().items.at(-1);return other.ok&&other.value=="last"&&h.items.read(1).value=="last"&&h.items.includes("last")?42:0;}`,
		`function indexOf(v:int64):int64{return v+1;}function includes(v:int64):int64{return v+1;}function result():int64{return indexOf(includes(40));}`,
		`function result():int64{const xs:Array<Box<uint8>>=[box(uint8(255)),box(uint8(7))];return xs.indexOf(255)==0&&lastIndexOf(xs,7)==1&&arrayBoxIncludes(xs,255)&&xs.at(uint8(1)).value==7?42:0;}`,
		`function result():int64{const nan=bitCast<float64>(uint64(9221120237041090561));const xs:Array<Box<float64>>=[box(nan),box(-0.0),box(0.0)];return !xs.includes(nan)&&xs.indexOf(nan)==-1&&xs.lastIndexOf(0.0)==2&&xs.indexOf(0.0)==1&&bitCast<uint64>(xs.at(-2).value)==9223372036854775808?42:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(42)];return xs.at(int8(-1)).value==42&&xs.at(int16(-1)).value==42&&xs.at(int32(-1)).value==42&&xs.at(int64(-1)).value==42&&xs.at(uint8(0)).value==42&&xs.at(uint16(0)).value==42&&xs.at(uint32(0)).value==42&&xs.at(uint64(0)).value==42&&!xs.at(-9223372036854775808).ok&&!xs.at(uint64(18446744073709551615)).ok?42:0;}`,
		`function Locate(xs:Array<Box<int64>>,needle:int64):int64{return xs.indexOf(needle);}function Locate(xs:Array<Box<string>>,needle:string):int64{return xs.indexOf(needle);}function result():int64{const a:Array<Box<int64>>=[box(42)];const b:Array<Box<string>>=[box("x")];return Locate(a,42)==0&&Locate(b,"x")==0&&a.read(0).value==42?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(42)];}function Needle(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 42;}function Start(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+3);return 0;}function result():int64{let c=box(0);const a=Input(c).indexOf(Needle(c),Start(c));return a==0&&boxRead(c)==123?42:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(42)];}function Index(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return -1;}function result():int64{let c=box(0);const a=Input(c).at(Index(c));return boxRead(c)==12&&a.ok?a.value:0;}`,
		`function Input(c:Box<int64>):Array<Box<int64>>{boxWrite(c,boxRead(c)*10+1);return [box(42)];}function Index(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 0;}function result():int64{let c=box(0);const a=Input(c).read(Index(c));return boxRead(c)==12&&a.ok?a.value:0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[];return !xs.at(-1).ok&&!xs.read(0).ok&&xs.indexOf(42,9223372036854775807)==-1&&xs.lastIndexOf(42,-9223372036854775808)==-1&&!xs.includes(42,-1)?42:0;}`,
	}
}

func ownedArrayValueAccessModules() map[string]string {
	return map[string]string{
		"values.kirsrc": `export type Owners=Array<Box<int64>>;export function Last(xs:Owners):{ok:boolean;value:int64}{return xs.at(-1);}export function Has(xs:Owners,v:int64):boolean{return xs.includes(v);}`,
		"api.kirsrc":    `export {Owners,Last,Has} from "./values.kirsrc";`,
		"main.kirsrc":   `import {Owners,Last,Has} from "./api.kirsrc";function result():int64{const xs:Owners=[box(42)];const r=Last(xs);return r.ok&&Has(xs,42)&&xs.read(0).value==42?r.value:0;}`,
	}
}

func ownedArrayValueAccessBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[box(42)];const moved=xs;return xs.indexOf(42);}`, false},
		{`function Change(xs:Array<Box<int64>>):int64{arrayBoxWrite(xs,0,9);return 0;}function result():int64{const xs:Array<Box<int64>>=[box(42)];return xs.indexOf(Change(xs));}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];return xs.indexOf(true);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return xs.lastIndexOf(42,uint64(0));}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=xs.at(0.0);return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return xs.indexOf();}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return xs.lastIndexOf(42,0,0);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return xs.indexOf<int64>(42);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const f=xs.at;return 0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r:Box<int64> = xs.at(0).value;return 0;}`, true},
		{`function result():int64{const xs:Array<Box<uint8>>=[];return xs.indexOf(256);}`, true},
		{`function result():int64{const r=arrayBoxAt([42],0);return 0;}`, true},
	}
}

func TestCPPFrontendOwnedArrayValueAccessShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayValueAccessModules()}
	for _, s := range ownedArrayValueAccessShapes() {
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
func TestCPPFrontendOwnedArrayValueAccessRejections(t *testing.T) {
	for i, c := range ownedArrayValueAccessBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid access accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayValueAccessCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayValueAccessFiles(false), false)
	add(ownedArrayValueAccessFiles(true), false)
	add(ownedArrayValueAccessModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayValueAccessAllocationSource}, false)
	for _, s := range ownedArrayValueAccessShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayValueAccessBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: fifteen valid programs, two downstream ownership rejections and ten frontend rejections", len(cases))
}
