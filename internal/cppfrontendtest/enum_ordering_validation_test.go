package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func enumOrderingBadSources() []string {
	const prefix = `import type {EU8 as E,RowU8 as Row} from "./types.kirsrc";import cpp {OtherOne} from "enums";` + enumOrderingGenerics
	var sources []string
	for _, body := range []string{
		`return len(toSorted([float64(1.0)]));`,
		`const xs:Array<float32>=[];return toSorted(xs).length;`,
		`const xs:[1]E=[e];return len(toSortedBy(xs,(v:E):float64=>1.0));`,
		`const xs:Array<E>=[];return toSortedBy(xs,(v:E):float32=>1.0).length;`,
		`return len(toSortedBy([e],(v:E):[1]E=>[v]));`,
		`const xs:Array<E>=[];return toSortedBy(xs,(v:E):{key:E}=>({key:v})).length;`,
		`const xs:Array<E>=[e,OtherOne()];return toSorted(xs).length;`,
		`return int64(enumValue(Lower(e,OtherOne())));`,
		`return int64(enumValue(Integer(e)));`,
		`return int64(enumValue(Number(e)));`,
		`return Lower(true,false)?1:0;`,
		`const key:(v:E)=>E=null;const xs:Array<E>=[];return toSortedBy(xs,key).length;`,
		`return len(toSorted([e],(a:E,b:E):E=>a));`,
		`const row:Row={key:e,id:0,values:[e]};const xs:Array<Row>=[row];return toSorted(xs).length;`,
	} {
		sources = append(sources, prefix+`function Integer<T extends integer>(v:T):T{return v;}function Number<T extends number>(v:T):T{return v;}function result():int64{const e=enumFromValue<E>(uint8(1));`+body+`}`)
	}
	return sources
}

func enumOrderingInvalidFiles(source string) map[string]string {
	files := enumOrderingFiles()
	files["main.kirsrc"] = source
	return files
}

func TestCPPFrontendEnumOrderingRejections(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	for i, source := range enumOrderingBadSources() {
		d := writeSourceModules(t, enumOrderingInvalidFiles(source))
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(out) != 0 {
			t.Fatal("invalid enum ordering accepted", i, err)
		}
	}
}

func TestCPPFrontendEnumOrderingCompilerMemory(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	prelude := nativeControlPrelude(t, catalog)
	d := writeSourceModules(t, enumOrderingFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, source := range enumOrderingBadSources() {
		d := writeSourceModules(t, enumOrderingInvalidFiles(source))
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
}
