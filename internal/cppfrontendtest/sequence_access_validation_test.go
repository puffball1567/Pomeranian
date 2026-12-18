package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func sequenceCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	var arrays strings.Builder
	for _, f := range collectionFixtures() {
		for _, i := range extractIndexTypes {
			fmt.Fprintf(&arrays, `function Read%s%s(xs:Array<%s>,fixed:[3]%s,i:%s):{ok:boolean,value:%s}{const value=xs.at(i);return value.ok?value:fixed.at(i);}`, f.name, i, f.name, f.name, i, f.name)
		}
	}
	arrays.WriteString(`function result():int64{return 0;}`)
	add(map[string]string{"main.kirsrc": arrays.String()}, false)
	add(map[string]string{"main.kirsrc": sequenceByteSource()}, false)
	profiles := mapSnapshotProfiles()
	for i := 0; i < len(profiles); i += 30 {
		add(map[string]string{"main.kirsrc": sequenceMapSource(profiles[i:min(i+30, len(profiles))])}, false)
	}
	for _, s := range []string{
		`function result():int64{const xs:[2]int64=[40,2];return xs.at(-1).value+xs.at(0).value;}`,
		`function result():int64{const xs:[0]string=[];return xs.length+(xs.at(-1).ok?1:0);}`,
		`function result():int64{return int64("A\0\xff"["at"](-1).value)+"A\0\xff"["length"];}`,
		`function result():int64{const m=new Map<string,int64>();return m["size"];}`,
		`function result():int64{let r={length:4,size:5};r.length+=1;return r.length+r.size;}`,
		`class A{get length():int64{return 42;}get size():int64{return 1;}}function result():int64{return new A().length;}`,
		`function at(this:string,i:int64):int64{return 42;}function result():int64{return "x".at(0);}`,
		`function result():int64{const at=0;const read=1;return int64("x".at(0).value)+at+read;}`,
		`function At<T extends comparable,I extends integer>(xs:Array<T>,i:I):{ok:boolean,value:T}{return xs.at(i);}function result():int64{const xs:Array<int64>=[42];return At(xs,-1).value;}`,
		`function Size<T extends comparable>(xs:Array<T>):int64{return xs.length;}function result():int64{const xs:Array<int64>=[42];return Size(xs);}`,
		`function F(i:int64):void{}function result():int64{const xs:Array<(i:int64)=>void>=[F,null];xs.at(0).value?.(42);return xs.length;}`,
		`function result():int64{const xs:Array<Array<string>>=[["owned-long-01234567890123456789"]];return xs.at(-1).value.at(0).value.length;}`,
		`function result():int64{const xs:Array<{a:int64}>=[{a:42}];return xs.at(-1).value.a;}`,
		`function result():int64{const xs:Array<int64>=[1];xs.at(-1);"x".at(-1);"x".read(99);return 0;}`,
		`function length(this:Array<int64>):int64{return 99;}function result():int64{const xs:Array<int64>=[1,2];const n=xs.length;return n+xs.length();}`,
		`function length(this:string):int64{return 99;}function result():int64{const n="x".length;return n+"x".length();}`,
		`function size(this:Map<string,int64>):int64{return 99;}function result():int64{const m=new Map<string,int64>();const n=m.size;return n+m.size();}`,
	} {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, s := range []string{
		`function result():int64{const xs:Array<int64>=[1];xs.length=0;return 0;}`,
		`function result():int64{const m=new Map<int64,int64>();m.size+=1;return 0;}`,
		`function result():int64{return "x".length();}`,
		`function result():int64{const m=new Map<int64,int64>();return m.size();}`,
		`function result():int64{return "x".size;}`,
		`function result():int64{const m=new Map<int64,int64>();return m.length;}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.size;}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.at(1.5).value;}`,
		`function result():int64{return int64("x".read(true).value);}`,
		`function result():int64{const xs:Array<int64>=[1];xs.at();return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];xs.at(0,1);return 0;}`,
		`function result():int64{"x".read();return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];const f=xs.at;return 0;}`,
		`function result():int64{const s="x";const f=s.read;return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];xs.at?.(0);return 0;}`,
		`function result():int64{"x".read?.(0);return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.at<int64>(0).value;}`,
		`function result():int64{return int64("x".read<uint8>(0).value);}`,
		`function result():int64{const xs:Array<int64>=[1];const n:int8=xs.length;return int64(n);}`,
		`function result():int64{const m=new Map<int64,int64>();m.at(0);return 0;}`,
		`function at(this:int64,i:int64):int64{return 0;}function result():int64{return "x".at(0).value;}`,
	} {
		add(map[string]string{"main.kirsrc": s}, true)
	}
	return inputs
}

func testSequenceInputs(t *testing.T) {
	inputs := sequenceCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid sequence operation accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid sequence operation rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
	for _, s := range []string{`function result():int64{return int64("x".at(0).value);}`, `function result():int64{const xs:Array<int64>=[1];return xs.at(0).value;}`} {
		if out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 4096, FreestandingMaxRecordFields: 64}); err == nil || len(out) != 0 {
			t.Fatal("hosted sequence escaped freestanding")
		}
	}
}
