package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

// The frontend lowers this call; KIR rejects copying Box elements.
const dynamicSpliceBoxRejection = `function result():int64{const bad:Array<Box<int64>>=[];toSpliced(bad,0,0);return 0;}`

func dynamicSpliceFrontendRejections() []string {
	var sources []string
	for _, body := range []string{
		`toSpliced();`, `toSpliced(xs);`, `toSpliced(xs,0);`, `toSpliced<int64>(xs,0,1);`,
		`toSpliced(xs,true,1);`, `toSpliced(xs,uint64(0),1);`, `toSpliced(xs,0,uint8(1));`, `toSpliced(xs,0,0.0);`, `toSpliced(xs,"0",1);`,
		`toSpliced(xs,0,1,true);`, `toSpliced(xs,0,1,uint64(1));`, `toSpliced(xs,0,1,"bad");`,
		`toSpliced("text",0,0);`, `const wrong:Array<boolean> = toSpliced(xs,0,0);`,
		`const bad:Array<Array<Box<int64>>> = [];toSpliced(bad,0,0);`,
		`toSpliced(xs,0,0,` + strings.Repeat("1,", 64) + `1);`,
	} {
		sources = append(sources, `function result():int64{const xs:Array<int64> = [];`+body+`return 0;}`)
	}
	return sources
}

func testDynamicSpliceRejections(t *testing.T) {
	for i, source := range append(dynamicSpliceFrontendRejections(), dynamicSpliceBoxRejection) {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid splice", i, err)
		}
	}
	for _, f := range collectionFixtures() {
		source := `function result():int64{const xs:Array<` + f.name + `> = [];return toSpliced(xs,0,0).length;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("splice escaped hosted storage", f.name, err)
		}
	}
	const helpers = `function Input(owner:Box<int64>):Array<int64>{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let taken=owner;return boxRead(taken);}function Mutate(owner:Box<int64>):int64{boxWrite(owner,1);return 0;}`
	for _, body := range []string{
		`return toSpliced(Input(owner),0,0).length+Drop(owner);`,
		`const xs=toSpliced(Input(owner),Drop(owner),0,boxRead(owner));return xs.length;`,
		`const xs=toSpliced(Input(owner),0,0,Drop(owner),Drop(owner));return xs.length;`,
		`const view=boxRef(owner);const xs=toSpliced(Input(owner),0,0,Mutate(owner));return xs.length+refRead(view);`,
	} {
		out, err := generateCPPImport(t, helpers+`function result():int64{let owner=box(1);`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("splice weakened ownership", body, err)
		}
	}
}

func testDynamicSpliceCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicSpliceSource(), false}, {dynamicSpliceEffectsSource, false}, {dynamicSpliceBoxRejection, false}}
	for _, source := range dynamicSpliceFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw compiler sources; invalid input exits normally with status 1", len(cases))
}
