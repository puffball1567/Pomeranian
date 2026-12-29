package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func genericDefaultsFrontendRejections() []string {
	var sources []string
	for _, expression := range []string{
		`GDEmpty()`, `GDFree()`, `GDCount()`, `GDCopy()`,
		`GDCopy<uint8>("bad")`, `GDCopy<int64>(1,"bad")`, `GDEmpty<int64>(flags)`,
		`GDSigned(uint8(1))`, `GDUnsigned(int8(1))`, `GDSum(true)`,
		`GDCollect(1,...[])`, `GDCollect(1,true)`, `GDCount<int64>(1,true)`,
		`GDValue<int64,boolean>(1)`, `GDMulti<int64>(true,false)`,
		`const context:Array<string> = GDEmpty()`,
	} {
		sources = append(sources, genericDefaultsHelpers+`function result():int64{const flags:Array<boolean> = [true];`+expression+`;return 0;}`)
	}
	for _, declaration := range []string{
		`function Bad<T>(value:T=1):T{return value;}`,
		`function Bad<T extends integer>(value:T=0):T{return value;}`,
		`function Bad<T>(value:T=value):T{return value;}`,
		`function Bad<T>(value:T=later,later:T):T{return value;}`,
		`function Bad<T>(values:Array<T> = Unknown<T>()):Array<T>{return values;}`,
		`export function Bad<T>(values:Array<T> = []):Array<T>{return values;}`,
	} {
		sources = append(sources, declaration+`function result():int64{return 0;}`)
	}
	sources = append(sources, `function Only<T,U>(head:T,more:Array<U> = []):T{return head;}function result():int64{return Only(1);}`)
	return sources
}

func genericDefaultsOwnershipRejections() []string {
	return []string{
		genericDefaultsHelpers + `function result():int64{let owner=box(1);const used=GDValue(owner);return boxRead(used);}`,
		genericDefaultsHelpers + `function result():int64{let owner=box(1);const view=boxRef(owner);const used=GDValue(view);return refRead(used).value;}`,
	}
}

func testGenericDefaultsRejections(t *testing.T) {
	for i, source := range genericDefaultsFrontendRejections() {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err == nil || len(out) != 0 {
			t.Fatal("invalid generic default accepted", i, err)
		}
	}
	for i, source := range genericDefaultsOwnershipRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), []string{"owned scalar generic specialization", "reference generic specialization"}[i]) {
			t.Fatal("wrong resource/lifetime rejection", i, err)
		}
	}
	for _, source := range []string{
		genericDefaultsHelpers + `function result():int64{return len(GDMulti<int64>(true,1));}`,
		genericDefaultsHelpers + `function result():int64{return GDValue(1);}`,
		`function Only<T,U>(head:T,more:Array<U> = []):T{return head;}function result():int64{return Only<int64,boolean>(1);}`,
		genericDefaultsHelpers + `function result():int64{const xs:Array<int64> = [1,2];const saved=GDValue(xs);return arrayRead(saved,0).value;}`,
	} {
		if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
			t.Fatal("invalid positive control", err)
		}
	}
	const scalar = `function Pick<T>(head:T,tail:T=head):T{return tail;}function result():int64{return Pick(7);}`
	if out, err := generateCPPImport(t, scalar, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
		t.Fatal("invalid scalar generic default control", err)
	}
	if out, err := generateCPPImport(t, scalar, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "generics") {
		t.Fatal("unresolved generics escaped the freestanding profile", err)
	}
	if out, err := generateCPPImport(t, genericDefaultsHelpers+`function result():int64{return GDCount<string>();}`, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(out) != 0 {
		t.Fatal("owning rest storage escaped freestanding profile")
	}
}

func genericDefaultsCompilerCases() []compilerMemoryCase {
	cases := []compilerMemoryCase{{genericDefaultsSource(), false}, {genericDefaultsEffectsSource, false}}
	for _, source := range genericDefaultsFrontendRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	for _, source := range genericDefaultsOwnershipRejections() {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	return cases
}

func testGenericDefaultsCompilerMemory(t *testing.T) {
	cases := genericDefaultsCompilerCases()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw compiler inputs: valid generic defaults, inference/type/constraint errors and raw resource calls rejected by KIR", len(cases))
}
