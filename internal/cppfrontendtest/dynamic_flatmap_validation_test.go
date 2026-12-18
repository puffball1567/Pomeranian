package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func dynamicFlatMapRejections() []string {
	var sources []string
	for _, body := range []string{
		`flatMap(xs);`, `flatMap(xs,(v:int64):[1]int64=>[v],1);`,
		`flatMap<int64>(xs,(v:int64):[1]int64=>[v]);`,
		`flatMap(xs,(v:uint8):[1]int64=>[0]);`,
		`flatMap(xs,(v:int64,i:uint32):[1]int64=>[v]);`,
		`flatMap(xs,(v:int64):int64=>v);`, `flatMap(xs,(v:int64):string=>"bad");`,
		`flatMap(xs,(v:int64):boolean=>true);`, `flatMap(xs,(v:int64):void=>assert(true));`,
		`flatMap(xs,(v:int64):[1][1]Box<int64>=>[[box(v)]]);`,
		`flatMap(xs,(v:int64):[1]{n:Box<int64>}=>[{n:box(v)}]);`,
		`flatMap(xs,(v:int64):[1](n:Channel<int64>)=>int64=>[null]);`,
		`const cb:(v:int64)=>[1]int64=null;flatMap(xs,cb);`,
		`const cb:(v:int64)=>Array<int64> = null;flatMap(xs,cb);`,
		`const cb:(v:int64)=>[1]int64=null;flatMap(xs,cb??null);`,
		`let bias=1;flatMap(xs,(v:int64):[1]int64=>[v+bias]);`,
		`const owner=box(1);flatMap(xs,(v:int64):[1]int64=>[boxRead(owner)]);`,
		`const wrong:Array<boolean> = flatMap(xs,(v:int64):[1]int64=>[v]);`,
		`map(xs,(v:int64):Array<Box<int64>> => [box(v)]);`,
		`flat(xs);`,
	} {
		sources = append(sources, `function result():int64{const xs:Array<int64> = [];`+body+`return 0;}`)
	}
	return sources
}

func testDynamicFlatMapRejections(t *testing.T) {
	for i, source := range dynamicFlatMapRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid flatMap source", i, err)
		}
	}
	for _, f := range collectionFixtures() {
		for _, dynamic := range []bool{false, true} {
			result := "[1]" + f.name
			if dynamic {
				result = "Array<" + f.name + "> "
			}
			source := `function result():int64{const xs:Array<` + f.name + `> = [];return flatMap(xs,(v:` + f.name + `):` + result + `=>[v]).length;}`
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
			if err == nil || len(out) != 0 {
				t.Fatal("flatMap bypasses hosted profile", f.name, dynamic, err)
			}
		}
	}
	const owners = `function Input(owner:Box<int64>):Array<int64>{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let moved=owner;return boxRead(moved);}`
	for _, body := range []string{
		`let owner=box(1);return flatMap(Input(owner),(v:int64):[1]int64=>[v]).length+Drop(owner);`,
		`let owner=box(1);const n=Drop(owner);return n+flatMap(Input(owner),(v:int64):Array<int64> => [v]).length;`,
	} {
		out, err := generateCPPImport(t, owners+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("flatMap hides owner conflict", err)
		}
	}
}

func testDynamicFlatMapCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicFlatMapSource(), false}, {dynamicFlatMapEffectsSource, false}}
	for _, source := range dynamicFlatMapRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected raw frontend sources; invalid sources exit normally with status 1", len(cases))
}
