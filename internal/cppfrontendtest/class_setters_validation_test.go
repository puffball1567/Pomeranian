package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func classSetterShapes() []string {
	return []string{
		`class Cell{n:int64=0
set value(v:int64){this.n=v;}
get value():int64{return this.n;}}
function result():int64{let p=new Cell();p.value=42;return p.value;}`,
		`class Cell{n:int64;set input(v:int64):void{switch(v){case 0:this.n=42;return;default:this.n=v;return;}}}function result():int64{let p=new Cell(1);p.input=0;return p.n;}`,
		`class Cell{n:int64;get value():int64{return this.n;}set value(v:int64){this.n=v;}set doubled(v:int64){this.value=v*2;}}function result():int64{let p=new Cell(0);p.doubled=21;return p.value;}`,
		`class Cell{n:int64;get value():int64{return this.n;}set value(v:int64){const plus=(x:int64):int64=>{return x+1;};this.n=plus(v);return;}}function result():int64{let p=new Cell(0);p.value=41;return p.value;}`,
		`class Cell{n:int64;set input(p:Box<int64>){this.n=boxRead(p);}}function result():int64{let p=new Cell(0);const owned:Box<int64>=box(21);p.input=owned;return p.n+boxRead(owned);}`,
		`class Cell{n:int64;set input(p:Box<int64>){const owned=p;this.n=boxRead(owned);}}function result():int64{let p=new Cell(0);const owned:Box<int64>=box(42);p.input=owned;return p.n;}`,
		`class Cell{n:int64;set input(p:BoundedBox<int64>){const owned=p;this.n=boxReadChecked(owned).value;}}function result():int64{let p=new Cell(0);const owned:BoundedBox<int64>=tryBox(42);p.input=owned;const available=tryBox(7);return boxHas(available)?p.n:0;}`,
		enumFlagAlias + `class Cell{state:E;get value():E{return this.state;}set value(v:E){this.state=enumOr(v,enumFromValue<E>(uint8(0)));}}function result():int64{let p=new Cell(enumFromValue<E>(uint8(20)));const saved=p.value;p.value=enumFromValue<E>(uint8(22));return int64(enumValue(saved))+int64(enumValue(p.value));}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";function Finish(v:int64):void{Step(uint8(v));}class Cell{n:int64;set value(v:int64){defer Finish(v);this.n=v;return;}}function result():int64{Reset();let p=new Cell(0);p.value=42;return p.n==42&&Trace()==uint64(42)&&Calls()==uint64(1)?42:0;}`,
		`class Cell{state:boolean;get value():boolean{return this.state;}set value(v:boolean){this.state=v;}}function result():int64{let p=new Cell(false);p.value||=true;p.value&&=false;return p.value?0:42;}`,
		`type Fn=(v:int64)=>int64;function Plus(v:int64):int64{return v+1;}function Minus(v:int64):int64{return v-1;}class Cell{state:Fn;get action():Fn{return this.state;}set action(v:Fn){this.state=v;}}function result():int64{let p=new Cell(null);p.action??=Plus;p.action??=Minus;return (p.action??Minus)(41);}`,
		`class Cell{n:int64;get value():{next:int64}{return {next:this.n};}set value({next}:{next:int64}){this.n=next;}}function result():int64{let p=new Cell(0);p.value={next:42};return p.value.next;}`,
	}
}
func classSetterModules() map[string]string {
	return map[string]string{
		"state.kirsrc": `export function Next(n:int64):int64{return n+1;}`,
		"main.kirsrc":  `import {Next} from "./state.kirsrc";class Cell{n:int64;get value():int64{return this.n;}set value(v:int64){this.n=v;}}function result():int64{let p=new Cell(Next(7));const old=p;p.value=Next(41);return old.value==8?p.value:0;}`,
	}
}
func classSetterBadSources() []ownedArrayCrossBadSource {
	const cell = `class Cell{n:int64;get value():int64{return this.n;}set value(v:int64){this.n=v;}}`
	var out []ownedArrayCrossBadSource
	for _, body := range []string{
		`const p=new Cell(0);p.value=42;return 0;`,
		`let p=new Cell(0);p.value="x";return 0;`,
		`const p=new Cell(0);p.value+=1;return 0;`,
		`const p=new Cell(0);p.value++;return 0;`,
		`let p=new Cell(0);p.value(42);return 0;`,
		`const p={cell:new Cell(0)};p.cell.value=42;return 0;`,
		`const p=[new Cell(0)];p[0].value=42;return 0;`,
	} {
		out = append(out, ownedArrayCrossBadSource{cell + `function result():int64{` + body + `}`, true})
	}
	for _, source := range []string{
		`class Cell{n:int64;set value():void{}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64,w:int64){}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64=1){}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(...v:Array<int64>){}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){this=new Cell(v);}}function result():int64{return 0;}`,
		`class Cell{readonly n:int64;set value(v:int64){{let this=new Cell(v);return;}}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){throw 7;}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64):int64{return v;}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){return v;}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){}set value(v:int64){}}function result():int64{return 0;}`,
		`class Cell{n:int64;get value():string{return "x";}set value(v:int64){}}function result():int64{return 0;}`,
		`class Cell{n:int64;static set value(v:int64,w:int64){}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){}value():int64{return 1;}}function result():int64{return 0;}`,
		`class Cell{value:int64;set value(v:int64){}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){}value:int64;}function result():int64{return 0;}`,
		`class Cell{readonly n:int64;set value(v:int64){this.n=v;}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){this.n=v;}Change():int64{this.value=42;return this.n;}}function result():int64{return 0;}`,
		`class Cell{readonly p:Box<int64>;set value(v:int64){this.p=box(v);}}function result():int64{return 0;}`,
		`class Cell{n:int64;set value(v:int64){this.n=v;}}function result():int64{const p=new Cell(0);return p.value;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{source, true})
	}
	out = append(out, ownedArrayCrossBadSource{`class Cell{n:int64;set input(v:Box<int64>){const owned=v;this.n=boxRead(owned);}}function result():int64{let p=new Cell(0);const owned:Box<int64>=box(42);p.input=owned;return boxRead(owned);}`, false})
	return out
}
func TestCPPFrontendClassSetterShapes(t *testing.T) {
	graphs := []map[string]string{classSetterModules()}
	for _, s := range classSetterShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	slots := uint32(1)
	catalog := nativeEnumCatalog(t)
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{BoxSlots: &slots, CPPBindings: catalog})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendClassSetterRejections(t *testing.T) {
	for i, c := range classSetterBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.frontendReject {
			if err == nil || len(data) != 0 || diag == "" {
				t.Fatal("missing setter frontend rejection", i, err, diag)
			}
		} else if err != nil || diag != "" {
			t.Fatal("unexpected setter frontend rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid setter accepted", i, err)
		}
	}
}
func TestCPPFrontendClassSetterCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		d := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": classSetterSource()}, false)
	add(map[string]string{"main.kirsrc": classSetterScalarSource}, false)
	add(classSetterModules(), false)
	for _, s := range classSetterShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range classSetterBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeEnumCatalog(t)))
	t.Logf("%d setter compiler graphs", len(cases))
}
