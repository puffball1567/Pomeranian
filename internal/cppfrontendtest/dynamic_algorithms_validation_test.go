package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func dynamicAlgorithmRejections() []string {
	var sources []string
	for _, body := range []string{
		`map(xs,(v:uint8):uint8=>v);`,
		`map(xs,(v:int64):void=>{});`,
		`map(xs,(v:int64):Array<int64>[1]=>[["incompatible"]]);`,
		`map(xs,(v:int64):Array<int64>=>["incompatible"]);`,
		`every(xs,(v:int64):int64=>v);`,
		`some(xs,(v:int64,i:uint32):boolean=>true);`,
		`findIndex(xs,(v:int64,i:int64,x:int64):boolean=>true);`,
		`countIf(xs);`,
		`forEach(xs,(v:int64):int64=>v);`,
		`reduce(xs,(a:int64,v:int64):boolean=>true,0);`,
		`reduceRight(xs,(a:boolean,v:int64):boolean=>a,0);`,
		`map<int64>(xs,(v:int64):int64=>v);`,
		`let offset=1;map(xs,(v:int64):int64=>v+offset);`,
		`const cb:(v:int64)=>int64=null;map(xs,cb);`,
		`const cb:(v:int64)=>boolean=null;every(xs,cb);`,
		`const cb:(v:int64)=>void=null;forEach(xs,cb);`,
		`const cb:(a:int64,v:int64)=>int64=null;reduce(xs,cb,0);`,
		`map(xs,true?((v:int64):int64=>v):null);`,
		`const cb:(v:int64)=>int64=null;map(xs,cb??null);`,
		`toSorted(xs,(a:int64,b:int64):uint64=>uint64(a));`,
		`find(xs,(v:int64):int64=>v);`,
	} {
		sources = append(sources, `function result():int64{const xs:Array<int64> = [];`+body+`return 0;}`)
	}
	return sources
}

func testDynamicAlgorithmsRejections(t *testing.T) {
	for i, source := range dynamicAlgorithmRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("case %d emitted an invalid callback artifact: %v", i, err)
		}
	}
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "boolean", "float32", "float64", "string"} {
		source := `function result():int64{const xs:Array<` + typ + `> = [];return countIf(xs,(v:` + typ + `):boolean=>true);}`
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("dynamic callback bypassed hosted profile", typ, err)
		}
	}
}

func testDynamicAlgorithmsCompilerMemory(t *testing.T) {
	inputs := []compilerMemoryCase{{dynamicAlgorithmsSource(), false}, {dynamicAlgorithmEffectsSource, false}}
	for _, source := range dynamicAlgorithmRejections() {
		inputs = append(inputs, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d accepted/rejected raw frontend cases with ordinary error exits", len(inputs))
}
