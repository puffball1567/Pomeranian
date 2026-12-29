package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func valueCollectionsFrontendRejections() []string {
	var sources []string
	for _, body := range []string{
		`mapEntries();`, `mapFromEntries();`, `mapEntries(table,0);`, `mapFromEntries(entries,0);`, `mapEntries<int64>(table);`, `mapFromEntries<int64>(entries);`,
		`mapEntries(entries);`, `mapFromEntries(table);`, `mapFromEntries([1]);`, `mapFromEntries([{key:1}]);`, `mapFromEntries([{key:1,value:2,extra:3}]);`,
		`const invalid:Array<{key:float64,value:int64}> = [{key:1.0,value:2}];mapFromEntries(invalid);`,
		`const rows:Array<{key:int64_t,value:int64_t[2]}> = [{key:1,value:[2,3]}];const wrong:Map<int64_t,int64_t> = mapFromEntries(rows);`,
		`const wrong:Map<string,int64> = mapFromEntries(entries);`, `const wrong:Array<{key:string,value:int64}> = mapEntries(table);`,
	} {
		sources = append(sources, `function result():int64{const table=new Map<int64,int64>();const entries:Array<{key:int64,value:int64}> = [{key:1,value:2}];`+body+`return 0;}`)
	}
	for _, typ := range []string{`{owner:Box<int64>}`, `{items:Array<Ref<int64_t>>}`, `{table:Map<int64_t,SharedBox<int64_t>>}`, `{callback:(v:Box<int64_t>)=>int64_t}`, `Ref<int64_t>[0]`, `[2]Box<int64>`} {
		sources = append(sources, `function result():int64{const xs:Array<`+typ+`> = [];return xs.length;}`)
	}
	sources = append(sources, `function F<T>(xs:Array<{value:T}>):int64{return xs.length;}function result():int64{return 0;}`,
		`function result():int64{const xs:Array<{value:int64}> = [{value:1}];const sorted=toSorted(xs);return sorted.length;}`)
	return sources
}

const valueCollectionsOwnershipHelpers = `function Input(owner:Box<int64>):Map<int64,int64>{let table=new Map<int64,int64>();return mapSet(table,1,boxRead(owner));}function Drop(owner:Box<int64>):int64{let taken=owner;return boxRead(taken);}function Consume(owner:Box<int64>):Map<int64,int64>{let taken=owner;let table=new Map<int64,int64>();return mapSet(table,1,boxRead(taken));}function Mutate(owner:Box<int64>):Array<{key:int64,value:int64}>{boxWrite(owner,2);return [{key:1,value:boxRead(owner)}];}`

func valueCollectionsOwnershipRejections() []string {
	var sources []string
	for _, body := range []string{`return mapEntries(Input(owner)).length+Drop(owner);`, `const xs=mapEntries(Consume(owner));return xs.length+boxRead(owner);`, `const view=boxRef(owner);const m=mapFromEntries(Mutate(owner));return len(m)+refRead(view).value;`} {
		sources = append(sources, valueCollectionsOwnershipHelpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`)
	}
	return sources
}

func valueCollectionsRejections() []string {
	return append(valueCollectionsFrontendRejections(), valueCollectionsOwnershipRejections()...)
}

func testValueCollectionsRejections(t *testing.T) {
	for i, source := range valueCollectionsRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("unsafe or invalid collection accepted", i, err)
		}
	}
	for i, source := range valueCollectionsOwnershipRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		reason := []string{"incompatible within one expression", "used after consume", "live read-only reference"}[i]
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), reason) {
			t.Fatal("ownership rejected for the wrong reason", i, err)
		}
	}
	for _, body := range []string{
		`const xs=mapEntries(Input(owner));const used=Drop(owner);return xs.length+used;`,
		`const xs=mapEntries(Consume(owner));return xs.length;`,
		`const m=mapFromEntries(Mutate(owner));const view=boxRef(owner);return len(m)+refRead(view).value;`,
	} {
		out, err := generateCPPImport(t, valueCollectionsOwnershipHelpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err != nil || len(out) == 0 {
			t.Fatal("ownership rejection control is not a valid program", err)
		}
	}
	for _, body := range []string{`const m=new Map<int64,int64>();return mapEntries(m).length;`, `const xs:Array<{key:int64,value:int64}> = [];return len(mapFromEntries(xs));`, `const xs:Array<[2]string> = [];return xs.length;`} {
		source := `function result():int64{` + body + `}`
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
			t.Fatal("invalid hosted rejection scaffold", err)
		}
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("hosted allocation escaped freestanding profile", err)
		}
	}
}

func valueCollectionsCompilerMemoryCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{dynamicAggregateSource(dynamicAggregateProfiles()[:4]), false}, {mapEntriesSource(mapEntriesNativeProfiles()[:2]), false}, {mapEntriesEffectsSource, false}}
	for _, source := range valueCollectionsFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	// Ownership is enforced at the KIR validation stage. Raw frontend output
	// remains an ordinary successful serialization, rejected by the full driver.
	for _, source := range valueCollectionsOwnershipRejections() {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	return cases
}

func testValueCollectionsCompilerMemory(t *testing.T) {
	cases := valueCollectionsCompilerMemoryCases()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw compiler inputs: three valid programs, 23 frontend status-1 errors and three raw serializations rejected later by KIR ownership validation", len(cases))
}
