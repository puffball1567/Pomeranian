package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func enumBitShapes() []string {
	shapes := []string{
		`type E=CppEnum<"native_enums.hpp","enum_fixture::I8",int8>;function result():int64{const top=enumFromValue<E>(int8(-128));const over=enumFromValue<E>(int8(-127));const ceil=tryBitCeil(top);const bad=tryBitCeil(over);return ceil.ok&&enumValue(ceil.value)==int8(-128)&&!bad.ok&&enumValue(bad.value)==int8(0)&&enumValue(bitFloor(over))==int8(-128)&&countLeadingZeros(top)==0&&countTrailingZeros(top)==7?42:0;}`,
		enumFlagAlias + `function result():int64{let xs:Array<Box<E>>=[box(enumFromValue<E>(uint8(20))),box(enumFromValue<E>(uint8(22)))];const ys=xs.map((v:E):E=>reverseBits(reverseBits(v)));return int64(enumValue(ys.read(0).value))+int64(enumValue(ys.read(1).value));}`,
		enumFlagAlias + `function result():int64{let p=box(enumFromValue<E>(uint8(20)));boxWrite(p,rotateRight(rotateLeft(boxRead(p),-9),-9));let s=sharedBox(boxRead(p));const w=weakBox(s);const copy=weakRead(w).value;s=null;let b=tryBox(copy);const changed=boxWriteChecked(b,enumFromValue<E>(uint8(22)));return !weakRead(w).ok&&popcount(weakRead(w).value)==0&&changed?int64(enumValue(copy))+int64(enumValue(boxReadChecked(b).value)):0;}`,
		enumFlagAlias + `type R={ceil:{ok:boolean,value:E},apply:(v:E)=>E};function Copy<T extends comparable>(v:T):T{return v;}function Reverse(v:E):E{return reverseBits(v);}function result():int64{const r:R={ceil:tryBitCeil(enumFromValue<E>(uint8(20))),apply:Reverse};const mask=Copy((r.apply??Reverse)(enumFromValue<E>(uint8(1))));const table=mapSet(new Map<E,int64>(),mask,42);return r.ceil.ok&&enumValue(r.ceil.value)==uint8(32)?mapGet(table,mask).value:0;}`,
		enumFlagAlias + `import cpp {Reset,Step,Trace,Calls} from "enums";function Count():int64{Step(uint8(2));return 1;}function result():int64{Reset();const v=rotateLeft(Step(uint8(1)),Count());return enumValue(v)==uint8(2)&&Trace()==uint64(12)&&Calls()==uint64(2)?42:0;}`,
		enumFlagAlias + `function popcount(v:E):int64{return 42;}function result():int64{return popcount(enumFromValue<E>(uint8(0)));}`,
	}
	for _, test := range []struct {
		name, check string
		rotation    bool
	}{
		{"popcount", "value==2", false}, {"countLeadingZeros", "value==0", false}, {"countTrailingZeros", "value==0", false}, {"bitWidth", "value==8", false}, {"bitFloor", "enumValue(value)==uint8(128)", false}, {"hasSingleBit", "!value", false},
		{"rotateLeft", "enumValue(value)==uint8(3)", true}, {"rotateRight", "enumValue(value)==uint8(192)", true}, {"reverseBits", "enumValue(value)==uint8(129)", false}, {"reverseBytes", "enumValue(value)==uint8(129)", false}, {"tryBitCeil", "!value.ok&&enumValue(value.value)==uint8(0)", false},
	} {
		args := "Next(c)"
		trace := 1
		if test.rotation {
			args += ",Count(c)"
			trace = 12
		}
		shapes = append(shapes, enumFlagAlias+`function Next(c:Box<int64>):E{boxWrite(c,boxRead(c)*10+1);return enumFromValue<E>(uint8(129));}function Count(c:Box<int64>):int64{boxWrite(c,boxRead(c)*10+2);return 1;}function result():int64{let c:Box<int64>=box(0);const value=`+test.name+"("+args+");return "+test.check+fmt.Sprintf("&&boxRead(c)==%d?42:0;}", trace))
	}
	return shapes
}
func enumBitModules() map[string]string {
	return map[string]string{
		"types.kirsrc": `export type Flag=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export type Ceiling={ok:boolean,value:Flag};export function Transform(v:Flag,n:int64):Flag{return reverseBits(rotateLeft(v,n));}export function CeilingOf(v:Flag):Ceiling{return tryBitCeil(v);}`,
		"api.kirsrc":   `export {Flag as Mode,Ceiling,Transform as Turn,CeilingOf} from "./types.kirsrc";`,
		"main.kirsrc":  `import type {Mode,Ceiling} from "./api.kirsrc";import {Turn,CeilingOf} from "./api.kirsrc";function result():int64{const value=enumFromValue<Mode>(uint8(1));const ceiling:Ceiling=CeilingOf(enumFromValue<Mode>(uint8(20)));return enumValue(Turn(value,1))==uint8(64)&&ceiling.ok&&enumValue(ceiling.value)==uint8(32)?42:0;}`,
	}
}
func enumBitBadSources() []ownedArrayCrossBadSource {
	var out []ownedArrayCrossBadSource
	for _, body := range []string{
		`const v=enumFromValue<E>(uint8(1));bitCeil(v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));tryAlignUp(v,v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));tryAlignDown(v,v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));isAligned(v,v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));rotateLeft(v,true);return 0;`,
		`const v=enumFromValue<E>(uint8(1));rotateRight(v,v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));reverseBits<uint8>(v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));const raw:uint8=reverseBytes(v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));const other:CppEnum<"native_enums.hpp","enum_fixture::Other",uint8>=bitFloor(v);return 0;`,
		`popcount(box(enumFromValue<E>(uint8(1))));return 0;`,
		`countLeadingZeros();return 0;`,
		`const v=enumFromValue<E>(uint8(1));tryBitCeil(v,v);return 0;`,
		`const v=enumFromValue<E>(uint8(1));const wrong:{ok:boolean,value:uint8}=tryBitCeil(v);return 0;`,
		`popcount(int8(-1));return 0;`,
	} {
		out = append(out, ownedArrayCrossBadSource{enumFlagAlias + `function result():int64{` + body + `}`, true})
	}
	for _, source := range []string{
		enumFlagAlias + `function Take(c:Box<int64>):E{const owned=c;return enumFromValue<E>(uint8(boxRead(owned)));}function Count(c:Box<int64>):int64{return boxRead(c);}function result():int64{const c:Box<int64>=box(1);const v=rotateLeft(Take(c),Count(c));return int64(enumValue(v));}`,
		enumFlagAlias + `function Next(c:Box<int64>):E{boxWrite(c,boxRead(c)+1);return enumFromValue<E>(uint8(1));}function Count(c:Box<int64>):int64{boxWrite(c,boxRead(c)+1);return 1;}function Outer(v:E,n:int64):int64{return n;}function result():int64{let c:Box<int64>=box(0);return Outer(rotateLeft(Next(c),Count(c)),boxRead(c));}`,
	} {
		out = append(out, ownedArrayCrossBadSource{source, false})
	}
	return out
}
func TestCPPFrontendEnumBitsShapes(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	slots := uint32(1)
	graphs := []map[string]string{enumBitModules()}
	for _, s := range enumBitShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{CPPBindings: catalog, BoxSlots: &slots})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendEnumBitsRejections(t *testing.T) {
	for i, c := range enumBitBadSources() {
		data, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.frontendReject {
			if err == nil || len(data) != 0 || diag == "" {
				t.Fatal("missing frontend enum bit rejection", i, err, diag)
			}
		} else if err != nil || diag != "" || len(data) == 0 {
			t.Fatal("unexpected frontend enum bit rejection", i, err, diag)
		}
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid enum bit operation admitted", i, err)
		}
	}
}
func TestCPPFrontendEnumBitsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": enumBitSource()}, false)
	add(enumBitModules(), false)
	for _, s := range enumBitShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range enumBitBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, nativeEnumCatalog(t)))
	t.Logf("%d compiler graphs", len(cases))
}
