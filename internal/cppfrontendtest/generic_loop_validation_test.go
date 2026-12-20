package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func genericLoopFrontendRejections() []string {
	return []string{
		`function copy<T extends comparable>(xs:Array<T>):Array<T>{for(const value of xs){value=value;}return xs;}function result():int64{return 0;}`,
		`function sum<T extends integer>(xs:Array<T>,seed:T):T{for(const value of xs){seed+=value;}return seed;}function result():int64{const xs:Array<boolean> = [true];return sum(xs,false)?1:0;}`,
		`function sum<T extends signedInteger>(xs:Array<T>,seed:T):T{for(const value of xs){seed+=value;}return seed;}function result():int64{const xs:Array<uint64> = [];return int64(sum(xs,uint64(0)));}`,
		`function sum<T extends unsignedInteger>(xs:Array<T>,seed:T):T{for(const value of xs){seed+=value;}return seed;}function result():int64{const xs:Array<int64> = [];return sum(xs,0);}`,
		`function same<T extends comparable>(x:T,y:T):boolean{return x==y;}function result():int64{const xs:Array<string> = [];return same(xs,xs)?1:0;}`,
		`function count<T extends comparable>(xs:Array<T>,needle:T):int64{for(const v of xs){if(v==needle){return 1;}}return 0;}function result():int64{const xs:Array<int64> = [];return count(xs,"x");}`,
		`function first<T extends comparable>(xs:Array<T>,fallback:T):T{for(const value of xs){return value;}return fallback;}function result():int64{const xs:Array<string> = [];return first(xs,"fallback");}`,
		`function same<T extends comparable>(x:T,y:T):boolean{return x==y;}function result():int64{let x=box(1);return same(x,x)?1:0;}`,
	}
}

func TestCPPFrontendGenericLoopRejections(t *testing.T) {
	if out, err := generateCPPImport(t, `function result():int64{let owner=box(1);let n=0;while(n<1){boxWrite(owner,2);n++;}return boxRead(owner);}`, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
		t.Fatal("unaliased loop update", err)
	}
	sources := genericLoopFrontendRejections()
	sources = append(sources,
		`function copy<T>(xs:Array<T>):Array<T>{let out:Array<T> = [];for(const value of xs){out=append(out,value);}return out;}function result():int64{return 0;}`,
		`function result():int64{let owner=box(1);const view=boxRef(owner);let n=0;while(n<1){boxWrite(owner,2);n++;}return refRead(view).value;}`,
		`function result():int64{let owner=box(1);let view=boxRef(owner);let n=0;while(n<1){const copy=view;n++;}return 0;}`,
	)
	for i, source := range sources {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("case %d emitted an invalid generic/ownership artifact: %v", i, err)
		}
	}
	for _, source := range []string{
		genericLoopSource(),
		genericLoopHelpers + `function result():int64{return Equal("x","x")?1:0;}`,
	} {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("hosted string/array operations bypassed freestanding boundary", err)
		}
	}
}

func TestCPPFrontendGenericLoopCompilerMemory(t *testing.T) {
	inputs := []compilerMemoryCase{{genericLoopSource(), false}}
	for _, source := range genericLoopFrontendRejections() {
		inputs = append(inputs, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d accepted/rejected frontend inputs; ordinary exit-1 failures without output", len(inputs))
}

func TestGenericLoopOracleCorpus(t *testing.T) {
	seen := map[collectionInput]bool{}
	rows := genericLoopInputs()
	for _, row := range rows {
		if seen[row] || row.start != 0 || row.end != 0 {
			t.Fatal("duplicate or unused input dimensions")
		}
		seen[row] = true
		if !strings.HasSuffix(genericLoopExpected(row), "\n") {
			t.Fatal("malformed oracle row")
		}
	}
	if len(rows) != 1024 {
		t.Fatal("unexpected corpus size", len(rows))
	}
}
