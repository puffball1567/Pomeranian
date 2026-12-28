package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func mapRangesFrontendRejections() []string {
	var sources []string
	for _, body := range []string{
		`new Map<int64,string>(entries,entries);`,
		`new Map<string,string>(entries);`, `new Map<int64,int64>(entries);`,
		`new Map<int64,string>([{key:1}]);`, `new Map<int64,string>([{key:1,value:"ok",extra:2}]);`,
		`new Map<int8,uint8>([{key:128,value:1}]);`, `new Map<int8,uint8>([{key:1,value:256}]);`,
		`new Map<float64,string>([]);`, `new Map<int64,[2]Box<int64>>([]);`,
		`new Map<int64,string>(table);`, `new Map<int64,string>(null);`,
		`const fixed:[1]{key:int64,value:string} = [{key:1,value:"ok"}];new Map<int64,string>(fixed);`,
		`for(const [key,value,extra] of table){}`, `for(const [i,entry] of table.entries()){}`,
		`for(const entry of table.entries(1)){}`, `for(const entry of 1){}`,
		`for(const {key,value} of table){key=2;}`, `for(const {missing} of table){}`,
		`for(const entry of table){const wrong:int64=entry.value;}`,
	} {
		sources = append(sources, `function result():int64{const entries:Array<{key:int64,value:string}> = [{key:1,value:"ok"}];const table=new Map<int64,string>(entries);`+body+`return 0;}`)
	}
	return sources
}

func mapRangesOwnershipRejections() []string {
	var sources []string
	for _, body := range []string{
		`return len(new Map<int64,int64>(Mutate(owner)))+Drop(owner);`,
		`let sum=0;for(const entry of Consume(owner)){sum+=entry.value;}return sum+boxRead(owner);`,
		`const view=boxRef(owner);let sum=0;for(const entry of new Map<int64,int64>(Mutate(owner))){sum+=entry.value;}return sum+refRead(view).value;`,
	} {
		sources = append(sources, valueCollectionsOwnershipHelpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`)
	}
	return sources
}

func testMapRangesRejections(t *testing.T) {
	for i, source := range mapRangesFrontendRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid constructor/range accepted", i, err)
		}
	}
	for i, source := range mapRangesOwnershipRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		reason := []string{"incompatible within one expression", "used after consume", "live read-only reference"}[i]
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), reason) {
			t.Fatal("wrong ownership rejection", i, err)
		}
	}
	for _, body := range []string{
		`const table=new Map<int64,int64>(Mutate(owner));const used=Drop(owner);return len(table)+used;`,
		`let sum=0;for(const entry of Consume(owner)){sum+=entry.value;}return sum;`,
		`const table=new Map<int64,int64>(Mutate(owner));const view=boxRef(owner);let sum=0;for(const entry of table){sum+=entry.value;}return sum+refRead(view).value;`,
	} {
		out, err := generateCPPImport(t, valueCollectionsOwnershipHelpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err != nil || len(out) == 0 {
			t.Fatal("invalid ownership positive control", err)
		}
	}
	for _, source := range []string{
		`function result():int64{return len(new Map<int64,string>([]));}`,
		`function result():int64{let count=0;for(const entry of new Map<int64,string>([{key:1,value:"ok"}])){count++;}return count;}`,
	} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
			t.Fatal("invalid hosted profile scaffold", err)
		}
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
			t.Fatal("allocating range/constructor escaped hosted profile")
		}
	}
}

func mapRangesCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{mapRangesSource(mapEntriesNativeProfiles()[:2], false), false}, {mapRangesEffectsSource, false}}
	for _, source := range mapRangesFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	for _, source := range mapRangesOwnershipRejections() {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	return cases
}

func testMapRangesCompilerMemory(t *testing.T) {
	cases := mapRangesCompilerCases()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw inputs: valid constructors/ranges, ordinary frontend errors and raw serializations rejected by KIR ownership validation", len(cases))
}
