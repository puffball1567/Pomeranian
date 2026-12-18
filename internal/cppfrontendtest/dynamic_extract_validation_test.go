package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func dynamicExtractRejections() []string {
	var sources []string
	for _, body := range []string{
		`arrayPop();`, `arrayShift();`, `arrayRemoveAt();`, `arrayPop(xs,0);`, `arrayShift(xs,0);`, `arrayRemoveAt(xs);`, `arrayRemoveAt(xs,0,1);`,
		`arrayPop<int64>(xs);`, `arrayShift<int64>(xs);`, `arrayRemoveAt<int64>(xs,0);`,
		`arrayRemoveAt(xs,true);`, `arrayRemoveAt(xs,0.0);`, `arrayRemoveAt(xs,"0");`,
		`arrayPop([1,2]);`, `arrayShift("text");`, `arrayRemoveAt(1,0);`,
		`const wrong:{ok:boolean,value:boolean,rest:Array<int64>}=arrayPop(xs);`,
		`const wrong:{ok:boolean,value:int64}=arrayShift(xs);`,
		`const wrong:{ok:boolean,value:int64,rest:Array<uint64>}=arrayRemoveAt(xs,0);`,
	} {
		sources = append(sources, `function result():int64{const xs:Array<int64> = [];`+body+`return 0;}`)
	}
	return sources
}

func testDynamicExtractRejections(t *testing.T) {
	for i, source := range dynamicExtractRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid extraction source", i, err)
		}
	}
	for _, f := range collectionFixtures() {
		for _, op := range []string{"arrayPop", "arrayShift", "arrayRemoveAt"} {
			args := "xs"
			if op == "arrayRemoveAt" {
				args += ",0"
			}
			source := `function result():int64{const xs:Array<` + f.name + `> = [];return ` + op + `(` + args + `).rest.length;}`
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
			if err == nil || len(out) != 0 {
				t.Fatal("extraction escaped hosted profile", f.name, op, err)
			}
		}
	}
	const owners = `function Input(owner:Box<int64>):Array<int64>{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let taken=owner;return boxRead(taken);}`
	for _, expr := range []string{`arrayPop(Input(owner)).rest.length`, `arrayShift(Input(owner)).rest.length`, `arrayRemoveAt(Input(owner),0).rest.length`} {
		out, err := generateCPPImport(t, owners+`function result():int64{let owner=box(1);return `+expr+`+Drop(owner);}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("extraction hid enclosing owner conflict", err)
		}
	}
}

func testDynamicExtractCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicExtractSource(), false}, {dynamicExtractEffectsSource, false}}
	for _, source := range dynamicExtractRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected raw frontend sources; rejections exit normally with status 1", len(cases))
}
