package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strconv"
	"testing"
)

func collectionMethodCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	for _, s := range []string{
		`function result():int64{const xs:Array<int64>=[1,2];return xs.map((v:int64):int64=>v+1).reduce((a:int64,v:int64):int64=>a+v,0);}`,
		`function result():int64{const xs:[2]int8=[1,2];return int64(xs["map"]((v:int8):int8=>v)[0]);}`,
		`function result():int64{const xs:Array<int64>=[1,2];const map=0;return len(xs.map((v:int64):int64=>v));}`,
		`function map(v:int64):int64{return v;}function result():int64{const xs:Array<int64>=[1];return len(xs.map(map));}`,
		`function map(this:Array<int64>,n:int64):int64{return n+1;}function result():int64{const xs:Array<int64>=[1];return xs.map(41);}`,
		`function map(this:Array<int64>,n:int64):int64{return n;}function result():int64{const xs:Array<int64>=[1];xs.map?.(42);return 0;}`,
		`function slice(this:string,n:int64):int64{return n;}function result():int64{return "x".slice(42);}`,
		`function Id(v:int64):int64{return v;}class A{get map():(v:int64)=>int64{return Id;}}function result():int64{return new A().map(42);}`,
		`function Id(v:int64):int64{return v;}function result():int64{const r={concat:Id};return r.concat(42);}`,
		`function result():int64{const xs:Array<int64>=[1];xs.forEach((v:int64):void=>{});return 0;}`,
		`function F<T extends comparable>(xs:Array<T>):Array<T>{return xs.map((v:T):T=>v);}function result():int64{const xs:Array<int64>=[42];return arrayRead(F(xs),0).value;}`,
		`function result():int64{return len([3,1,2].toSorted());}`,
		`function result():int64{return "abc".indexOf("b");}`,
		`function result():int64{"a".concat("b");return len("abc".replaceAll("b","c").slice(0,2));}`,
		`function result():int64{const xs:Array<string>=["a"];const empty:Array<string>=[];return len(xs.concat(empty,["b"]));}`,
		`function result():int64{const xs:[2][2]int64=[[1,2],[3,4]];return len(xs.flat());}`,
		`function result():int64{const xs:Array<Array<int64>>=[[1,2],[3]];return len(xs.flat());}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.findOr((v:int64):boolean=>false,42);}`,
	} {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	add(map[string]string{"core.kirsrc": `export function map(this:Array<int64>,n:int64):int64{return n;}`, "main.kirsrc": `import {map as custom} from "./core.kirsrc";function result():int64{const xs:Array<int64>=[1];return xs.custom(42)+len(xs.map((v:int64):int64=>v));}`}, false)
	add(map[string]string{"core.kirsrc": `function map(this:Array<int64>,n:int64):int64{return n;}export function Run():int64{const xs:Array<int64>=[1];return xs.map(42);}`, "main.kirsrc": `import {Run} from "./core.kirsrc";function result():int64{const xs:Array<int64>=[1];return Run()+len(xs.map((v:int64):int64=>v));}`}, false)
	for _, s := range []string{
		`function result():int64{const xs:Array<int64>=[1];const f=xs.map;return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];xs.map?.((v:int64):int64=>v);return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.map<int64>((v:int64):int64=>v));}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.map());}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.map((v:boolean):boolean=>v));}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.filter((v:int64):int64=>v));}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.reduce((a:int64,v:int64):int64=>a+v);}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.forEach((v:int64):void=>{});}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.concat(2));}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.includes(true)?1:0;}`,
		`function result():int64{const xs:[1]uint8=[1];return xs.includes(256)?1:0;}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.slice(int32(0)));}`,
		`function result():int64{const xs:[2]int64=[1,2];return len(xs.withElement(3,1));}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.flat());}`,
		`function result():int64{return "x".includes(1)?1:0;}`,
		`function result():int64{return "x".indexOf("x",int32(0));}`,
		`function result():int64{return len("x".slice(0));}`,
		`function result():int64{return len("x".map((v:int64):int64=>v));}`,
		`function result():int64{const f="x".includes;return 0;}`,
		`function result():int64{"x".includes?.("x");return 0;}`,
		`function map(this:int64,n:int64):int64{return n;}function result():int64{const xs:Array<int64>=[1];return len(xs.map((v:int64):int64=>v));}`,
		`function map(this:Array<int64>,n:int64):int64{return n;}function result():int64{const xs:Array<int64>=[1];const map=0;return xs.map(42);}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.unknown());}`,
		`function Id(v:int64):int64{return v;}function result():int64{const r={map:Id};return r.map(42);}`,
		`function Id(v:int64):int64{return v;}function result():int64{const r={"map":Id};return r.map(42);}`,
	} {
		add(map[string]string{"main.kirsrc": s}, true)
	}
	return inputs
}

func testCollectionMethodInputs(t *testing.T) {
	inputs := collectionMethodCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid collection method accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid collection method rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
}
