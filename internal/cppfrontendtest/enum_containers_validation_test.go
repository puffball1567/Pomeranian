package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func enumContainerBadBodies() []string {
	return []string{
		`const a:Types.ListU8=[uint8(1)];return 0;`,
		`const a:Types.ListU8=[];append(a,OtherOne());return 0;`,
		`const a:Types.ListU8=[];arrayWrite(a,0,OneU16());return 0;`,
		`const m:Types.TableU8=new Map<string,Types.EU8>();mapSet(m,"x",OtherOne());return 0;`,
		`const m=new Map<float32,Types.EU8>();return 0;`,
		`const a:Array<CppObject<"owner.hpp","api::Owner">>=[];return 0;`,
		`const a:Array<Box<int64>>=[OneU8()];return 0;`,
		`const a:Array<Ref<int64>>=[];return 0;`,
		`const a:Array<SharedBox<int64>>=[];return 0;`,
		`const a:Array<(v:Box<int64>)=>Types.EU8>=[];return 0;`,
		`let p=box(OneU8());boxWrite(p,OtherOne());return 0;`,
		`const a:Array<Types.ListU8>=[];return toSorted(a).length;`,
		`const packet:Types.PacketU8={items:[],pair:[OneU8(),OneU8()],run:null,value:OneU8()};const a:Array<Types.PacketU8>=[packet];return includes(a,packet)?1:0;`,
		`const a:Types.ListU8=[];return includes(a,OtherOne())?1:0;`,
		`const m=new Map<string,SharedBox<int64>>();return 0;`,
		`const m:Types.TableU8=new Map<string,Types.EU8>();return mapGet(m,uint64(1)).ok?1:0;`,
		`const a:Types.ListU8=[];return arrayRead(a,OneU8()).ok?1:0;`,
	}
}

func enumContainerInvalidFiles(body string) map[string]string {
	files := enumContainerFiles()
	files["main.kirsrc"] = `import type * as Types from "./types.kirsrc";import cpp {OtherOne,OneU8,OneU16} from "enums";function result():int64{` + body + `}`
	return files
}

func TestCPPFrontendEnumContainersRejections(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	for i, body := range enumContainerBadBodies() {
		d := writeSourceModules(t, enumContainerInvalidFiles(body))
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("invalid enum collection source accepted", i, err)
		}
	}
}

func TestCPPFrontendEnumContainersCompilerMemory(t *testing.T) {
	catalog := discoverEnumCatalog(t)
	prelude := nativeControlPrelude(t, catalog)
	d := writeSourceModules(t, enumContainerFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, body := range enumContainerBadBodies() {
		dir := writeSourceModules(t, enumContainerInvalidFiles(body))
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
}
