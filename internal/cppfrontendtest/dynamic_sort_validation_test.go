package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func dynamicSortRejections() []string {
	var sources []string
	for _, body := range []string{
		`toSorted(xs,(a:int64,b:int64):boolean=>a<b);`,
		`toSorted(xs,(a:int64,b:int64):uint64=>0);`,
		`toSorted(xs,(a:int64,b:int64):float64=>0.0);`,
		`toSorted(xs,(a:int64):int64=>a);`,
		`toSorted(xs,(a:uint8,b:uint8):int64=>0);`,
		`toSorted(xs,(a:int64,b:int64,i:int64):int64=>0);`,
		`toSorted(xs,(a:int64,b:int64):int64=>0,1);`,
		`toSorted<int64>(xs,(a:int64,b:int64):int64=>0);`,
		`const cb:(a:int64,b:int64)=>int64=null;toSorted(xs,cb);`,
		`const cb:(a:int64,b:int64)=>int64=null;toSorted(xs,cb??null);`,
		`toSortedBy(xs,(v:int64):float64=>0.0);`,
		`toSortedBy(xs,(v:int64):[1]int64=>[v]);`,
		`toSortedBy(xs,(v:int64):{key:int64}=>({key:v}));`,
		`toSortedBy(xs,(v:int64,i:uint32):int64=>v);`,
		`toSortedBy(xs,(v:uint8):int64=>0);`,
		`toSortedBy(xs);`, `toSortedBy(xs,(v:int64):int64=>v,0);`,
		`toSortedBy<int64>(xs,(v:int64):int64=>v);`,
		`const cb:(v:int64)=>int64=null;toSortedBy(xs,cb);`,
		`let bias=1;toSortedBy(xs,(v:int64):int64=>v+bias);`,
		`const owner=box(1);toSortedBy(xs,(v:int64):int64=>boxRead(owner));`,
	} {
		sources = append(sources, `function result():int64{const xs:Array<int64> = [];`+body+`return 0;}`)
	}
	return sources
}

func testDynamicSortRejections(t *testing.T) {
	for i, source := range dynamicSortRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid sort source", i, err)
		}
	}
	for _, f := range collectionFixtures() {
		for _, op := range []string{"toSorted", "toSortedBy"} {
			cb := `(a:` + f.name + `,b:` + f.name + `):int64=>0`
			if op == "toSortedBy" {
				cb = `(a:` + f.name + `):int64=>0`
			}
			source := `function result():int64{const xs:Array<` + f.name + `> = [];return ` + op + `(xs,` + cb + `).length;}`
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
			if err == nil || len(out) != 0 {
				t.Fatal("sort bypasses hosted profile", f.name, op, err)
			}
		}
	}
	const owners = `function Input(owner:Box<int64>):Array<int64>{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let moved=owner;return boxRead(moved);}`
	for _, expr := range []string{`toSorted(Input(owner),(a:int64,b:int64):int64=>0).length`, `toSortedBy(Input(owner),(a:int64):int64=>a).length`} {
		out, err := generateCPPImport(t, owners+`function result():int64{let owner=box(1);return `+expr+`+Drop(owner);}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("sort hides owner alias", err)
		}
	}
}

func testDynamicSortCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicSortSource(), false}, {dynamicSortEffectsSource, false}}
	for _, source := range dynamicSortRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected raw frontend sources; rejections exit normally with status 1", len(cases))
}
