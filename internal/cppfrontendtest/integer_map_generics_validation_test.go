package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func integerMapGenericBadSources() []string {
	var out []string
	for _, constraint := range []string{"", " extends comparable", " extends ordered", " extends number", " extends floating"} {
		out = append(out, `function Invalid<K`+constraint+`>(m:Map<K,string>):int64{return len(m);}function result():int64{return 0;}`)
	}
	for _, s := range []string{
		`function F<K extends integer,V>(m:Map<K,V>):void{}`,
		`function F<K extends comparable>():Array<Map<K,string>>{return [];}`,
		`function F<K extends ordered>(xs:Array<K>):Array<K>{return toSorted(xs);}`,
		`function F<K extends floating>(xs:[3]K):[3]K{return toSorted(xs);}`,
		`function F<K extends integer>(m:Map<K,string>):Map<K,string>{return mapSet(m,int64(0),"wrong");}`,
		`function F<K extends integer>(m:Map<int8,string>,k:K):void{}function Bad():void{F(new Map<uint8,string>(),int64(0));}`,
		`function F<K extends integer>(m:Map<K,string>,k:K):void{}function Bad():void{F(new Map<int8,string>(),uint8(0));}`,
		`function F<K extends integer>():Map<K,string>{return new Map<K,string>();}function Bad():void{F<boolean>();}`,
		`function F<K extends integer>():Map<K,string>{return new Map<K,string>();}function Bad():void{F<string>();}`,
		`function F<K extends signedInteger>():Map<K,string>{return new Map<K,string>();}function Bad():void{F<uint64>();}`,
		`function F<K extends unsignedInteger>():Map<K,string>{return new Map<K,string>();}function Bad():void{F<int64>();}`,
		`function F(m:Map<K,string>):void{}`,
		`type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;function F<K extends integer>():Map<K,string>{return new Map<K,string>();}function Bad():void{F<E>();}`,
	} {
		out = append(out, s+`function result():int64{return 0;}`)
	}
	return out
}
func TestCPPFrontendIntegerMapGenericsRejections(t *testing.T) {
	for i, s := range integerMapGenericBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid integer Map generic emitted C++", i, err)
		}
	}
}
func TestCPPFrontendIntegerMapGenericsCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, integerMapGenericFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range integerMapGenericBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d source graphs: one valid multi-module program and %d invalid generic declarations/calls", len(cases), len(cases)-1)
}
func TestCPPFrontendIntegerMapGenericsBoundaries(t *testing.T) {
	const source = integerMapOperations + `function result():int64{return len(Empty<int8,string>());}`
	b, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 8, FreestandingMaxRecordFields: 8})
	if err == nil || len(b) != 0 {
		t.Fatal("generic Map escaped hosted profile", err)
	}
	for _, api := range []string{`export function Copy<K extends integer>(m:Map<K,string>):Map<K,string>{return m;}`, `export c function Copy(m:Map<int64,string>):int64{return len(m);}`} {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": api})
		b, err = sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "kir", Library: "generic_map"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("generic/private Map escaped public ABI", err)
		}
	}
}
