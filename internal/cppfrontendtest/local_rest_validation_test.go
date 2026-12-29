package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func localRestBadSources() []string {
	out := []string{
		`function result():int64{let saved=1;const f=(...xs:Array<int64>):int64=>saved+len(xs);return f(1);}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>later+len(xs);const later=1;return f();}`,
		`function result():int64{const owner=box(1);const f=(...xs:Array<int64>):int64=>boxRead(owner)+len(xs);return f();}`,
		`function result():int64{const saved=1;const f=(...xs:Array<int64>):int64=>{saved=2;return len(xs);};return f();}`,
		`function F():(xs:Array<int64>)=>int64{const saved=1;return (...xs:Array<int64>):int64=>saved+len(xs);}function result():int64{return 0;}`,
		`function F():(xs:Array<int64>)=>int64{return (...xs:Array<int64>):int64=>len(xs);}function result():int64{return 0;}`,
		`function result():int64{const f:(xs:Array<int64>)=>int64=(...xs:Array<int64>):int64=>len(xs);return 0;}`,
		`function result():int64{let f=(...xs:Array<int64>):int64=>len(xs);return 0;}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);let g=f;return 0;}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);const g:(xs:Array<int64>)=>int64=f;return 0;}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);const fs:[1](xs:Array<int64>)=>int64=[f];return 0;}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);return f("invalid");}`,
		`function result():int64{const f=(head:int64,...xs:Array<int64>):int64=>head;return f();}`,
		`function result():int64{const f=(head:int64,...xs:Array<int64>):int64=>head;const xs:Array<int64>=[1];return f(...xs);}`,
		`function result():int64{const f=(...xs:Array<uint8>):int64=>len(xs);return f(256);}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);const xs:[1]boolean=[true];return f(...xs);}`,
		`function result():int64{const f=(...xs:Array<int64>=[]):int64=>len(xs);return 0;}`,
		`function result():int64{const f=(...xs:Array<int64>,n:int64):int64=>n;return 0;}`,
		`function result():int64{const f=<T>(...xs:Array<T>):Array<T>=>xs;return 0;}`,
		`function F<T>(v:T):int64{const f=(...xs:Array<int64>):int64=>len(xs);return f();}function result():int64{return 0;}`,
		`function F<T>(v:T):int64{return ((...xs:Array<int64>):int64=>len(xs))();}function result():int64{return 0;}`,
		`function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);const rows:Array<Array<int64>>=[[1]];return len(map(rows,f));}`,
		`function result():int64{const rows:Array<Array<int64>>=[[1]];return len(map(rows,(...xs:Array<int64>):int64=>len(xs)));}`,
		`function result():int64{const saved=1;const f=(x:int64=saved,...xs:Array<int64>):int64=>x;return f<boolean>(true);}`,
	}
	return out
}
func TestCPPFrontendLocalRestRejections(t *testing.T) {
	for i, s := range localRestBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid local rest emitted C++", i, err)
		}
	}
}
func TestCPPFrontendLocalRestCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, localRestFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range localRestBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d project graphs: one valid three-module program and %d normal failures", len(cases), len(cases)-1)
}
func TestCPPFrontendLocalRestFreestanding(t *testing.T) {
	const source = `function result():int64{const f=(...xs:Array<int64>):int64=>len(xs);return f();}`
	b, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
	if err == nil || len(b) != 0 {
		t.Fatal("empty local rest bypassed hosted packing policy", err)
	}
	const captured = `function result():int64{const saved=1;return ((x:int64=saved,...xs:Array<int64>):int64=>x)();}`
	b, err = sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true}, strings.NewReader(captured))
	if err == nil || len(b) != 0 {
		t.Fatal("captured local rest bypassed hosted policy", err)
	}
}
