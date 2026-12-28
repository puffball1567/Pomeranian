package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func dynamicIterationRejections() []string {
	var sources []string
	for _, body := range []string{
		`for(const value of xs){value++;}`, `for(const [index,value] of xs.entries()){index++;}`,
		`for(const value of xs){}return value;`, `for(const [i,v] of xs.entries(1)){}`,
		`const iterator=xs.entries(1);`, `for(const [i,{v}] of xs.entries()){}`,
		`for(const v of xs){let v=1;}`, `for(const v of new Map<int64,int64>()){v++;}`,
		`concat(xs);`, `concat(xs,1);`, `const flags:Array<boolean> = [];concat(xs,flags);`,
		`concat<int64>(xs,xs);`, `const fixed:boolean[1]=[true];concat(xs,fixed);`,
		`return xs[0];`, `for(const v of xs){xs[0]=v;}`,
		`for(const [i] of xs.entries()){}`, `for(const [,v] of xs.entries()){}`,
	} {
		sources = append(sources, `function result():int64{let xs:Array<int64> = [1,2];`+body+`return 0;}`)
	}
	sources = append(sources, `function result():int64{const xs:Array<int64> = [1];concat(`+strings.TrimSuffix(strings.Repeat("xs,", 65), ",")+`);return 0;}`)
	// An unconstrained parameter does not prove a copyable loop backedge.
	// Concrete arrays and constraint-proven value loops do not relax this rule.
	sources = append(sources, `function copy<T>(xs:Array<T>):Array<T>{let result:Array<T> = [];for(const v of xs){result=append(result,v);}return result;}function result():int64{return 0;}`)
	return sources
}

func TestCPPFrontendDynamicIterationCompilerMemory(t *testing.T) {
	inputs := []compilerMemoryCase{{dynamicIterationSource(), false}}
	for _, s := range dynamicIterationRejections() {
		inputs = append(inputs, compilerMemoryCase{s, true})
	}
	// The raw frontend accepts generic syntax; KIR owns the backedge rejection.
	inputs = inputs[:len(inputs)-1]
	checkFrontendCompilerMemoryCases(t, inputs)
	t.Logf("%d accepted/rejected frontend inputs; ordinary exit-1 rejections", len(inputs))
}

func TestCPPFrontendDynamicIterationRejections(t *testing.T) {
	for i, source := range dynamicIterationRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatalf("case %d emitted an artifact: %v", i, err)
		}
	}
	for _, body := range []string{
		`let owner:Box<int64>=box(0);const values=concat(DropSegment(owner),Segment(owner));return values.length;`,
		`let owner:Box<int64>=box(0);const values=concat(DropSegment(owner),DropSegment(owner));return values.length;`,
		`const owner:Box<int64>=box(0);const values=concat(Segment(owner),Segment(owner));return values.length;`,
		`let owner:Box<int64>=box(0);const view=boxRef(owner);const values=concat(Segment(owner),Segment(owner));return values.length;`,
		`let owner:Box<int64>=box(0);return concat(Segment(owner),Segment(owner)).length+boxRead(owner);`,
	} {
		out, err := generateCPPImport(t, dynamicIterationEffectsSource+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid concat ownership emitted an artifact", err)
		}
	}
	for _, element := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "boolean", "float32", "float64", "string"} {
		source := fmt.Sprintf(`function result():int64{const values:Array<%s> = [];let size=0;for(const v of concat(values,[])){size++;}return size;}`, element)
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
		if err == nil || len(out) != 0 {
			t.Fatal("iteration bypassed hosted boundary", element, err)
		}
	}
}
