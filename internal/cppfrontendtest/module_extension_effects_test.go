package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func checkMutableNativeFiles(t *testing.T, files map[string]string, bindings []outBinding, cUnit, cppUnit string, oracle func(int64) string) {
	t.Helper()
	checkOutFixtureUnits(t, cUnit, cppUnit)
	dir := writeSourceModules(t, files)
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", CPPBindings: writeOutCatalog(t, bindings)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkMutableNativeKIR(t, data, cUnit, cppUnit, oracle)
}

func moduleExtensionEffectFiles() map[string]string {
	return map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function Out(v:uint64):void{Traceuint64(v);}function Seed():uint64{return Next();}function Hidden(this:uint64,v:uint64=this):void{Out(this);Out(v);}export function Wrap(v:uint64):void{v.Hidden(v+uint64(1));}export function Log(this:uint64,v:uint64=Seed(),copy:uint64=v+Seed(),...values:Array<uint64>):Array<uint64>{Out(this);Out(v);Out(copy);for(const n of values){Out(n);}return [v,copy,...values];}function Save(this:uint64,v:uint64=Seed()):Array<uint64>{Out(this);Out(v);return [this,v];}function First(this:Array<uint64>,v:uint64=arrayRead(this,0).value):uint64{Out(v);return v;}export {Save,First};`,
		"api.kirsrc":  `export {Log as LogAlias,Save as SaveAlias,First as FirstAlias,Wrap} from "./core.kirsrc";`,
		"main.kirsrc": `import {LogAlias,SaveAlias,FirstAlias,Wrap} from "./api.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";function Out(v:uint64):void{Traceuint64(v);}function Seed():uint64{return uint64(999);}function Hidden(this:uint64,v:uint64=this):void{Out(uint64(999));}function More():Array<uint64>{const a=Next();const b=Next();return [a,b];}function Evaluate(x:int64):string{Reset();Next().LogAlias?.();Next().LogAlias(Next(),Next(),...More());let original=Next();const saved=original.SaveAlias;const alias=saved;original=Next();alias?.();let array=More();const first=array.FirstAlias;array=arrayWrite(array,0,Next()).value;first?.();Wrap(Next());const n:uint64=1;n.Hidden();if(x<0){Next().LogAlias(Next());}else{Next().LogAlias?.(Next(),Next(),...More());}return "|"+formatInteger(Calls());}function result():int64{return 0;}`,
	}
}

func testModuleExtensionEffects(t *testing.T) {
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	for _, b := range optionalKnownBindings() {
		if b.Name == "Traceuint64" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeFiles(t, moduleExtensionEffectFiles(), bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, n := range v {
				fmt.Fprint(&out, n, " ")
			}
		}
		more := func() []uint64 { a, b := next(), next(); return []uint64{a, b} }
		log := func(receiver, v, copy uint64, values ...uint64) { trace(receiver, v, copy); trace(values...) }
		receiver := next()
		v := next()
		copy := v + next()
		log(receiver, v, copy)
		receiver, v, copy = next(), next(), next()
		log(receiver, v, copy, more()...)
		original := next()
		snapshot := original
		saved := func() { trace(snapshot, next()) }
		alias := saved
		original = next()
		alias()
		array := more()
		snapshotArray := append([]uint64{}, array...)
		first := func() { trace(snapshotArray[0]) }
		array[0] = next()
		first()
		n := next()
		trace(n, n+1)
		trace(999)
		receiver = next()
		v = next()
		if x < 0 {
			log(receiver, v, v+next())
		} else {
			copy = next()
			log(receiver, v, copy, more()...)
		}
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
