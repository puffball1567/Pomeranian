package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func restDefaultsFrontendRejections() []string {
	var sources []string
	for _, declaration := range []string{
		`function RD(n:int64=1,m:int64,...values:Array<int64>):int64{return n;}`,
		`function RD(n:int64=missing,...values:Array<int64>):int64{return n;}`,
		`function RD(n:int64=later,later:int64=1,...values:Array<int64>):int64{return n;}`,
		`function RD(n:int64=n,...values:Array<int64>):int64{return n;}`,
		`function RD(n:int64=len(values),...values:Array<int64>):int64{return n;}`,
		`function RD(n:uint8=256,...values:Array<uint8>):int64{return int64(n);}`,
		`function RD(n:int64=1,...values:Array<int64> = []):int64{return n;}`,
		`function RD<T>(n:T=1,...values:Array<T>):T{return n;}`,
		`function RD(n:int64=1,...values:Array<int64>):int64{return n;}function RD(n:int64=2,...values:Array<int64>):int64{return n;}`,
	} {
		sources = append(sources, declaration+`function result():int64{return 0;}`)
	}
	for _, call := range []string{`RDF()`, `RDF(...[])`, `RDF(1,...[])`, `RDF(1,2,...[])`, `RDF<int64>(1)`, `RDN("bad")`, `RDN(1,256)`} {
		sources = append(sources, restDefaultsCallDeclarations+`function result():int64{return `+call+`;}`)
	}
	return sources
}

const restDefaultsCallDeclarations = `function RDF(required:int64,a:int64=1,b:int64=a+1,...values:Array<int64>):int64{return required+a+b+len(values);}function RDN(n:uint8=1,...values:Array<uint8>):int64{return int64(n)+len(values);}`

// C++ copy-initializes a parameter or its default from bool through an
// integral conversion ([conv.integral]/2), and a braced bool element
// initializes an integer element without narrowing ([dcl.init.list]/7).
func restDefaultsFrontendConversions() []string {
	sources := []string{`function RD(n:int64=true,...values:Array<int64>):int64{return n;}function result():int64{return RD();}`}
	for _, call := range []string{`RDF(true)`, `RDF(1,true)`, `RDF(1,2,true)`, `RDF(1,2,3,int64(1))`, `RDN(1,...[true])`, `RDN(256)`} {
		sources = append(sources, restDefaultsCallDeclarations+`function result():int64{return `+call+`;}`)
	}
	return sources
}

const restDefaultsOwnershipHelpers = `
function RDRead(p:Box<int64> = box(3),...values:Array<int64>):int64{return boxRead(p)+len(values);}
function RDTake(p:Box<int64> = box(3),...values:Array<int64>):int64{const q=p;return boxRead(q)+len(values);}
function RDMut(p:Box<int64> = box(3),...values:Array<int64>):int64{boxWrite(p,2);return boxRead(p)+len(values);}`

func restDefaultsOwnershipRejections() []string {
	var sources []string
	for _, body := range []string{
		`return RDRead(owner)+RDTake(owner);`,
		`const used=RDTake(owner);return used+boxRead(owner);`,
		`const view=boxRef(owner);const value=RDMut(owner);return value+refRead(view).value;`,
	} {
		sources = append(sources, restDefaultsOwnershipHelpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`)
	}
	return sources
}

func testRestDefaultsRejections(t *testing.T) {
	for i, source := range restDefaultsFrontendRejections() {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("invalid default/rest accepted", i, err)
		}
	}
	for i, source := range restDefaultsFrontendConversions() {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
			t.Fatal("C++ default/rest conversion rejected", i, err)
		}
	}
	for i, source := range restDefaultsOwnershipRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), []string{"incompatible within one expression", "used after consume", "live read-only reference"}[i]) {
			t.Fatal("wrong ownership rejection", i, err)
		}
	}
	for _, body := range []string{
		`const read=RDRead(owner);return read+RDTake(owner);`,
		`const used=RDTake(owner);return used;`,
		`const value=RDMut(owner);const view=boxRef(owner);return value+refRead(view).value;`,
	} {
		if out, err := generateCPPImport(t, restDefaultsOwnershipHelpers+`function result():int64{let owner:Box<int64>=box(1);`+body+`}`, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
			t.Fatal("invalid ownership control", err)
		}
	}
	const hosted = `function RD(n:int64=1,...values:Array<int64>):int64{return n+len(values);}function result():int64{return RD();}`
	if out, err := generateCPPImport(t, hosted, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
		t.Fatal("invalid hosted control", err)
	}
	if out, err := generateCPPImport(t, hosted, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
		t.Fatal("rest allocation accepted in freestanding profile")
	}
}

func restDefaultsCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{restDefaultsSource(), false}, {restDefaultsEffectsSource, false}}
	for _, source := range restDefaultsFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	for _, source := range restDefaultsFrontendConversions() {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range restDefaultsOwnershipRejections() {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	return cases
}

func testRestDefaultsCompilerMemory(t *testing.T) {
	cases := restDefaultsCompilerCases()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw inputs: valid default/rest uses, frontend errors and serializations rejected later by KIR ownership validation", len(cases))
}
