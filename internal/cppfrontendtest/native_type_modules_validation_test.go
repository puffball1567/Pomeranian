package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

type nativeTypeModuleInput struct {
	files          map[string]string
	frontendReject bool
}

func nativeTypeModuleBadFiles() []nativeTypeModuleInput {
	var out []nativeTypeModuleInput
	add := func(source string, reject bool) {
		files := nativeTypeModuleFiles()
		files["main.kirsrc"] = source + `function result():int64{return 0;}`
		out = append(out, nativeTypeModuleInput{files, reject})
	}
	for _, source := range []string{
		`import type {Hidden} from "./types.kirsrc";`,
		`import type {New} from "./devices.kirsrc";`,
		`import type {Holder as T,EU64 as T} from "./api.kirsrc";`,
		`import type {Holder} from "./api.kirsrc";type Holder=int64;`,
		`import type {EU64} from "./api.kirsrc";function F():uint64{return EU64;}`,
		`import type {Holder} from "./api.kirsrc";function F():Holder{return Holder();}`,
		`import type {EU8} from "./api.kirsrc";function F():EU8{return EU8(uint8(1));}`,
		`import type {Holder} from "./api.kirsrc";export type Callback=(value:Holder)=>int64;`,
		`import type {Holder} from "./api.kirsrc";export type Record={owner:Holder};`,
		`import type {Holder} from "./api.kirsrc";export type Rows=[2]Holder;`,
		`export type Owner=Box<Array<string>>;`,
		`import type {EI8,EU8,ActionI8} from "./api.kirsrc";function Wrong(value:EU8):EU8{return value;}function F():void{const action:ActionI8=Wrong;}`,
		`import type {Holder,EU8} from "./api.kirsrc";import {New} from "./devices.kirsrc";function F():Holder{return New(enumFromValue<EU8>(uint8(1)));}`,
	} {
		add(source, true)
	}
	for _, source := range []string{
		`import type {Holder,EU64} from "./api.kirsrc";import {New,Write} from "./devices.kirsrc";function F():void{const p:Holder=New(enumFromValue<EU64>(uint64(1)));Write(p,enumFromValue<EU64>(uint64(2)));}`,
		`import type {Holder,EU64} from "./api.kirsrc";import {New,Transfer,ReadOnly} from "./devices.kirsrc";function F():void{let p:Holder=New(enumFromValue<EU64>(uint64(1)));const moved=Transfer(p);ReadOnly(p);}`,
		`import type {Holder} from "./api.kirsrc";function F(p:Holder):Holder{const moved=p;return p;}`,
	} {
		add(source, false)
	}
	ambiguous := nativeTypeModuleFiles()
	ambiguous["other.kirsrc"] = nativeTypeModuleDefinitions()
	ambiguous["api.kirsrc"] = `export type * from "./types.kirsrc";export type * from "./other.kirsrc";`
	out = append(out, nativeTypeModuleInput{ambiguous, true})
	cycle := nativeTypeModuleFiles()
	cycle["api.kirsrc"] = `export type * from "./cycle.kirsrc";`
	cycle["cycle.kirsrc"] = `export type * from "./api.kirsrc";`
	out = append(out, nativeTypeModuleInput{cycle, true})
	return out
}

func TestCPPFrontendNativeTypeModulesRejections(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	for i, tc := range nativeTypeModuleBadFiles() {
		d := writeSourceModules(t, tc.files)
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("invalid native type module graph accepted", i, err)
		}
	}
}

func TestCPPFrontendNativeTypeModulesCompilerMemory(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	prelude := nativeControlPrelude(t, catalog)
	valid := nativeTypeModuleFiles()
	dir := writeSourceModules(t, valid)
	cases := []standardTextCompilerInput{{filepath.Join(dir, "main.kirsrc"), false}}
	for _, tc := range nativeTypeModuleBadFiles() {
		d := writeSourceModules(t, tc.files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), tc.frontendReject})
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
}

func TestCPPFrontendNativeTypeModulesABIBoundaries(t *testing.T) {
	catalog := enumOperationsCatalog(t)
	for _, source := range []string{
		`import type {EU64} from "./api.kirsrc";export function Mode(value:EU64):EU64{return value;}`,
		`import type {Holder} from "./api.kirsrc";export function Move(value:Holder):Holder{return value;}`,
		`import type {EU64} from "./api.kirsrc";export c function Mode(value:EU64):EU64{return value;}`,
		`import type {Holder} from "./api.kirsrc";export c function Move(value:Holder):Holder{return value;}`,
	} {
		files := nativeTypeModuleFiles()
		files["main.kirsrc"] = source
		d := writeSourceModules(t, files)
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(d, "main.kirsrc"), Library: "native_types", Emit: "kir"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("native type alias entered a public native signature")
		}
	}
}
