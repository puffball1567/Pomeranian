package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func enumMapKeyBadSources() []string {
	const prefix = `import type {EU8 as E,TableU8 as Table} from "./types.kirsrc";type Other=CppEnum<"native_enums.hpp","enum_fixture::Other",uint8>;`
	var out []string
	for _, body := range []string{
		`mapSet(m,uint8(1),uint64(1));return 0;`,
		`mapGet(m,enumFromValue<Other>(uint8(1)));return 0;`,
		`mapSet(m,enumFromValue<Other>(uint8(1)),uint64(1));return 0;`,
		`mapMerge(m,new Map<Other,uint64>());return 0;`,
		`const keys:Array<Other>=[];const values:Array<uint64>=[];const wrong:Table=mapFromArrays(keys,values).value;return 0;`,
		`const wrong=new Map<float64,uint64>();return 0;`,
		`const wrong=new Map<Array<E>,uint64>();return 0;`,
		`const wrong=new Map<{key:E},uint64>();return 0;`,
		`const wrong=new Map<CppObject<"owner.hpp","api::Owner">,uint64>();return 0;`,
		`const wrong=new Map<(v:E)=>E,uint64>();return 0;`,
		`const wrong=new Map<E,Box<int64>>();return 0;`,
		`const xs:Array<Table>=[];return toSorted(xs).length;`,
		`return m==m?1:0;`,
	} {
		out = append(out, prefix+`function result():int64{const m:Table=new Map<E,uint64>();`+body+`}`)
	}
	out = append(out, prefix+`function Invalid<K extends comparable>(v:K):void{const m=new Map<K,uint64>();}function result():int64{return 0;}`)
	return out
}

func enumMapKeyInvalidFiles(source string) map[string]string {
	files := enumMapKeyFiles()
	files["main.kirsrc"] = source
	return files
}

func TestCPPFrontendEnumMapKeysRejections(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	for i, source := range enumMapKeyBadSources() {
		d := writeSourceModules(t, enumMapKeyInvalidFiles(source))
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("invalid enum map key accepted", i, err)
		}
	}
}

func TestCPPFrontendEnumMapKeysCompilerMemory(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	prelude := nativeControlPrelude(t, catalog)
	d := writeSourceModules(t, enumMapKeyFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, source := range enumMapKeyBadSources() {
		d := writeSourceModules(t, enumMapKeyInvalidFiles(source))
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
}

func TestCPPFrontendEnumMapKeysABIBoundaries(t *testing.T) {
	for _, typ := range []string{`Map<E,boolean>`, `Array<Map<E,boolean>>`, `(m:Map<E,boolean>)=>Map<E,boolean>`} {
		source := `type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;export function Copy(v:` + typ + `):` + typ + `{return v;}`
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "kir", Library: "invalid_key_api"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("private enum key map reached public ABI", typ, err)
		}
	}
}
