package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func enumLifetimeShapes() []string {
	return []string{
		enumFlagAlias + `function result():int64{let p=sharedBox(enumFromValue<E>(uint8(14)));const w=weakBox(p);let n:int64=0;for(let i=0;i<3;i++){switch(i){case 2:{const alias=p;p=null;n+=int64(enumValue(weakRead(w).value));sharedRead(alias);}break;default:n+=int64(enumValue(sharedRead(p).value));break;}}return !weakRead(w).ok?n:0;}`,
		enumFlagAlias + `function Expired():WeakBox<E>{const p=sharedBox(enumFromValue<E>(uint8(7)));return weakBox(p);}function Keep(p:SharedBox<E>):SharedBox<E>{return p;}function result():int64{let p=sharedBox(enumFromValue<E>(uint8(42)));const kept=Keep(p);p=null;return !weakRead(Expired()).ok?int64(enumValue(sharedRead(kept).value)):0;}`,
		enumFlagAlias + `function result():int64{let total:int64=0;for(let i=0;i<4;i++){const p=tryBox(enumFromValue<E>(uint8(14)));if(i==3){break;}total+=int64(enumValue(boxReadChecked(p).value));continue;}const last=tryBox(enumFromValue<E>(uint8(9)));return boxHas(last)?total:0;}`,
		enumFlagAlias + `function Make(ok:boolean):BoundedBox<E>{return ok?tryBox(enumFromValue<E>(uint8(20))):tryBox(enumFromValue<E>(uint8(22)));}function Take(p:BoundedBox<E>):E{const owned=p;return boxReadChecked(owned).value;}function result():int64{const a=Take(Make(true));const b=Take(Make(false));return int64(enumValue(a))+int64(enumValue(b));}`,
		enumFlagAlias + `function result():int64{const p=box(enumFromValue<E>(uint8(20)));const shared=sharedBox(boxRead(p));const w=weakBox(shared);let bounded=tryBox(weakRead(w).value);const ok=boxWriteChecked(bounded,enumFromValue<E>(uint8(22)));return ok?int64(enumValue(sharedRead(shared).value))+int64(enumValue(boxReadChecked(bounded).value)):0;}`,
		enumFlagAlias + `type Wide=CppEnum<"native_enums.hpp","enum_fixture::U64",uint64>;function Drop(p:BoundedBox<Wide>):uint64{const owned=p;return enumValue(boxReadChecked(owned).value);}function result():int64{const bits=Drop(tryBox(enumFromValue<Wide>(uint64(18446744073709551615))));const narrow=tryBox(enumFromValue<E>(uint8(42)));return bits==uint64(18446744073709551615)&&boxHas(narrow)?int64(enumValue(boxReadChecked(narrow).value)):0;}`,
		enumFlagAlias + `function result():int64{try{const p=tryBox(enumFromValue<E>(uint8(7)));throw 3;}catch(e){const fresh=tryBox(enumFromValue<E>(uint8(42)));return e==3&&boxHas(fresh)?int64(enumValue(boxReadChecked(fresh).value)):0;}}`,
	}
}
func enumLifetimeModules() map[string]string {
	return map[string]string{
		"types.kirsrc": `export type Flag=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export type Shared=SharedBox<Flag>;export type Watch=WeakBox<Flag>;export type Limited=BoundedBox<Flag>;export function Make(v:Flag):Shared{return sharedBox(v);}export function Observe(p:Shared):Watch{return weakBox(p);}export function Take(p:Limited):Flag{const owned=p;return boxReadChecked(owned).value;}`,
		"main.kirsrc":  `import {Flag,Shared,Watch,Limited,Make,Observe,Take} from "./types.kirsrc";function result():int64{let p:Shared=Make(enumFromValue<Flag>(uint8(20)));const w:Watch=Observe(p);const snapshot=weakRead(w).value;p=null;const bounded:Limited=tryBox(enumFromValue<Flag>(uint8(22)));return !weakRead(w).ok?int64(enumValue(snapshot))+int64(enumValue(Take(bounded))):0;}`,
	}
}
func enumLifetimeBadSources() []ownedArrayCrossBadSource {
	const pre = enumFlagAlias + `type Other=CppEnum<"native_enums.hpp","enum_fixture::Other",uint8>;`
	var out []ownedArrayCrossBadSource
	for _, s := range []string{
		`function result():int64{const p:SharedBox<E>=sharedBox(uint8(1));return 0;}`,
		`function result():int64{const p:SharedBox<Other>=sharedBox(enumFromValue<E>(uint8(1)));return 0;}`,
		`function result():int64{const p=sharedBox(enumFromValue<E>(uint8(1)));const w:WeakBox<Other>=weakBox(p);return 0;}`,
		`function result():int64{const p=sharedBox(enumFromValue<E>(uint8(1)));const q=sharedBox(enumFromValue<Other>(uint8(1)));return sharedEqual(p,q)?1:0;}`,
		`function result():int64{let p=tryBox(enumFromValue<E>(uint8(1)));boxWriteChecked(p,enumFromValue<Other>(uint8(2)));return 0;}`,
		`function result():int64{const p:BoundedBox<E>=tryBox(uint8(1));return 0;}`,
		`function result():int64{const p=sharedBox(enumFromValue<E>(uint8(1)));const xs=[p];return len(xs);}`,
		`function result():int64{const p=tryBox(enumFromValue<E>(uint8(1)));const field={p:p};return 0;}`,
		`function result():int64{const p:SharedBox<SharedBox<E>>=sharedBox(sharedBox(enumFromValue<E>(uint8(1))));return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{pre + s, true})
	}
	for _, s := range []string{
		`function result():int64{const p=tryBox(enumFromValue<E>(uint8(1)));boxWriteChecked(p,enumFromValue<E>(uint8(2)));return 0;}`,
		`function Take(p:BoundedBox<E>):E{const owned=p;return boxReadChecked(owned).value;}function result():int64{const p=tryBox(enumFromValue<E>(uint8(1)));const v=Take(p);return boxHas(p)?int64(enumValue(v)):0;}`,
		`function Change(p:BoundedBox<E>):boolean{return boxWriteChecked(p,enumFromValue<E>(uint8(2)));}function result():int64{const p=tryBox(enumFromValue<E>(uint8(1)));Change(p);return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{pre + s, false})
	}
	return out
}
func TestCPPFrontendEnumLifetimeShapes(t *testing.T) {
	nativeEnumCatalog(t)
	slots := uint32(1)
	graphs := []map[string]string{enumLifetimeModules()}
	for _, s := range enumLifetimeShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{BoxSlots: &slots})
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"}, "-Itestdata")
		})
	}
}
func TestCPPFrontendEnumLifetimeRejections(t *testing.T) {
	slots := uint32(2)
	for i, c := range enumLifetimeBadSources() {
		data, diagnostic, frontendErr := invoke(t, buildFrontend(t), c.source)
		if c.frontendReject {
			if frontendErr == nil || len(data) != 0 || diagnostic == "" {
				t.Fatal("missing frontend rejection", i, frontendErr, diagnostic)
			}
		} else if frontendErr != nil || diagnostic != "" || len(data) == 0 {
			t.Fatal("unexpected frontend rejection", i, frontendErr, diagnostic)
		}
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp", BoxSlots: &slots})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid enum storage admitted", i, err)
		}
	}
	out, err := generateCPPImport(t, enumFlagAlias+`function result():int64{const p=tryBox(enumFromValue<E>(uint8(1)));return 0;}`, sourcecompiler.Options{Emit: "cpp"})
	if err == nil || len(out) != 0 {
		t.Fatal("bounded enum without configured slots")
	}
	for _, typ := range []string{"SharedBox<E>", "WeakBox<E>", "BoundedBox<E>"} {
		source := enumFlagAlias + `export c function Pass(p:` + typ + `):` + typ + `{return p;}`
		out, diagnostic, err := invokeLibrary(t, buildFrontend(t), source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "C ABI export result") {
			t.Fatal("undefined native enum handle ABI", typ, err, diagnostic)
		}
	}
}
func TestCPPFrontendEnumLifetimeCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		d := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), reject})
	}
	add(map[string]string{"main.kirsrc": enumLifetimeSource()}, false)
	add(map[string]string{"main.kirsrc": enumLifetimeAllocationSource()}, false)
	add(enumLifetimeModules(), false)
	example, err := os.ReadFile("../../examples/enum-lifetimes.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	add(map[string]string{"main.kirsrc": string(example)}, false)
	for _, s := range enumLifetimeShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range enumLifetimeBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: native enum shared/weak/bounded sources and stage-specific rejections", len(cases))
}
