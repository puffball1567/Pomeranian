package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

// Generic resource arguments are type-correct before KIR ownership validation.
const restArrowOwnedArgument = `const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{let owner=box(1);return len(F(owner));}`

func restArrowBadSources() []string {
	sources := []string{
		`const F=(...xs:Array<int64>,n:int64):int64=>n;`,
		`const F=(...xs:int64):int64=>xs;`,
		`const F=(...xs:Array<int64>=[]):int64=>len(xs);`,
		`const F=(x:int64=1,y:int64,...xs:Array<int64>):int64=>x;`,
		`const F=(x:int64,...x:Array<int64>):int64=>x;`,
		`const F=(...this:Array<int64>):int64=>len(this);`,
		`export c const F=(...xs:Array<int64>):int64=>len(xs);`,
		`export const F=(...xs:Array<int64>):int64=>len(xs);`,
		`const result=(...xs:Array<int64>):int64=>len(xs);`,
		`function result():int64{let F=(...xs:Array<int64>):int64=>len(xs);return 0;}`,
		`function result():int64{let saved=1;const F=(...xs:Array<int64>):int64=>len(xs)+saved;return 0;}`,
		`const F=<T extends unsignedInteger>(...xs:Array<T>):Array<T>=>xs;function result():int64{return len(F(int64(1)));}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{return len(F());}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{return len(F(1,"invalid"));}`,
		`const F=(head:int64,...xs:Array<int64>):int64=>head;function result():int64{const xs:Array<int64>=[1];return F(...xs);}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{const xs:[2]int64=[1,2];return len(F(...xs,"invalid"));}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{const f:(xs:Array<int64>)=>Array<int64>=F;return 0;}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{let f=F<int64>;return 0;}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{const f=F<uint8>;return len(f(256));}`,
		`const F=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{const f=F<int64>;return len(f("invalid"));}`,
		`const F=(...xs:Array<int64>):int64=>len(xs);function F(x:int64):int64{return x;}function result():int64{return 0;}`,
	}
	sources = append(sources, `const F=(...xs:Array<int64>):int64=>len(xs);function result():int64{return F(`+strings.TrimSuffix(strings.Repeat("1,", 65), ",")+`);}`)
	for i, s := range sources {
		if !strings.Contains(s, "function result") && !strings.Contains(s, "const result=") {
			sources[i] += `function result():int64{return 0;}`
		}
	}
	return sources
}
func TestCPPFrontendRestArrowsRejections(t *testing.T) {
	for i, s := range append(restArrowBadSources(), restArrowOwnedArgument) {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid rest arrow emitted C++", i, err)
		}
	}
}
func TestCPPFrontendRestArrowsCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, restArrowFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	owned := writeSourceModules(t, map[string]string{"main.kirsrc": restArrowOwnedArgument})
	cases = append(cases, standardTextCompilerInput{filepath.Join(owned, "main.kirsrc"), false})
	for _, s := range restArrowBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d source graphs: one four-module graph, one KIR rejection and %d frontend rejections", len(cases), len(cases)-2)
}
func TestCPPFrontendRestArrowsBoundaries(t *testing.T) {
	const s = `const Gather=<T>(...xs:Array<T>):Array<T>=>xs;function result():int64{return len(Gather<int64>());}`
	b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
	if err == nil || len(b) != 0 {
		t.Fatal("rest arrow bypassed freestanding allocator policy", err)
	}
	for _, source := range []string{`export const Count=(...xs:Array<int64>):int64=>len(xs);`, `export c const Count=(...xs:Array<int64>):int64=>len(xs);`, `export const Gather=<T>(...xs:Array<T>):Array<T>=>xs;`} {
		b, err = sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Library: "invalid_rest"}, strings.NewReader(source))
		if err == nil || len(b) != 0 {
			t.Fatal("rest arrow exposed native variadic ABI", err)
		}
	}
}
