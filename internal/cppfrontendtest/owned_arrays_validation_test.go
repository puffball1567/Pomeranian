package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayShapes() []string {
	return []string{
		`function result():int64{const xs:Array<Box<int64>>=[box(42)];const r=arrayRead(xs,0);return r.ok?r.value:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[];const r=arrayBoxRead(xs,-1);const w=arrayBoxWrite(xs,0,7);const p=arrayBoxReplace(xs,0,box(9));return len(xs)==0&&!r.ok&&r.value==0&&!w&&!p?42:0;}`,
		`function Make(n:int64):Array<Box<int64>>{return [box(n)];}function result():int64{return arrayBoxRead(Make(42),0).value;}`,
		`type Holder={items:Array<Box<int64>>;tag:int64};function Change(h:Holder):boolean{return arrayBoxWrite(h.items,0,arrayBoxRead(h.items,0).value+2);}function Pass(h:Holder):Holder{return h;}function result():int64{const xs:Array<Box<int64>>=[box(40)];let h:Holder={items:xs,tag:9};const ok=Change(h);const moved=Pass(h);return ok&&moved.tag==9?arrayBoxRead(moved.items,0).value:0;}`,
		`type Holder={items:Array<Box<int64>>;tag:int64};function Make():Holder{const xs:Array<Box<int64>>=[box(42)];return {items:xs,tag:0};}function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}function result():int64{return Read(Make().items,0);}`,
		`function Choose(flag:boolean,a:Array<Box<int64>>,b:Array<Box<int64>>):Array<Box<int64>>{return flag?a:b;}function result():int64{const a:Array<Box<int64>>=[box(42)];const b:Array<Box<int64>>=[box(1)];const picked=Choose(true,a,b);return arrayBoxRead(picked,0).value;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(40)];const ok=arrayBoxWrite(xs,0,arrayBoxRead(xs,0).value+2);return ok?arrayBoxRead(xs,0).value:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[];for(let i:int64=0;i<42;i++){xs=append(xs,box(i));}return len(xs);}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(42)];xs=toReversed(xs);xs=slice(xs,-1,99);return arrayBoxRead(xs,0).value;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(42)];const empty=slice(xs,99,-99);return len(empty)+42;}`,
		`function Read(xs:Array<Box<int64>>):int64{return arrayBoxRead(xs,0).value;}function result():int64{const xs:Array<Box<int64>>=[box(21)];return Read(xs)+Read(xs);}`,
	}
}
func ownedArrayBadSources() []string {
	return []string{
		`function result():int64{const b:Box<int64>=box(1);const xs:Array<Box<int64>>=[b];return boxRead(b);}`,
		`function result():int64{const b:Box<int64>=box(1);const xs:Array<Box<int64>>=[b,b];return 0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];const ys=xs;return len(xs);}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];const ys=concat(xs,xs);return len(ys);}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];arrayBoxWrite(xs,0,2);return 0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(1)];const b:Box<int64>=box(2);arrayBoxReplace(xs,0,b);return boxRead(b);}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxWrite(xs,0,true);return 0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(1)];arrayBoxReplace(xs,0,box(true));return 0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];const r=arrayRead(xs,0);return boxRead(r.value);}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];const r=arrayPop(xs);return 0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];const nested:Array<Array<Box<int64>>>=[xs];return 0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];const table:[1]Array<Box<int64>>=[xs];return 0;}`,
		`function F(xs:Array<Box<int64>>):int64{arrayBoxWrite(xs,0,7);return 0;}function G(xs:Array<Box<int64>>):int64{return arrayBoxRead(xs,0).value;}function H(a:Array<Box<int64>>,b:Array<Box<int64>>):int64{return F(a)+G(b);}function result():int64{let xs:Array<Box<int64>>=[box(1)];return H(xs,xs);}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(1)];xs=append(xs,box(arrayBoxRead(xs,0).value));return 0;}`,
		`function result():int64{const xs:Array<Box<int64>>=[box(1)];xs;return len(xs);}`,
		`function result():int64{const xs:Array<Box<Array<string>>>=[box(["x"])];return 0;}`,
	}
}
func TestCPPFrontendOwnedArrayShapes(t *testing.T) {
	for i, s := range ownedArrayShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendOwnedArrayRejections(t *testing.T) {
	for i, s := range ownedArrayBadSources() {
		out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid owned array accepted", i, err)
		}
	}
}
func TestCPPFrontendOwnedArrayCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArraysFiles(), false)
	add(ownedArrayModuleFiles(), false)
	add(map[string]string{"main.kirsrc": ownedArrayAllocationSource}, false)
	for _, s := range ownedArrayShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for i, s := range ownedArrayBadSources() {
		// C++ parsing/type checks and downstream KIR ownership checks are distinct.
		// Ownership-invalid graphs still exercise the compiler's successful IR path.
		parserRejection := i == 6 || i == 7 || i == 8 || i == 10 || i == 11 || i == 14 || i == 15
		add(map[string]string{"main.kirsrc": s}, parserRejection)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: 14 valid programs, 9 downstream rejections with frontend IR, and 7 frontend type/syntax rejections", len(cases))
}
