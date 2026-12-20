package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func dynamicValuesRejections() []string {
	return []string{
		`function result():int64{const a:Array<int64> = [];const b:Array<uint64> = [];return (true?a:b).length;}`,
		`function result():int64{const a:Array<int64> = [];return (1?a:a).length;}`,
		`function result():int64{const a:Array<int64> = [];const b:[1]int64=[1];return (true?a:b).length;}`,
		`function result():int64{const a:Array<float32> = [];return toSorted(a).length;}`,
		`function result():int64{const a:Array<float64> = [];return toSorted(a).length;}`,
		`function Sort<T>(a:Array<T>):Array<T>{return toSorted(a);}function result():int64{return 0;}`,
		`function result():int64{const a:Array<int64> = [];return toSorted<int64>(a).length;}`,
		`function result():int64{const a:Array<int64> = [];const b:Array<string> = toSorted(a);return b.length;}`,
		`function result():int64{return toSorted().length;}`,
		`function result():int64{const a:Array<int64> = [];return toSorted(a,0).length;}`,
		`function result():int64{const a:Array<int64> = [];return toSorted(a,true).length;}`,
		`function result():int64{const a:Array<Box<int64>> = [];const b:Array<Box<uint64>> = [];return (true?a:b).length;}`,
	}
}

func testDynamicValuesRejections(t *testing.T) {
	for i, source := range dynamicValuesRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid dynamic value source", i, err)
		}
	}
	for _, f := range collectionFixtures() {
		source := `function result():int64{const a:Array<` + f.name + `> = [];return (true?a:a).length;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("dynamic selection escaped hosted profile", f.name, err)
		}
	}
	const ownerFunctions = `function Input(owner:Box<int64>):Array<int64>{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let moved=owner;return boxRead(moved);}`
	for _, body := range []string{
		`let owner=box(1);const xs:Array<int64> = [];const n=Drop(owner);return n+(true?Input(owner):xs).length;`,
		`let owner=box(1);const xs:Array<int64> = [];const n=Drop(owner);return n+(boxRead(owner)==1?xs:xs).length;`,
		`let owner=box(1);return toSorted(Input(owner)).length+Drop(owner);`,
		`let owner=box(1);const n=Drop(owner);return n+toSorted(Input(owner)).length;`,
	} {
		out, err := generateCPPImport(t, ownerFunctions+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("conditional/sort hid owner conflict", err)
		}
	}
}

func testDynamicValuesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicValuesSource(), false}, {dynamicValuesEffectsSource, false}}
	for _, source := range dynamicValuesRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected raw frontend sources; rejected sources exit normally with status 1", len(cases))
}
