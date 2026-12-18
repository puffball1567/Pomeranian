package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func enumOwnerShapes() []string {
	return []string{
		enumFlagAlias + `function result():int64{let p:Box<E>=box(enumFromValue<E>(uint8(20)));let v=enumFromValue<E>(uint8(0));{const r:Ref<E>=boxRef(p);v=refRead(r).value;}boxWrite(p,enumOr(boxRead(p),enumFromValue<E>(uint8(2))));return int64(enumValue(v))+int64(enumValue(boxRead(p)));}`,
		enumFlagAlias + `type H={mode:Box<E>};function result():int64{let h:H={mode:box(enumFromValue<E>(uint8(20)))};let v=enumFromValue<E>(uint8(0));{const r=boxRef(h.mode);v=refRead(r).value;}boxWrite(h.mode,enumFromValue<E>(uint8(22)));return int64(enumValue(v))+int64(enumValue(boxRead(h.mode)));}`,
		enumFlagAlias + `function Make(v:E):Box<E>{return box(v);}function Move(v:Box<E>):Box<E>{return v;}function result():int64{const a=enumFromValue<E>(uint8(20));const b=enumFromValue<E>(uint8(22));const p=true?Make(a):Make(b);const q=Move(p);return int64(enumValue(boxRead(q)))+22;}`,
		enumFlagAlias + `import cpp {EchoU8,OneU8} from "enums";function result():int64{const p=box(EchoU8(enumFromValue<E>(uint8(42))));return enumHasAll(boxRead(p),OneU8())?0:int64(enumValue(boxRead(p)));}`,
		enumFlagAlias + `function Temp():Array<Box<E>>{return [box(enumFromValue<E>(uint8(42)))];}function result():int64{return int64(enumValue(Temp().read(0).value));}`,
		enumFlagAlias + `type H={items:Array<Box<E>>};function Make():H{return {items:[box(enumFromValue<E>(uint8(20))),box(enumFromValue<E>(uint8(22)))]};}function result():int64{const values=Make().items.toValues();return int64(enumValue(values.read(0).value))+int64(enumValue(values.read(1).value));}`,
		enumFlagAlias + `function result():int64{let total:int64=0;for(let i=0;i<3;i++){let p=box(enumFromValue<E>(uint8(14)));boxWrite(p,enumOr(boxRead(p),enumFromValue<E>(uint8(0))));total+=int64(enumValue(boxRead(p)));}return total;}`,
		enumFlagAlias + `function result():int64{const p=box(enumFromValue<E>(uint8(42)));const r=boxRef(p);const nil:Ref<E>=null;const missing=refRead(nil);return refHas(r)&&!refHas(nil)&&!refEqual(r,nil)&&!missing.ok&&enumValue(missing.value)==uint8(0)?int64(enumValue(refRead(r).value)):0;}`,
		enumFlagAlias + `function Read(p:Box<E>):E{return boxRead(p);}function result():int64{let xs:Array<Box<E>>=[box(enumFromValue<E>(uint8(20))),box(enumFromValue<E>(uint8(22)))];const replaced=xs.replace(0,box(enumFromValue<E>(uint8(22))));let part=xs.extract(0,1);const out=part.pop();return replaced&&out.ok?int64(enumValue(out.value))+int64(enumValue(xs.pop().value))-2:0;}`,
		enumFlagAlias + `function result():int64{let xs:Array<Box<E>>=[box(enumFromValue<E>(uint8(20)))];const ok=xs.push(box(enumFromValue<E>(uint8(22))));const z=enumFromValue<E>(uint8(0));const mask=xs.reduce((acc:E,v:E):E=>enumOr(acc,v),z);const mapped=xs.map((v:E):E=>enumWithout(v,z));return ok&&enumValue(mask)==uint8(22)?int64(enumValue(mapped.read(0).value))+int64(enumValue(mapped.read(1).value)):0;}`,
	}
}
func enumOwnerModules() map[string]string {
	return map[string]string{
		"types.kirsrc": `export type Flag=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export type Owner=Box<Flag>;export type Owners=Array<Owner>;export function Make(v:Flag):Owner{return box(v);}export function Read(p:Owner):Flag{return boxRead(p);}export function Change(p:Owner,v:Flag):void{boxWrite(p,v);}`,
		"main.kirsrc":  `import {Flag,Owner,Owners,Make,Read,Change} from "./types.kirsrc";function result():int64{const a=enumFromValue<Flag>(uint8(20));const b=enumFromValue<Flag>(uint8(22));let p:Owner=Make(a);const first=Read(p);Change(p,b);const xs:Owners=[p];return int64(enumValue(first))+int64(enumValue(xs.read(0).value));}`,
	}
}
func enumOwnerBadSources() []ownedArrayCrossBadSource {
	const pre = enumFlagAlias + `type Other=CppEnum<"native_enums.hpp","enum_fixture::Other",uint8>;`
	cases := []ownedArrayCrossBadSource{}
	for _, s := range []string{
		`function result():int64{let p=box(enumFromValue<E>(uint8(1)));boxWrite(p,enumFromValue<Other>(uint8(1)));return 0;}`,
		`function result():int64{const p:Box<E>=box(uint8(1));return 0;}`,
		`function result():int64{const p=box(enumFromValue<E>(uint8(1)));const r=boxRef(p);const xs:Array<Ref<E>>=[r];return len(xs);}`,
		`function result():int64{const a=box(enumFromValue<E>(uint8(1)));const b=box(enumFromValue<Other>(uint8(1)));const x:Array<Box<E>>=[a,b];return len(x);}`,
		`function result():int64{const p=box(enumFromValue<E>(uint8(1)));const r=boxRef(p);const other:Ref<Other>=r;return 0;}`,
		`function result():int64{const p:Box<Box<E>>=box(box(enumFromValue<E>(uint8(1))));return 0;}`,
		`function result():int64{const p:SharedBox<Box<E>>=sharedBox(box(enumFromValue<E>(uint8(1))));return 0;}`,
		`function result():int64{const p:BoundedBox<Box<E>>=tryBox(box(enumFromValue<E>(uint8(1))));return 0;}`,
	} {
		cases = append(cases, ownedArrayCrossBadSource{pre + s, true})
	}
	for _, s := range []string{
		`function result():int64{let p=box(enumFromValue<E>(uint8(1)));const r=boxRef(p);boxWrite(p,enumFromValue<E>(uint8(2)));return int64(enumValue(refRead(r).value));}`,
		`function result():int64{const p=box(enumFromValue<E>(uint8(1)));const r=boxRef(p);const xs:Array<Box<E>>=[p];return len(xs)+int64(enumValue(refRead(r).value));}`,
		`function result():int64{const p=box(enumFromValue<E>(uint8(1)));const moved=p;return int64(enumValue(boxRead(p)))+int64(enumValue(boxRead(moved)));}`,
		`function Escape(p:Box<E>):Ref<E>{return boxRef(p);}function result():int64{return 0;}`,

		`function result():int64{const xs:Array<Box<E>>=[box(enumFromValue<E>(uint8(1)))];const n=xs.clear();return n;}`,
		`function result():int64{let xs:Array<Box<E>>=[];const p=box(enumFromValue<E>(uint8(1)));const ok=xs.insert(-1,p);return int64(enumValue(boxRead(p)));}`,
	} {
		cases = append(cases, ownedArrayCrossBadSource{pre + s, false})
	}
	return cases
}
func TestCPPFrontendEnumOwnersShapes(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	graphs := []map[string]string{enumOwnerModules()}
	for _, s := range enumOwnerShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			d := writeSourceModules(t, files)
			cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(d, "main.kirsrc"), CPPBindings: catalog, Emit: "cpp", Executable: true}, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendEnumOwnersRejections(t *testing.T) {
	for i, c := range enumOwnerBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid enum owner admitted", i, err)
		}
	}
}
func TestCPPFrontendEnumOwnersCompilerMemory(t *testing.T) {
	catalog := nativeEnumCatalog(t)
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		d := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": enumOwnerSource()}, false)
	add(enumOwnerModules(), false)
	add(map[string]string{"main.kirsrc": enumOwnerAllocationSource}, false)
	for _, s := range enumOwnerShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range enumOwnerBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", nativeControlPrelude(t, catalog))
	t.Logf("%d compiler graphs", len(cases))
}
