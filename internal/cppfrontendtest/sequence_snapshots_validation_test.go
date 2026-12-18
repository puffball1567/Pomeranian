package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func sequenceSnapshotCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": sequenceSnapshotByteSource()}, false)
	var arrays strings.Builder
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&arrays, `function Snapshot%s(xs:[3]%s):Array<{index:int64,value:%s}>{const keys=xs.keys();const values=xs.values();return xs.entries();}`, f.name, f.name, f.name)
	}
	arrays.WriteString(`function result():int64{return 0;}`)
	add(map[string]string{"main.kirsrc": arrays.String()}, false)
	for _, s := range []string{
		`function result():int64{const xs:[0]string=[];return xs.keys().length+xs.values().length+xs.entries().length;}`,
		`function result():int64{const xs:Array<int64>=[40,2];const entries=xs.entries();let n=0;for(const {index,value} of entries){n+=value;}return n;}`,
		`function result():int64{const xs:Array<int64>=[1];let n=0;for(const [i,e] of xs.entries().entries()){n+=i+e.index+e.value;}return n;}`,
		`function result():int64{return "A\0\xff"["entries"]().at(-1).value.value==uint8(255)?42:0;}`,
		`function Keys<T extends comparable>(xs:Array<T>):Array<int64>{return xs.keys();}function Values<T extends comparable>(xs:Array<T>):Array<T>{return xs.values();}function Entries<T extends comparable>(xs:Array<T>):Array<{index:int64,value:T}>{return xs.entries();}function result():int64{const xs:Array<int64>=[42];return Entries(Values(xs)).at(0).value.value+Keys(xs).at(0).value;}`,
		`function result():int64{const xs:Array<Array<string>>=[["owned-long-012345678901234567890"]];return xs.entries().at(0).value.value.values().at(0).value.length;}`,
		`function Handler(v:int64):void{}function result():int64{const xs:Array<(v:int64)=>void>=[Handler,null];xs.values().at(0).value?.(42);return xs.entries().length;}`,
		`class Item{name:string;Total():int64{return this.name.length;}}function result():int64{const xs:[1]Item=[new Item("long-owned-012345678901234567890")];const values=xs.values();return values.at(0).value.Total()+xs.entries().at(0).value.value.Total();}`,
		`class Item{x:int64;}function result():int64{const xs:[1]Item=[new Item(42)];let total=0;for(const [i,v] of xs.entries()){total+=i+v.x;}return total;}`,
		`class Item{x:int64;}function result():int64{const xs:Array<Array<Item>>=[[new Item(42)]];return xs.values().at(0).value.entries().at(0).value.value.x;}`,
		`function values(this:[2]int64):[2]int64{return [99,98];}function result():int64{const xs:[2]int64=[1,2];return xs.values()[0];}`,
		`function entries(this:Array<int64>):Array<{index:int64,value:int64}>{return [{index:9,value:99}];}function result():int64{const xs:Array<int64>=[1];let n=0;for(const {index,value} of xs.entries()){n+=index+value;}return n;}`,
		`function result():int64{const values=1;const keys=2;const entries=3;return "a".values().length+values+keys+entries;}`,
		`function result():int64{const xs:Array<int64>=[1];xs.keys();xs.values();xs.entries();"x".keys();"x".values();"x".entries();return 0;}`,
	} {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, method := range []string{"keys", "values", "entries"} {
		for _, s := range []string{
			`function result():int64{const xs:Array<int64>=[1];xs.` + method + `(1);return 0;}`,
			`function result():int64{"x".` + method + `(1);return 0;}`,
			`function result():int64{const xs:Array<int64>=[1];const f=xs.` + method + `;return 0;}`,
			`function result():int64{const xs:Array<int64>=[1];xs.` + method + `?.();return 0;}`,
			`function result():int64{const xs:Array<int64>=[1];xs.` + method + `<int64>();return 0;}`,
		} {
			add(map[string]string{"main.kirsrc": s}, true)
		}
	}
	for _, s := range []string{
		`function result():int64{const xs:Array<int64>=[1];for(const [i] of xs.entries()){}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];for(const [,v] of xs.entries()){}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];for(const [i,v] of xs.entries(1)){}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];for(const [i,v] of xs.entries<int64>()){}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];for(const [i,v] of xs.entries()){i++;}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];for(const {missing} of xs.entries()){}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];for(const [i,v] of xs.values()){}return 0;}`,
		`function entries(this:Array<int64>):Array<{index:int64,value:int64}>{return [{index:9,value:99}];}function result():int64{const xs:Array<int64>=[1];for(const [i,v] of xs.entries()){}return 0;}`,
		`function result():int64{const m=new Map<int64,int64>();for(const [i,v] of m.entries()){}return 0;}`,
		`function Entries<T>(xs:Array<T>):Array<{index:int64,value:T}>{return xs.entries();}function result():int64{return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];const wrong:Array<{index:uint64,value:int64}>=xs.entries();return 0;}`,
	} {
		add(map[string]string{"main.kirsrc": s}, true)
	}
	return inputs
}

func testSequenceSnapshotInputs(t *testing.T) {
	inputs := sequenceSnapshotCompilerInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid snapshot accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid snapshot rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
	for _, s := range []string{`function result():int64{const xs:[1]int64=[1];return xs.values().length;}`, `function result():int64{return "x".entries().length;}`} {
		if out, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 4096, FreestandingMaxRecordFields: 64}); err == nil || len(out) != 0 {
			t.Fatal("allocating snapshot escaped freestanding")
		}
	}
}
