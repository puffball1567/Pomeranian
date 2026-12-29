package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func enumFlagShapes() []string {
	result := []string{
		enumFlagAlias + `function result():int64{const a=enumFromValue<E>(uint8(173));const z=enumFromValue<E>(uint8(0));return enumHasAll(a,z)&&!enumHasAny(a,z)&&enumValue(enumNot(enumNot(a)))==uint8(173)?42:0;}`,
		`type E=CppEnum<"native_enums.hpp","enum_fixture::I8",int8>;function result():int64{const a=enumFromValue<E>(int8(-128));const b=enumFromValue<E>(int8(1));const both=enumOr(a,b);return enumValue(both)==int8(-127)&&enumValue(enumNot(a))==int8(127)&&enumHasAll(both,a)&&enumHasAny(both,a)?42:0;}`,
		enumFlagAlias + `function result():int64{const mask=enumFromValue<E>(uint8(1));const xs:Array<E>=[enumFromValue<E>(uint8(21)),enumFromValue<E>(uint8(23))];const ys=xs.map((v:E):E=>enumWithout(v,mask));return int64(enumValue(ys.read(0).value))+int64(enumValue(ys.read(1).value));}`,
		enumFlagAlias + `function result():int64{const a=enumFromValue<E>(uint8(1));const b=enumFromValue<E>(uint8(2));const key=enumOr(a,b);const table=mapSet(new Map<E,int64>(),key,42);return enumHasAll(key,a)?mapGet(table,key).value:0;}`,
		enumFlagAlias + `type P={mode:E};function result():int64{let p:P={mode:enumFromValue<E>(uint8(20))};p.mode=enumOr(p.mode,enumFromValue<E>(uint8(2)));switch(p.mode){case enumFromValue<E>(uint8(22)):return 42;default:return 0;}}`,
		enumFlagAlias + `function Copy<T extends comparable>(v:T):T{return v;}function Combine(a:E,b:E):E{return enumOr(a,b);}function result():int64{const a=enumFromValue<E>(uint8(20));const b=enumFromValue<E>(uint8(22));const saved:(a:E,b:E)=>E=Combine;const result=Copy((saved??Combine)(a,b));return enumHasAll(result,b)?42:0;}`,
		enumFlagAlias + `import cpp {Reset,Step,Trace,Calls} from "enums";function result():int64{Reset();enumOr(Step(uint8(1)),Step(uint8(2)));return Trace()==uint64(12)&&Calls()==uint64(2)?42:0;}`,
	}
	for _, c := range []struct {
		name, expected string
		predicate      bool
	}{{"enumOr", "3", false}, {"enumAnd", "0", false}, {"enumXor", "3", false}, {"enumWithout", "1", false}, {"enumHasAll", "false", true}, {"enumHasAny", "false", true}, {"enumNot", "254", false}} {
		args := "Next(c,uint8(1)),Next(c,uint8(2))"
		trace := 12
		if c.name == "enumNot" {
			args = "Next(c,uint8(1))"
			trace = 1
		}
		expression := c.name + "(" + args + ")"
		condition := "enumValue(value)==uint8(" + c.expected + ")"
		if c.predicate {
			condition = "value==" + c.expected
		}
		result = append(result, enumFlagAlias+`function Next(c:Box<int64>,v:uint8):E{boxWrite(c,boxRead(c)*10+int64(v));return enumFromValue<E>(v);}function result():int64{let c:Box<int64>=box(0);const value=`+expression+`;return `+condition+fmt.Sprintf("&&boxRead(c)==%d?42:0;}", trace))
	}
	return result
}
func enumFlagModules() map[string]string {
	return map[string]string{
		"types.kirsrc": `export type Flags=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export function With(a:Flags,b:Flags):Flags{return enumOr(a,b);}`,
		"main.kirsrc":  `import {Flags,With} from "./types.kirsrc";function result():int64{const a=enumFromValue<Flags>(uint8(20));const b=enumFromValue<Flags>(uint8(22));const all=With(a,b);const masked=enumWithout(all,enumFromValue<Flags>(uint8(1)));return enumHasAll(masked,b)?42:0;}`,
	}
}
func enumFlagBadSources() []ownedArrayCrossBadSource {
	var cases []ownedArrayCrossBadSource
	for _, body := range []string{
		`const a=enumFromValue<E>(uint8(1));const b=enumFromValue<CppEnum<"native_enums.hpp","enum_fixture::Other",uint8>>(uint8(1));const v=enumOr(a,b);return 0;`,
		`const a=enumFromValue<E>(uint8(1));const v=enumAnd(a,uint8(1));return 0;`,
		`const a=enumFromValue<E>(uint8(1));const v=enumNot(a,a);return 0;`,
		`const a=enumFromValue<E>(uint8(1));const v=enumXor(a);return 0;`,
		`const a=enumFromValue<E>(uint8(1));const v=enumNot<uint8>(a);return 0;`,
		`const v=enumWithout();return 0;`,
		`const f=enumOr;return 0;`,
		`const a=enumFromValue<E>(uint8(1));const v:uint8=enumOr(a,a);return 0;`,
		`const a=enumFromValue<E>(uint8(1));const s:string=enumHasAny(a,a);return 0;`,
		`const a=enumFromValue<E>(uint8(1));const enumOr=0;const v=enumOr(a,a);return 0;`,
	} {
		cases = append(cases, ownedArrayCrossBadSource{enumFlagAlias + `function result():int64{` + body + `}`, true})
	}
	cases = append(cases,
		ownedArrayCrossBadSource{enumFlagAlias + `function First(c:Box<int64>):E{const moved=c;return enumFromValue<E>(uint8(boxRead(moved)));}function Next(c:Box<int64>):E{return enumFromValue<E>(uint8(boxRead(c)));}function result():int64{const c:Box<int64>=box(42);const v=enumOr(First(c),Next(c));return int64(enumValue(v));}`, false},
		ownedArrayCrossBadSource{enumFlagAlias + `function Next(c:Box<int64>):E{boxWrite(c,boxRead(c)+1);return enumFromValue<E>(uint8(1));}function Outer(v:E,n:int64):int64{return n;}function result():int64{let c:Box<int64>=box(0);return Outer(enumOr(Next(c),Next(c)),boxRead(c));}`, false})
	return cases
}
func TestCPPFrontendNativeEnumFlagsShapes(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	graphs := []map[string]string{enumFlagModules()}
	for _, s := range enumFlagShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, files)
			cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendNativeEnumFlagsRejections(t *testing.T) {
	for i, c := range enumFlagBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid enum flags accepted", i, err)
		}
	}
}
func TestCPPFrontendNativeEnumFlagsCompilerMemory(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": enumFlagSource()}, false)
	add(enumFlagModules(), false)
	add(map[string]string{"main.kirsrc": enumFlagOperatorSource}, false)
	for _, s := range enumFlagShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range enumFlagBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, catalog))
	t.Logf("%d compiler graphs", len(cases))
}
