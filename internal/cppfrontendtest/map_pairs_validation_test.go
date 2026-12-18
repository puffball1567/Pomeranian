package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func mapPairsBadSources() []string {
	bodies := []string{
		`mapPairs();`, `mapPairs(1);`, `mapPairs(table,table);`,
		`table.pairs(1);`, `table.pairs<string>();`, `const read=table.pairs;`,
		`mapFromPairs(table);`, `mapFromPairs(mapEntries(table));`,
		`const xs:Array<[string,string,string]>=[["a","b","c"]];mapFromPairs(xs);`,
		`const xs:[1][string,string]=[["a","b"]];mapFromPairs(xs);`,
		`const xs:Array<[float64,string]>=[[1.0,"b"]];mapFromPairs(xs);`,
		`for(const [key,value,extra] of table){}`,
		`for(const [key,value,extra,...rest] of table){}`,
		`for(const [key,value] of table){key="new";}`,
		`for(const [key,value] of table){const wrong:int64=value;}`,
		`for(const [key,value] of table.entries()){}`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, `function result():int64{const table=new Map<string,string>();`+body+`return 0;}`)
	}
	return sources
}

func TestCPPFrontendMapPairsRejections(t *testing.T) {
	for i, source := range mapPairsBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid Map pair operation accepted", i, err)
		}
	}
	for _, source := range []string{
		`function result():int64{const table=new Map<int64,int64>();return len(mapPairs(table));}`,
		`function result():int64{const pairs:Array<[int64,int64]>=[];return len(mapFromPairs(pairs));}`,
		`function result():int64{let sum=0;for(const [key,value] of new Map<int64,int64>()){sum+=key+value;}return sum;}`,
	} {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(cpp) != 0 {
			t.Fatal("Map pairs escaped hosted allocation profile", err)
		}
	}
}

func TestCPPFrontendMapPairsCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(source string, reject bool) {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(mapPairsSource(mapEntriesNativeProfiles()[:2], false), false)
	add(mapPairsEffects, false)
	for _, source := range mapPairsBadSources() {
		add(source, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(cases)-2)
}
