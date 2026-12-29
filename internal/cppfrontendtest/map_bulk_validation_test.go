package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func mapBulkRejections() []string {
	var sources []string
	for _, body := range []string{
		`mapFromArrays();`, `mapFromArrays(keys);`, `mapFromArrays(keys,values,keys);`, `mapFromArrays<int64>(keys,values);`,
		`mapFromArrays(table,values);`, `mapFromArrays(keys,table);`, `mapFromArrays([1],values);`, `mapFromArrays(keys,["x"]);`,
		`const floats:Array<float32> = [];mapFromArrays(floats,values);`, `const wrong:Map<int64,string> = mapFromArrays(keys,values);`,
		`mapMerge();`, `mapMerge(table);`, `mapMerge(table,table,table);`, `mapMerge<int64>(table,table);`,
		`mapMerge(keys,table);`, `mapMerge(table,values);`, `const other=new Map<int32,string>();mapMerge(table,other);`,
		`const wrong:Array<string> = mapMerge(table,table);`, `return mapFromArrays(keys,values);`,
	} {
		sources = append(sources, `function result():int64{const keys:Array<int64> = [];const values:Array<string> = [];const table=new Map<int64,string>();`+body+`return 0;}`)
	}
	return sources
}

func testMapBulkRejections(t *testing.T) {
	for i, source := range mapBulkRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid bulk", i, err)
		}
	}
	for _, source := range []string{
		`function result():int64{const keys:Array<int64> = [];const values:Array<int64> = [];return len(mapFromArrays(keys,values).value);}`,
		`function result():int64{const table=new Map<string,string>();return len(mapMerge(table,table));}`,
	} {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("bulk escaped hosted storage", err)
		}
	}
	const helpers = `function Keys(owner:Box<int64>):Array<int64>{const xs:Array<int64> = [boxRead(owner)];return xs;}function Drop(owner:Box<int64>):Array<int64>{let taken=owner;const xs:Array<int64> = [boxRead(taken)];return xs;}function Table(owner:Box<int64>):Map<int64,int64>{let table=new Map<int64,int64>();return mapSet(table,1,boxRead(owner));}function Consume(owner:Box<int64>):Map<int64,int64>{let taken=owner;return Table(taken);}`
	for _, body := range []string{
		`const made=mapFromArrays(Keys(owner),Drop(owner));return len(made.value);`,
		`const made=mapFromArrays(Drop(owner),Keys(owner));return len(made.value);`,
		`const made=mapMerge(Table(owner),Consume(owner));return len(made);`,
		`const made=mapMerge(Consume(owner),Table(owner));return len(made);`,
	} {
		out, err := generateCPPImport(t, helpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("bulk weakened owner rules", body, err)
		}
	}
}

func testMapBulkCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{mapBulkSource(mapSnapshotProfiles()[:12]), false}, {mapBulkEffectsSource, false}}
	for _, source := range mapBulkRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw compiler inputs: accepted bulk construction/composition and normal status-1 diagnostics", len(cases))
}
