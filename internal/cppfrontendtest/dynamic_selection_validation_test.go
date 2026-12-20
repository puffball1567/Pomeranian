package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func dynamicSelectionRejections() []string {
	var sources []string
	for _, body := range []string{
		`filter(xs,(v:int64):int64=>v);`, `filter(xs,(v:uint8):boolean=>true);`,
		`filter(xs,(v:int64,i:uint32):boolean=>true);`, `filter(xs);`,
		`filter<int64>(xs,(v:int64):boolean=>true);`, `filter([1,2],(v:int64):boolean=>true,0);`,
		`find(xs,(v:int64):int64=>v);`, `findLast(xs,(v:uint8):boolean=>true);`,
		`findOr(xs,(v:int64):boolean=>true);`, `findLastOr(xs,(v:int64):boolean=>true,false);`,
		`findOr(xs,(v:int64):boolean=>true,0,1);`, `findLast<int64>(xs,(v:int64):boolean=>true);`,
		`return find(xs,(v:int64):boolean=>true);`,
		`let limit=1;filter(xs,(v:int64):boolean=>v==limit);`,
		`const cb:(v:int64)=>boolean=null;filter(xs,cb);`,
		`const cb:(v:int64)=>boolean=null;find(xs,cb);`,
		`const cb:(v:int64)=>boolean=null;findLast(xs,cb);`,
		`const cb:(v:int64)=>boolean=null;findOr(xs,cb,0);`,
		`const cb:(v:int64)=>boolean=null;findLastOr(xs,cb,0);`,
		`const cb:(v:int64)=>boolean=null;filter(xs,cb??null);`,
		`const owner=box(1);filter(xs,(v:int64):boolean=>v==boxRead(owner));`,
	} {
		sources = append(sources, `function result():int64{const xs:Array<int64> = [];`+body+`return 0;}`)
	}
	sources = append(sources, `function result():int64{const xs:Array<int8> = [];return int64(findOr(xs,(v:int8):boolean=>false,128));}`)
	return sources
}

func testDynamicSelectionRejections(t *testing.T) {
	for i, source := range dynamicSelectionRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("case %d emitted invalid selection: %v", i, err)
		}
	}
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "boolean", "float32", "float64", "string"} {
		source := `function result():int64{const xs:Array<` + typ + `> = [];return filter(xs,(v:` + typ + `):boolean=>true).length;}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("selection bypassed hosted profile", typ, err)
		}
	}
	const owners = `function Values(owner:Box<int64>):Array<int64>{return [boxRead(owner)];}function Drop(owner:Box<int64>):int64{let moved=owner;return boxRead(moved);}function Yes(v:int64):boolean{return true;}`
	for _, body := range []string{
		`let owner=box(1);const fallback=Drop(owner);return findOr(Values(owner),Yes,fallback);`,
		`let owner=box(1);const kept=filter(Values(owner),Yes);return Drop(owner)+findOr(Values(owner),Yes,0);`,
	} {
		out, err := generateCPPImport(t, owners+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("selection relaxed ownership boundary", err)
		}
	}
}

func testDynamicSelectionCompilerMemory(t *testing.T) {
	inputs := []compilerMemoryCase{{dynamicSelectionSource(), false}, {dynamicSelectionEffectsSource, false}}
	for _, source := range dynamicSelectionRejections() {
		inputs = append(inputs, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d accepted/rejected frontend sources, with ordinary exit-1 errors", len(inputs))
}
